package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/opentodo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// The owner's own OpenTodo (OpenSpec: opentodo). What must be done is a task there: promises, the hellos of a day, a
// thought before a birthday. Done there is kept here. Its calendars and its tasks say whom they met, which is proposed
// and never written by itself. Each is a choice. What is private never goes.

const (
	otdEvery   = 3 * time.Minute // how often the linker looks at OpenTodo
	otdMost    = 50              // tasks made in one pass
	otdBack    = 3               // days of completed tasks looked at
	otdSetting = "opentodo"
	otdToken   = "opentodo"
	// The sources of what it proposes, among the calendars'.
	otdCalendar = "opentodo"
	otdTasks    = "task"
)

func (s *Server) opentodoRoutes() {
	s.handle("GET /api/v1/opentodo", signedIn, s.otdGet)
	s.handle("PUT /api/v1/opentodo", signedIn.demoDenied().humansOnly(), s.otdLink)
	s.handle("DELETE /api/v1/opentodo", signedIn.humansOnly(), s.otdUnlink)
	s.handle("POST /api/v1/opentodo/try", signedIn.demoDenied().humansOnly(), s.otdTry)
	s.handle("GET /api/v1/opentodo/projects", signedIn.demoDenied(), s.otdProjects)
	s.handle("PUT /api/v1/opentodo/choices", signedIn, s.otdSetChoices)
	s.handle("POST /api/v1/opentodo/sync", signedIn.demoDenied(), s.otdSync)
}

// otdChoices is what goes and what comes.
type otdChoices struct {
	// Promises, Hellos and Dates become tasks; a date so many days before it.
	Promises   bool `json:"promises"`
	Hellos     bool `json:"hellos"`
	Dates      bool `json:"dates"`
	DatesAhead int  `json:"datesAhead"`
	// Calendar shows the appointments OpenTodo shows; Tasks proposes the completed ones that say you spoke to someone.
	Calendar bool `json:"calendar"`
	Tasks    bool `json:"tasks"`
	// Beside shows the open tasks about someone beside them. The labels say which of them the owner waits for and which
	// are to talk about; without one, a label called waiting, agenda or the like does.
	Beside       bool   `json:"beside"`
	WaitingLabel string `json:"waitingLabel"`
	TalkLabel    string `json:"talkLabel"`
	// Project and Labels are where the tasks go; no project is the Inbox.
	Project     string   `json:"project"`
	ProjectName string   `json:"projectName"`
	Labels      []string `json:"labels"`
}

func defaultChoices() otdChoices {
	return otdChoices{Promises: true, DatesAhead: 7, Calendar: true, Tasks: true, Beside: true, Labels: []string{}}
}

var errChoices = &failure{http.StatusBadRequest, "opentodo_choices", "A task for a date comes 0 to 60 days before it, with at most 20 labels."}

func (c *otdChoices) check() error {
	c.Labels = nonNil(c.Labels)
	if c.DatesAhead < 0 || c.DatesAhead > 60 || len(c.Labels) > 20 || len(c.Project) > 64 || len(c.ProjectName) > 200 || len(c.WaitingLabel) > 64 || len(c.TalkLabel) > 64 {
		return errChoices
	}
	for _, l := range c.Labels {
		if l == "" || len(l) > 64 {
			return errChoices
		}
	}
	return nil
}

// otdState is what is kept of the link; the token is with the secrets.
type otdState struct {
	URL       string     `json:"url"`
	Account   string     `json:"account"`
	Choices   otdChoices `json:"choices"`
	CheckedAt time.Time  `json:"checkedAt,omitzero"`
	Problem   string     `json:"problem,omitempty"`
	// OpenedAt is when the open tasks were read last.
	OpenedAt time.Time `json:"openedAt,omitzero"`
	// Heard are the tasks done there that were kept here already, and when, so that undoing here is not done again.
	Heard map[string]string `json:"heard,omitempty"`
}

func (s *Server) otdState(ctx context.Context) (*otdState, error) {
	raw, err := s.Store.Setting(ctx, otdSetting)
	if err != nil {
		return nil, err
	}
	st := &otdState{Choices: defaultChoices()}
	return st, json.Unmarshal(raw, st)
}

