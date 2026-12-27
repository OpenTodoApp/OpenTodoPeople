package store

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/names"
)

// What is open between the owner and someone (OpenSpec: matters): the notes here, and the tasks of their OpenTodo that
// are about them. The tasks are a copy, made again at each pass; whom each is about is worked out when it is read, as
// for appointments, so that a new nickname or an undo counts at once.

// TaskKinds are what a task about someone can be: something the owner waits for, something to talk about, or to do.
var TaskKinds = []string{"waiting", "talk", "do"}

// OpenTask is a task open in the owner's OpenTodo.
type OpenTask struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
	Day   string `json:"day,omitempty"`
	URL   string `json:"url,omitempty"`
	// Done was ticked here, until the next pass takes it away.
	Done bool  `json:"done,omitempty"`
	With []Who `json:"with"`
	// Labels are the names of its labels there: one can be someone's.
	Labels []string `json:"-"`
}

// SaveTasks replaces the copy.
func (s *Store) SaveTasks(ctx context.Context, tasks []OpenTask) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM tasks"); err != nil {
			return err
		}
		for _, t := range tasks {
			labels, _ := json.Marshal(orEmpty(t.Labels))
			if _, err := tx.ExecContext(ctx, "INSERT INTO tasks (id, title, kind, day, url, labels) VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING",
				t.ID, clip(t.Title, maxLine), t.Kind, t.Day, t.URL, string(labels)); err != nil {
				return err
			}
		}
		return nil
	})
}

// TickTask notes that a task was done, or opened again. ErrNotFound when whoever acts cannot see it.
func (s *Store) TickTask(ctx context.Context, id string, done bool) error {
	return one(s.db.ExecContext(ctx, "UPDATE tasks SET done = ? WHERE id = ?", done, id))
}

// TaskFilter says which tasks to read.
type TaskFilter struct {
	ID     string
	Person int64
	Words  string // in the title
	// About leaves out those about nobody known.
	About bool
}

// Tasks lists the open tasks, by day, with whom each is about: those a label or the title names without a doubt, and
// those the owner said. One about someone private is not an outsider's to see.
func (s *Store) Tasks(ctx context.Context, f TaskFilter) ([]OpenTask, error) {
	if none, err := s.none(ctx, "tasks"); none || err != nil {
		return []OpenTask{}, err
	}
	known, people, err := s.Known(As(ctx, Actor{}))
	if err != nil {
		return nil, err
	}
	type said struct{ is, not []int64 }
	owner := map[string]said{}
	err = each(ctx, s.rd, "SELECT task_id, person_id, about FROM task_links ORDER BY id", nil, func(scan func(...any) error) error {
		var id string
		var person int64
		var about bool
		if err := scan(&id, &person, &about); err != nil {
			return err
		}
		x := owner[id]
		if about {
			x.is = append(x.is, person)
		} else {
			x.not = append(x.not, person)
		}
		owner[id] = x
		return nil
	})
	if err != nil {
		return nil, err
	}
	words := strings.Fields(names.Fold(f.Words))
	all := []OpenTask{}
	return all, each(ctx, s.rd, "SELECT id, title, kind, day, url, labels, done FROM tasks WHERE (?1 = '' OR id = ?1) ORDER BY done, day = '', day, title, id", []any{f.ID}, func(scan func(...any) error) error {
		t := OpenTask{With: []Who{}}
		var labels string
		if err := scan(&t.ID, &t.Title, &t.Kind, &t.Day, &t.URL, &labels, &t.Done); err != nil {
			return err
		}
		if err := json.Unmarshal([]byte(labels), &t.Labels); err != nil {
			return err
		}
		folded := names.Fold(t.Title)
		if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(folded, w) }) {
			return nil
		}
		ids := slices.Clone(owner[t.ID].is)
		for _, l := range t.Labels {
			if id, ok := known.Named(l); ok {
				ids = append(ids, id)
			}
		}
		ids = append(ids, known.Sure(t.Title)...)
		seen := map[int64]bool{}
		for _, id := range owner[t.ID].not {
			seen[id] = true
		}
		for _, id := range ids {
			p, ok := people[id]
			if ok && p.Private && Outside(ctx) {
				return nil
			}
			if !ok || seen[id] || p.Archived || p.DiedOn != "" {
				continue
			}
			seen[id] = true
			t.With = append(t.With, Who{ID: p.ID, Name: p.Name, Photo: p.Photo, Hue: p.Hue})
		}
		if (f.About && len(t.With) == 0) || (f.Person != 0 && !slices.ContainsFunc(t.With, func(w Who) bool { return w.ID == f.Person })) {
			return nil
		}
		all = append(all, t)
		return nil
	})
}

