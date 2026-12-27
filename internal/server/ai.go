package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/ai"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

func (s *Server) aiRoutes() {
	s.handle("GET /api/v1/ai", signedIn, s.aiConfig)
	s.handle("PUT /api/v1/ai", signedIn.demoDenied().humansOnly(), s.setAIConfig)
	s.handle("DELETE /api/v1/ai", signedIn.demoDenied().humansOnly(), s.deleteAIConfig)
	s.handle("POST /api/v1/ai/test", signedIn.demoDenied().humansOnly(), s.patiently(s.testAI))
	s.handle("POST /api/v1/ai/try", signedIn.demoDenied().humansOnly(), s.patiently(s.tryAI))
	s.handle("GET /api/v1/ai/wait", signedIn, s.getModelWait)
	s.handle("PUT /api/v1/ai/wait", signedIn.demoDenied(), s.putModelWait)
	s.handle("GET /api/v1/ai/used", signedIn, s.aiUsed)
	s.handle("POST /api/v1/ask", signedIn, s.patiently(s.ask))
	s.handle("POST /api/v1/people/{id}/brief", signedIn, s.patiently(s.brief))
	s.handle("POST /api/v1/people/{id}/draft", signedIn, s.patiently(s.draft))
}

const aiSetting = "ai"

var (
	errNoAI      = &failure{http.StatusConflict, "no_ai", "No AI is set up on this server. Set one up in Settings."}
	errAI        = &failure{http.StatusBadGateway, "ai_failed", "The AI did not answer. Try again, or check the provider in Settings."}
	errDeclined  = &failure{http.StatusUnprocessableEntity, "ai_declined", "The AI declined to answer this."}
	errAILimit   = &failure{http.StatusTooManyRequests, "ai_limit", "That is a lot of questions in a minute. Wait a moment."}
	errQuestion  = &failure{http.StatusBadRequest, "question", "Write a question of up to 500 characters."}
	languageName = map[string]string{"it": "Italian", "en": "English"}
)

// loadAI reads the owner's configuration; ok is false when there is none.
func (s *Server) loadAI(ctx context.Context) (c ai.Config, ok bool, err error) {
	if s.Demo {
		// The demo's AI is pretend: it answers from what is written of people, reaches no one and costs nothing.
		return ai.Config{Provider: ai.Demo, Model: ai.Demo}, true, nil
	}
	raw, err := s.Store.Setting(ctx, aiSetting)
	if errors.Is(err, store.ErrNotFound) {
		return c, false, nil
	}
	if err != nil {
		return c, false, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, false, err
	}
	// The key is not in the database but in its own file (store.AIKey).
	if c.Key, err = s.Store.AIKey(); err != nil {
		return c, false, err
	}
	return c, c.Check() == nil, nil
}

// model is the configured model, counting one use by v against the limit.
func (s *Server) model(ctx context.Context, v *visitor) (*ai.Model, ai.Config, error) {
	c, ok, err := s.loadAI(ctx)
	if err != nil {
		return nil, c, err
	}
	if !ok {
		return nil, c, errNoAI
	}
	if !s.aiLimit.allow("ai", s.Now()) {
		return nil, c, errAILimit
	}
	m, err := s.newModel(c)
	return m, c, err
}

// newModel makes the model of c; every request to it is counted.
func (s *Server) newModel(c ai.Config) (*ai.Model, error) {
	return ai.New(c, s.ModelHTTP, s.usedModel)
}

func (s *Server) complete(ctx context.Context, m *ai.Model, p ai.Prompt) (string, error) {
	out, err := s.askModel(ctx, m, p)
	var f *failure
	switch {
	case errors.As(err, &f):
		s.Log.Warn("ai", "err", err)
		return "", f
	case errors.Is(err, ai.ErrDeclined):
		return "", errDeclined
	case err != nil:
		s.Log.Warn("ai", "err", err)
		return "", errAI
	case out == "":
		return "", errAI
	}
	return out, nil
}

type aiView struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseUrl"`
	Model    string `json:"model"`
	HasKey   bool   `json:"hasKey"`
	Ready    bool   `json:"ready"`
}