func (s *Server) keepOTD(ctx context.Context, st *otdState) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, otdSetting, raw)
}

type otdView struct {
	Linked    bool       `json:"linked"`
	URL       string     `json:"url,omitempty"`
	Account   string     `json:"account,omitempty"`
	Choices   otdChoices `json:"choices"`
	CheckedAt time.Time  `json:"checkedAt,omitzero"`
	Problem   string     `json:"problem,omitempty"`
	// Open are the tasks there that wait to be done.
	Open int `json:"open"`
}

func (s *Server) otdGet(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v := otdView{Choices: defaultChoices()}
	st, err := s.otdState(r.Context())
	if err == nil {
		out, err := s.Store.TasksOut(r.Context(), day.Add(s.today(r.Context()), -7))
		if err != nil {
			return err
		}
		v = otdView{true, st.URL, st.Account, st.Choices, st.CheckedAt, st.Problem, len(out)}
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// otdTried is what trying an address and a token found.
type otdTried struct {
	OK       bool             `json:"ok"`
	Account  string           `json:"account,omitempty"`
	Projects []opentodo.Named `json:"projects,omitempty"`
	Labels   []opentodo.Named `json:"labels,omitempty"`
	Problem  string           `json:"problem,omitempty"`
	Why      string           `json:"why,omitempty"` // address, token, readonly, unreachable
	link     *opentodo.Client
	token    string
}

// otdLinkInput is an address and a token; a token left out keeps the saved one for the same address.
type otdLinkInput struct {
	URL     string      `json:"url"`
	Token   *string     `json:"token"`
	Choices *otdChoices `json:"choices"`
}

func (s *Server) otdTryInput(ctx context.Context, in otdLinkInput) otdTried {
	t := otdTried{}
	if in.Token != nil {
		t.token = strings.TrimSpace(*in.Token)
	} else if st, err := s.otdState(ctx); err == nil && strings.TrimRight(st.URL, "/") == strings.TrimRight(strings.TrimSpace(in.URL), "/") {
		t.token, _ = s.Store.LinkSecret(otdToken) // without it the token is asked for again
	}
	c, err := opentodo.New(s.Client, in.URL, t.token)
	if err == nil && t.token == "" {
		err = opentodo.ErrToken
	}
	if err == nil {
		t.Account, err = c.Me(ctx)
	}
	if err == nil {
		t.Projects, err = c.Projects(ctx)
	}
	if err == nil {
		t.Labels, err = c.Labels(ctx)
	}
	if err != nil {
		t.failed(err)
		return t
	}
	t.OK, t.link = true, c
	return t
}

func (t *otdTried) failed(err error) {
	t.OK = false
	switch {
	case errors.Is(err, opentodo.ErrToken):
		t.Why, t.Problem = "token", "OpenTodo refused the token. Make one in OpenTodo, Settings › Integrations › API tokens."
	case errors.Is(err, opentodo.ErrReadOnly):
		t.Why, t.Problem = "readonly", "This token can only read. Make one with full access."
	case errors.Is(err, opentodo.ErrAddress):
		t.Why, t.Problem = "address", "This does not look like an OpenTodo address, such as https://todo.example.com."
	case errors.Is(err, outbound.ErrRefused):
		t.Why, t.Problem = "address", "This server may not reach that address."
	default:
		t.Why, t.Problem = "unreachable", "OpenTodo could not be reached "+shortError(err)+"."
	}
}

// shortError says what went wrong without the address, which may be a secret.
func shortError(err error) string {
	var u *url.Error
	if errors.As(err, &u) {
		err = u.Err
	}
	if errors.Is(err, context.DeadlineExceeded) || (u != nil && u.Timeout()) {
		return "in time"
	}
	return "(" + shorten(err.Error(), 160) + ")"
}

func (s *Server) otdTry(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in otdLinkInput
	if err := read(r, &in); err != nil {
		return err
	}
	s.answer(w, http.StatusOK, s.otdTryInput(r.Context(), in))
	return nil
}

func (s *Server) otdLink(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in otdLinkInput
	if err := read(r, &in); err != nil {
		return err
	}
	st := &otdState{Choices: defaultChoices()}
	if old, err := s.otdState(r.Context()); err == nil {
		st.Choices, st.Heard = old.Choices, old.Heard
	}
	if in.Choices != nil {
		st.Choices = *in.Choices
	}
	if err := st.Choices.check(); err != nil {
		return err
	}
	t := s.otdTryInput(r.Context(), in)
	if !t.OK {
		return &failure{http.StatusBadRequest, "opentodo_" + t.Why, t.Problem}
	}
	if err := s.Store.SetLinkSecret(otdToken, t.token); err != nil {
		return err
	}
	st.URL, st.Account = t.link.Base(), t.Account
	if err := s.keepOTD(r.Context(), st); err != nil {
		return err
	}
	s.wakeLinks()
	return s.otdGet(w, r, v)
}

// otdUnlink forgets the link. The tasks made stay in OpenTodo, and the moments kept from it stay here.
func (s *Server) otdUnlink(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	s.linkMu.Lock()
	defer s.linkMu.Unlock()
	if err := errors.Join(s.Store.DeleteSetting(r.Context(), otdSetting), s.Store.SetLinkSecret(otdToken, ""),
		s.Store.ForgetEvents(r.Context(), otdCalendar), s.Store.ForgetEvents(r.Context(), otdTasks), s.Store.SaveTasks(r.Context(), nil)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var errNotLinked = &failure{http.StatusConflict, "opentodo_not_linked", "Link your OpenTodo first, in Settings › OpenTodo."}

// otdClient is the link and a client for it.
func (s *Server) otdClient(ctx context.Context) (*otdState, *opentodo.Client, error) {
	st, err := s.otdState(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil, errNotLinked
	} else if err != nil {
		return nil, nil, err
	}
	token, err := s.Store.LinkSecret(otdToken)
	if err != nil {
		return nil, nil, err
	}
	c, err := opentodo.New(s.Client, st.URL, token)
	return st, c, err
}

func (s *Server) otdProjects(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	_, c, err := s.otdClient(r.Context())
	if err != nil {
		return err
	}
	t := otdTried{OK: true}
	if t.Projects, err = c.Projects(r.Context()); err == nil {
		t.Labels, err = c.Labels(r.Context())
	}
	if err != nil {
		t.failed(err)
	}
	s.answer(w, http.StatusOK, t)
	return nil
}

func (s *Server) otdSetChoices(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var ch otdChoices
	if err := read(r, &ch); err != nil {
		return err
	}
	if err := ch.check(); err != nil {
		return err
	}
	s.linkMu.Lock()
	defer s.linkMu.Unlock()
	st, err := s.otdState(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		return errNotLinked
	} else if err != nil {
		return err
	}
	st.Choices, st.OpenedAt = ch, time.Time{}
	if err := s.keepOTD(r.Context(), st); err != nil {
		return err
	}
	for source, on := range map[string]bool{otdCalendar: ch.Calendar, otdTasks: ch.Tasks} {
		if !on {
			if err := s.Store.ForgetEvents(r.Context(), source); err != nil {
				return err
			}
		}
	}
	if !ch.Beside {
		if err := s.Store.SaveTasks(r.Context(), nil); err != nil {
			return err
		}
	}
	s.wakeLinks()
	s.answer(w, http.StatusOK, ch)
	return nil
}

// otdDone is what a pass did.
type otdDone struct {
	Sent      int    `json:"sent"`
	DoneHere  int    `json:"doneHere"`  // kept here because they were done in OpenTodo
	DoneThere int    `json:"doneThere"` // completed there because they were done here
	Events    int    `json:"events"`
	Problem   string `json:"problem,omitempty"`
}

func (s *Server) otdSync(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	if _, err := s.otdState(r.Context()); errors.Is(err, store.ErrNotFound) {
		return errNotLinked
	}
	d, err := s.otdPass(r.Context(), true)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, d)
	return nil
}

// linker passes over OpenTodo now and then, and soon after a change here, until ctx ends.
func (s *Server) linker(ctx context.Context) {
	if s.Demo {
		return
	}
	tick := time.NewTicker(otdEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobOpenTodo, func(ctx context.Context) error {
			if _, err := s.otdState(ctx); errors.Is(err, store.ErrNotFound) {
				return nil
			}
			_, err := s.otdPass(ctx, false)
			return err
		}); err != nil && ctx.Err() == nil {
			s.Log.Error("passing over OpenTodo", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.otdWake:
			// Several changes in a row are one pass; an undo right after a change means there is nothing to send.
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
		}
	}
}

// otdPass does everything once. What went wrong with OpenTodo is said in the answer and in Settings; the error is this
// server's own. Now reads the open tasks again though they were just read.
func (s *Server) otdPass(ctx context.Context, now bool) (otdDone, error) {
	s.linkMu.Lock()
	defer s.linkMu.Unlock()
	// It acts as someone outside: what is private does not go, and the history says who wrote what.
	ctx = store.As(ctx, store.Actor{Name: "OpenTodo", Outside: true})
	st, c, err := s.otdClient(ctx)
	if err != nil {
		var f *failure
		if errors.As(err, &f) { // unlinked meanwhile
			return otdDone{}, err
		}
		return otdDone{Problem: "address"}, err
	}
	p := &passing{Server: s, state: st, client: c, today: s.today(ctx)}
	if p.words, err = s.Store.Choices(ctx); err != nil {
		return p.did, err
	}
	if now {
		st.OpenedAt = time.Time{}
	}
	err = p.all(ctx)
	st.CheckedAt, st.Problem = s.Now().UTC(), ""
	var theirs *otdError
	switch {
	case errors.As(err, &theirs):
		t := otdTried{}
		t.failed(theirs.err)
		st.Problem, p.did.Problem = t.Problem, t.Problem
	case err != nil:
		return p.did, err
	}
	return p.did, s.keepOTD(ctx, st)
}

// otdError is one of OpenTodo's, not of this server.
type otdError struct{ err error }

func (e *otdError) Error() string { return e.err.Error() }

func theirs(err error) error {
	if err == nil {
		return nil
	}
	return &otdError{err}
}

// passing is one pass.
type passing struct {
	*Server
	state  *otdState
	client *opentodo.Client
	words  store.Choices
	today  string
	did    otdDone
}

func (p *passing) all(ctx context.Context) error {
	since := day.Add(p.today, -otdBack)
	start, err := time.ParseInLocation(time.DateOnly, since, p.words.Zone())
	if err != nil {
		return err
	}
	done, err := p.client.CompletedSince(ctx, start)
	if err != nil {
		return theirs(err)
	}
	ours := map[string]bool{}
	for _, t := range done {
		ours[t.ID] = t.Origin != nil && t.Origin.Provider == opentodo.Provider
	}
	if err := p.hear(ctx, done); err != nil {
		return err
	}
	if err := p.tell(ctx, ours); err != nil {
		return err
	}
	if err := p.send(ctx); err != nil {
		return err
	}
	if p.state.Choices.Beside {
		if p.Now().Sub(p.state.OpenedAt) >= otdOpenEvery {
			if err := p.copyTasks(ctx); err != nil {
				return err
			}
		} else {
			for _, t := range done { // done there since they were copied
				if err := p.Store.TickTask(ctx, t.ID, true); err != nil && !errors.Is(err, store.ErrNotFound) {
					return err
				}
			}
		}
	}
	if p.state.Choices.Tasks {
		if err := p.proposeTasks(ctx, done, since); err != nil {
			return err
		}
	}
	if p.state.Choices.Calendar {
		return p.proposeEvents(ctx)
	}
	return nil
}

// hear keeps here what was done there.
func (p *passing) hear(ctx context.Context, done []opentodo.Task) error {
	out, err := p.Store.TasksOut(ctx, day.Add(p.today, -14))
	if err != nil {
		return err
	}
	if p.state.Heard == nil {
		p.state.Heard = map[string]string{}
	}
	for id, on := range p.state.Heard {
		if on < day.Add(p.today, -otdBack-2) {
			delete(p.state.Heard, id)
		}
	}
	at := map[string]string{}
	for _, t := range done {
		at[t.ID] = p.today
		if t.CompletedAt != nil {
			at[t.ID] = day.Of(time.UnixMilli(*t.CompletedAt).In(p.words.Zone()))
		}
	}
	for _, o := range out {
		on, ok := at[o.Task]
		if !ok || p.state.Heard[o.Task] != "" {
			continue
		}
		if o.Note != 0 {
			if _, err := p.Store.EditNote(ctx, o.Note, store.NoteEdit{Done: new(true)}, p.Now()); err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
		} else {
			people := []int64{o.Person}
			if _, _, err := p.Store.AddMoment(ctx, store.MomentEdit{Kind: new("message"), Day: &on, People: &people, Origin: "opentodo"}, p.today, p.Now()); err != nil && !errors.Is(err, store.ErrNotFound) {
				return err
			}
			if err := p.Store.ClosePick(ctx, o.Task); err != nil {
				return err
			}
		}
		p.state.Heard[o.Task] = p.today
		p.did.DoneHere++
	}
	return nil
}

// tell completes there what was done here.
func (p *passing) tell(ctx context.Context, done map[string]bool) error {
	complete := func(task string, at time.Time) error {
		if _, ok := done[task]; ok || p.state.Heard[task] != "" {
			return nil
		}
		if err := p.client.Complete(ctx, task, at); err != nil && !errors.Is(err, opentodo.ErrGone) {
			return theirs(err)
		}
		p.state.Heard[task] = p.today
		p.did.DoneThere++
		return nil
	}
	notes, err := p.Store.Notes(ctx, store.NoteFilter{Kind: "promise", Done: true})
	if err != nil {
		return err
	}
	for _, n := range notes {
		if n.Task != "" && n.Done != nil && p.Now().Sub(*n.Done) < otdBack*24*time.Hour {
			if err := complete(n.Task, *n.Done); err != nil {
				return err
			}
		}
	}
	hellos, _, err := p.Store.Hellos(ctx, p.today, p.words.Hellos, 0)
	if err != nil {
		return err
	}
	for _, h := range hellos {
		if h.Task != "" && h.State != "open" {
			if err := complete(h.Task, p.Now()); err != nil {
				return err
			}
			if err := p.Store.ClosePick(ctx, h.Task); err != nil {
				return err
			}
		}
	}
	return nil
}

// make makes a task about someone, once.
func (p *passing) make(ctx context.Context, title, due, note, id string, person int64, name string) (string, error) {
	p.did.Sent++
	t := opentodo.Task{Title: title, Labels: p.state.Choices.Labels,
		Origin: &opentodo.Origin{Kind: "link", Provider: opentodo.Provider, ID: id, URL: p.address(ctx) + "/people/" + itoa(person), Title: name}}
	if due != "" {
		t.Due = &opentodo.Due{Date: due}
	}
	if note != "" {
		t.Description = &note
	}
	if p.state.Choices.Project != "" {
		t.ProjectID = &p.state.Choices.Project
	}
	made, err := p.client.Create(ctx, t, "people-"+id)
	if err != nil {
		return "", theirs(err)
	}
	return made.ID, nil
}

// send makes tasks of what the owner chose to send.
func (p *passing) send(ctx context.Context) error {
	if p.state.Choices.Promises {
		notes, err := p.Store.Notes(ctx, store.NoteFilter{Kind: "promise", Who: "me"})
		if err != nil {
			return err
		}
		for _, n := range notes {
			if n.Task != "" || p.did.Sent >= otdMost {
				continue
			}
			title := n.Text
			if !strings.Contains(strings.ToLower(title), strings.ToLower(first(n.Name))) {
				title += " (" + n.Name + ")"
			}
			task, err := p.make(ctx, title, n.Day, n.URL, "note-"+itoa(n.ID), n.Person, n.Name)
			if err != nil {
				return err
			}
			if err := p.Store.SetNoteTask(ctx, n.ID, task); err != nil {
				return err
			}
		}
	}
	if p.state.Choices.Hellos {
		hellos, _, err := p.Store.Hellos(ctx, p.today, p.words.Hellos, 0)
		if err != nil {
			return err
		}
		for _, h := range hellos {
			if h.Task != "" || h.State != "open" {
				continue
			}
			var next []string
			for _, n := range h.Next {
				next = append(next, "- "+n.Text)
			}
			task, err := p.make(ctx, helloTitle(p.words.Language, h.Name), p.today, strings.Join(next, "\n"), "hello-"+p.today+"-"+itoa(h.ID), h.ID, h.Name)
			if err != nil {
				return err
			}
			if err := p.Store.SetPickTask(ctx, p.today, h.ID, task); err != nil {
				return err
			}
		}
	}
	if p.state.Choices.Dates {
		dates, err := p.Store.ComingDates(ctx, p.today, p.state.Choices.DatesAhead)
		if err != nil {
			return err
		}
		for _, d := range dates {
			if d.Died || (d.Before != nil && *d.Before < 0) {
				continue
			}
			if fresh, err := p.Store.DateTasked(ctx, d.ID, day.Year(d.Next)); err != nil {
				return err
			} else if !fresh {
				continue
			}
			if _, err := p.make(ctx, presentTitle(p.words.Language, d), d.Next, "", "date-"+itoa(d.ID)+"-"+d.Next[:4], d.Person, d.Name); err != nil {
				return errors.Join(err, p.Store.DateUntasked(ctx, d.ID))
			}
		}
	}
	return nil
}

func first(name string) string { w, _, _ := strings.Cut(name, " "); return w }

// spoke is a task that says the owner was with someone, or spoke to them.
var spoke = regexp.MustCompile(`(?i)(^|[^\p{L}])(call|ring|phone|meet|see|visit|lunch|dinner|coffee|breakfast|drinks?|write|text|message|email|chat|chiama|chiamare|telefona|telefonare|senti|sentire|incontra|incontrare|vedi|vedere|pranzo|cena|caff[eè]|colazione|aperitivo|scrivi|scrivere|visita|visitare)([^\p{L}]|$)`)

// proposeTasks proposes as moments the tasks done that say so.
func (p *passing) proposeTasks(ctx context.Context, done []opentodo.Task, since string) error {
	var events []store.Event
	for _, t := range done {
		if t.CompletedAt == nil || (t.Origin != nil && t.Origin.Provider == opentodo.Provider) || !spoke.MatchString(t.Title) {
			continue
		}
		events = append(events, store.Event{UID: t.ID, Title: t.Title, Day: day.Of(time.UnixMilli(*t.CompletedAt).In(p.words.Zone()))})
	}
	return p.Store.SaveEvents(ctx, otdTasks, since, p.today, events, p.Now())
}

func (p *passing) proposeEvents(ctx context.Context) error {
	from, to := day.Add(p.today, -14), day.Add(p.today, 60)
	list, err := p.client.Events(ctx, from, to)
	if err != nil {
		return theirs(err)
	}
	var events []store.Event
	for _, e := range list {
		on, at := inZone(e.Start, p.words.Zone())
		if !day.Valid(on) {
			continue
		}
		events = append(events, store.Event{UID: cmp.Or(e.UID, e.ID), Day: on, Time: at, Title: e.Title, Place: e.Location})
	}
	slices.SortFunc(events, func(a, b store.Event) int { return cmp.Or(cmp.Compare(a.Day, b.Day), cmp.Compare(a.Time, b.Time)) })
	p.did.Events = len(events)
	return p.Store.SaveEvents(ctx, otdCalendar, from, to, events, p.Now())
}

// inZone is the day and the hour of an event for the owner.
func inZone(d opentodo.Due, zone *time.Location) (on, at string) {
	if d.Time == "" || d.Zone == "" {
		return d.Date, d.Time
	}
	from, err := time.LoadLocation(d.Zone)
	if err != nil {
		return d.Date, d.Time
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", d.Date+" "+d.Time, from)
	if err != nil {
		return d.Date, d.Time
	}
	t = t.In(zone)
	return day.Of(t), t.Format("15:04")
}