// LinkTask says that a task of OpenTodo is about someone, or that it is not though it names them.
func (s *Store) LinkTask(ctx context.Context, person int64, task string, about bool, now time.Time) (int64, error) {
	found, err := s.Tasks(ctx, TaskFilter{ID: task})
	if err != nil {
		return 0, err
	}
	if len(found) == 0 {
		return 0, ErrNotFound
	}
	what := map[bool]string{true: "task.linked", false: "task.unlinked"}[about]
	return s.change(ctx, now, what, func(c *Change) error {
		if c.label, err = c.see(person); err != nil {
			return err
		}
		var id int64
		err := c.tx.QueryRowContext(ctx, "SELECT id FROM task_links WHERE person_id = ? AND task_id = ?", person, task).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			_, err = c.insert("task_links", image{"person_id": person, "task_id": task, "about": about})
			return err
		} else if err != nil {
			return err
		}
		return c.update("task_links", id, image{"about": about})
	})
}

// Matter is one thing open between the owner and someone: a note here or a task there.
type Matter struct {
	Note *Note     `json:"note,omitempty"`
	Task *OpenTask `json:"task,omitempty"`
}

func (m Matter) day() string {
	if m.Note != nil {
		return m.Note.Day
	}
	return m.Task.Day
}

// Matters are the things open with someone.
type Matters struct {
	Person Who `json:"person"`
	// Waiting is what the owner waits for from them, Talk what they want to speak of, Mine what the owner has to do.
	Waiting []Matter `json:"waiting"`
	Talk    []Matter `json:"talk"`
	Mine    []Matter `json:"mine"`
}

// Matters reads what is open with some people, in the order given; with everyone when none is named, those with
// something open, by name.
func (s *Store) Matters(ctx context.Context, only ...int64) ([]Matters, error) {
	people, err := s.People(ctx)
	if err != nil {
		return nil, err
	}
	tasks, err := s.Tasks(ctx, TaskFilter{About: true})
	if err != nil {
		return nil, err
	}
	notes, err := s.Notes(ctx, NoteFilter{})
	if err != nil {
		return nil, err
	}
	by := map[int64]*Matters{}
	order := []int64{}
	for _, p := range people {
		if len(only) == 0 && !p.Archived && p.DiedOn == "" || slices.Contains(only, p.ID) {
			by[p.ID] = &Matters{Person: Who{ID: p.ID, Name: p.Name, Photo: p.Photo, Hue: p.Hue}, Waiting: []Matter{}, Talk: []Matter{}, Mine: []Matter{}}
			order = append(order, p.ID)
		}
	}
	ours := map[string]bool{} // tasks made of a note here, which is there already
	for i, n := range notes {
		if n.Task != "" {
			ours[n.Task] = true
		}
		m := by[n.Person]
		if m == nil {
			continue
		}
		it := Matter{Note: &notes[i]}
		switch {
		case n.Kind == "next":
			m.Talk = append(m.Talk, it)
		case n.Kind == "promise" && n.Who == "them":
			m.Waiting = append(m.Waiting, it)
		case n.Kind == "promise":
			m.Mine = append(m.Mine, it)
		}
	}
	for i, t := range tasks {
		if ours[t.ID] {
			continue
		}
		for _, w := range t.With {
			m := by[w.ID]
			if m == nil {
				continue
			}
			to := map[string]*[]Matter{"waiting": &m.Waiting, "talk": &m.Talk}[t.Kind]
			if to == nil {
				to = &m.Mine
			}
			*to = append(*to, Matter{Task: &tasks[i]})
		}
	}
	if len(only) > 0 {
		order = slices.DeleteFunc(slices.Clone(only), func(id int64) bool { return by[id] == nil })
	}
	all := []Matters{}
	for _, id := range order {
		m := by[id]
		if len(only) == 0 && len(m.Waiting)+len(m.Talk)+len(m.Mine) == 0 {
			continue
		}
		for _, list := range [][]Matter{m.Waiting, m.Talk, m.Mine} { // what has a day first
			slices.SortStableFunc(list, func(a, b Matter) int { return cmp.Compare(cmp.Or(a.day(), "9"), cmp.Or(b.day(), "9")) })
		}
		all = append(all, *m)
	}
	return all, nil
}