func (s *Server) aiConfig(w http.ResponseWriter, r *http.Request, v *visitor) error {
	c, ok, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	view := aiView{Provider: c.Provider, Model: c.Model, Ready: ok}
	if !s.Demo {
		view.BaseURL, view.HasKey = c.BaseURL, c.Key != ""
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

// aiInput is the configuration the owner sends. A key left out keeps the one saved; an empty key removes it.
type aiInput struct {
	ai.Config
	Key *string `json:"key"`
}

// config is the configuration in, with the key it left out taken from old, only for the same provider at the same address.
func (in aiInput) config(old ai.Config) (ai.Config, error) {
	c := in.Config
	c.Key = ""
	switch {
	case in.Key != nil:
		c.Key = *in.Key
	case c.Provider == old.Provider && strings.TrimRight(strings.TrimSpace(c.BaseURL), "/") == old.BaseURL:
		c.Key = old.Key
	}
	if err := c.Check(); err != nil {
		return c, &failure{http.StatusBadRequest, "ai_config", configProblem(err)}
	}
	return c, nil
}

// configProblem says what is wrong with a configuration, in the words of Check.
func configProblem(err error) string {
	msg := strings.TrimPrefix(err.Error(), ai.ErrConfig.Error()+": ")
	return strings.ToUpper(msg[:1]) + msg[1:] + "."
}

func (s *Server) setAIConfig(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in aiInput
	if err := read(r, &in); err != nil {
		return err
	}
	old, _, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	c, err := in.config(old)
	if err != nil {
		return err
	}
	if err := s.saveAI(r.Context(), c); err != nil {
		return err
	}
	view := aiView{Provider: c.Provider, BaseURL: c.BaseURL, Model: c.Model, HasKey: c.Key != "", Ready: true}
	s.answer(w, http.StatusOK, view)
	return nil
}

// tried is what trying a configuration found: whether the model answers, with what it said or what went wrong.
type tried struct {
	OK      bool   `json:"ok"`
	Model   string `json:"model"`
	Answer  string `json:"answer,omitempty"`
	Problem string `json:"problem,omitempty"`
	// Why, when it is known: key (refused), model (not found), limit (too many requests or no credit), slow (no answer
	// in the time the person waits), unreachable.
	Why string `json:"why,omitempty"`
}

// failed fills in what went wrong, and why when the error says it.
func (t *tried) failed(err error) {
	var f *failure
	if (errors.As(err, &f) && f.Code == "ai_slow") || errors.Is(err, context.DeadlineExceeded) {
		t.Why = "slow" // which says it all
		return
	}
	msg := err.Error()
	t.Problem = shorten(msg, 300)
	switch {
	case strings.Contains(msg, "answered 401"), strings.Contains(msg, "answered 403"):
		t.Why = "key"
	case strings.Contains(msg, "answered 404"):
		t.Why = "model"
	case strings.Contains(msg, "answered 429"), strings.Contains(msg, "answered 402"):
		t.Why = "limit"
	case strings.Contains(msg, "connection refused"), strings.Contains(msg, "no such host"), strings.Contains(msg, "timeout"),
		strings.Contains(msg, "not allowed"):
		t.Why = "unreachable"
	}
}

// tryAI tries the configuration on screen, saved or not, without saving it. A key left out is the saved one, and so is the wait.
func (s *Server) tryAI(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		aiInput
		Wait int `json:"wait"` // minutes
	}
	if err := read(r, &in); err != nil {
		return err
	}
	old, _, err := s.loadAI(r.Context())
	if err != nil {
		return err
	}
	c, err := in.config(old)
	if err != nil {
		return err
	}
	if !s.aiLimit.allow("ai", s.Now()) {
		return errAILimit
	}
	ctx := r.Context()
	wait := s.modelWait(ctx)
	if in.Wait != 0 {
		if !slices.Contains(aiWaits, in.Wait) {
			return errAIWait
		}
		wait = time.Duration(in.Wait) * s.minute
	}
	chat := tried{Model: c.Model}
	if m, err := s.newModel(c); err != nil {
		chat.failed(err)
	} else if answer, err := s.askWithin(ctx, m, ai.Prompt{System: "You check that a connection works.", Ask: "Answer with the word OK.", Quick: true, Task: ai.TaskTest}, wait); err != nil {
		chat.failed(err)
	} else {
		chat.OK, chat.Answer = true, shorten(answer, 200)
	}
	s.answer(w, http.StatusOK, chat)
	return nil
}

// saveAI keeps a configuration: the key in its file, the rest in the database.
func (s *Server) saveAI(ctx context.Context, c ai.Config) error {
	if err := s.Store.SetAIKey(c.Key); err != nil {
		return err
	}
	c.Key = ""
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, aiSetting, raw)
}

func (s *Server) deleteAIConfig(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.DeleteSetting(r.Context(), aiSetting); err != nil {
		return err
	}
	if err := s.Store.SetAIKey(""); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) testAI(w http.ResponseWriter, r *http.Request, v *visitor) error {
	m, c, err := s.model(r.Context(), v)
	if err != nil {
		return err
	}
	out, err := s.complete(r.Context(), m, ai.Prompt{System: "You check that a connection works.", Ask: "Answer with the word OK.", Quick: true, Task: ai.TaskTest})
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"answer": shorten(out, 200), "model": c.Model})
	return nil
}

func lang(raw string) string {
	if _, ok := languageName[raw]; ok {
		return raw
	}
	return "en"
}

func (s *Server) aiUsed(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Used(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"used": nonNil(list)})
	return nil
}
