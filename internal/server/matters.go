package server

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/opentodo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// What is open with someone, and the tasks of the owner's OpenTodo that are about people (OpenSpec: matters). Whom a
// task is about is worked out here, from its labels and its title: nobody needs an account there, and no name is sent.

func (s *Server) matterRoutes() {
	s.handle("GET /api/v1/matters", signedIn, s.matters)
	s.handle("GET /api/v1/tasks", signedIn, s.tasks)
	s.handle("POST /api/v1/tasks/{task}/done", signedIn, s.tickTask)
	s.handle("POST /api/v1/people/{id}/tasks", signedIn, s.linkTask)
	s.handle("GET /api/v1/ties", signedIn, s.ties)
}

// personAsked is the person a query is about; 0 when it names none.
func personAsked(r *http.Request) (int64, error) {
	v := r.URL.Query().Get("person")
	if v == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id <= 0 {
		return 0, errNotFound
	}
	return id, nil
}

func (s *Server) matters(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := personAsked(r)
	if err != nil {
		return err
	}
	var only []int64
	if id != 0 {
		only = []int64{id}
	}
	list, err := s.Store.Matters(r.Context(), only...)
	if err != nil {
		return err
	}
	if id != 0 && len(list) == 0 {
		return errNotFound
	}
	s.answer(w, http.StatusOK, map[string]any{"people": list})
	return nil
}

func (s *Server) tasks(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := personAsked(r)
	if err != nil {
		return err
	}
	list, err := s.Store.Tasks(r.Context(), store.TaskFilter{Person: id, Words: r.URL.Query().Get("q"), About: r.URL.Query().Get("about") == "true"})
	if err != nil {
		return err
	}
	list = slices.DeleteFunc(list, func(t store.OpenTask) bool { return t.Done })
	s.answer(w, http.StatusOK, map[string]any{"tasks": list[:min(len(list), 200)]})
	return nil
}

// tickTask completes a task where it is, in OpenTodo, or opens it again.
func (s *Server) tickTask(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	in := struct {
		Done bool `json:"done"`
	}{true}
	if err := read(r, &in); err != nil {
		return err
	}
	id := r.PathValue("task")
	found, err := s.Store.Tasks(r.Context(), store.TaskFilter{ID: id})
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return errNotFound
	}
	if !s.Demo { // whose tasks are made up
		_, c, err := s.otdClient(r.Context())
		if err != nil {
			return err
		}
		if in.Done {
			err = c.Complete(r.Context(), id, s.Now())
		} else {
			err = c.Reopen(r.Context(), id)
		}
		if err != nil && !errors.Is(err, opentodo.ErrGone) {
			t := otdTried{}
			t.failed(err)
			return &failure{http.StatusBadGateway, "opentodo_" + t.Why, t.Problem}
		}
	}
	if err := s.Store.TickTask(r.Context(), id, in.Done); err != nil {
		return err
	}
	found[0].Done = in.Done
	s.answer(w, http.StatusOK, map[string]any{"task": found[0]})
	return nil
}

func (s *Server) linkTask(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	in := struct {
		Task string `json:"task"`
		// About false says that it is not about them, though it names them.
		About bool `json:"about"`
	}{About: true}
	if err := read(r, &in); err != nil {
		return err
	}
	change, err := s.Store.LinkTask(r.Context(), id, in.Task, in.About, s.Now())
	if err != nil {
		return err
	}
	return s.changed(w, http.StatusOK, change, nil)
}

// ties lists who is something to whom.
func (s *Server) ties(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.AllTies(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"ties": list})
	return nil
}

// otdOpenEvery is how often the open tasks are read, which can be many.
const otdOpenEvery = 10 * time.Minute

// The labels that say that a task waits for someone, or is to talk about, when the owner chose none.
var (
	waitingWords = []string{"waiting", "waiting for", "waiting on", "delegated", "in attesa", "attesa", "aspetto", "delegato"}
	talkWords    = []string{"talk", "to talk", "agenda", "agendas", "discuss", "to discuss", "parlare", "da parlare", "parlarne", "discutere"}
)

// copyTasks copies the open tasks, to show those about someone beside them. Those People made are there as what they
// were made of.
func (p *passing) copyTasks(ctx context.Context) error {
	open, err := p.client.Open(ctx)
	if err != nil {
		return theirs(err)
	}
	labels, err := p.client.Labels(ctx)
	if err != nil {
		return theirs(err)
	}
	name := map[string]string{}
	waiting, talk := map[string]bool{}, map[string]bool{}
	for _, l := range labels {
		name[l.ID] = l.Name
		is := func(chosen string, words []string) bool {
			if chosen != "" {
				return chosen == l.ID
			}
			return slices.Contains(words, strings.TrimLeft(names.Fold(strings.TrimSpace(l.Name)), "@#"))
		}
		waiting[l.ID], talk[l.ID] = is(p.state.Choices.WaitingLabel, waitingWords), is(p.state.Choices.TalkLabel, talkWords)
	}
	tasks := make([]store.OpenTask, 0, len(open))
	for _, t := range open {
		if t.CompletedAt != nil || t.DeletedAt != nil || t.ID == "" || t.Origin != nil && t.Origin.Provider == opentodo.Provider {
			continue
		}
		x := store.OpenTask{ID: t.ID, Title: t.Title, Kind: "do", URL: p.client.Base() + "/task/" + t.ID}
		if t.Due != nil {
			x.Day, _ = inZone(*t.Due, p.words.Zone())
		}
		for _, l := range t.Labels {
			switch {
			case waiting[l]:
				x.Kind = "waiting"
			case talk[l]:
				x.Kind = cmp.Or(map[string]string{"waiting": "waiting"}[x.Kind], "talk")
			case name[l] != "":
				x.Labels = append(x.Labels, name[l])
			}
		}
		tasks = append(tasks, x)
	}
	p.state.OpenedAt = p.Now().UTC()
	return p.Store.SaveTasks(ctx, tasks)
}
