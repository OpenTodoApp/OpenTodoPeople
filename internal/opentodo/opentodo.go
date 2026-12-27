// Package opentodo speaks to a person's own OpenTodo through its HTTP API (OpenTodo's docs/api.md), with an API token
// the person made there. It is a small client of the few routes People needs: who the token is, the projects and labels
// to choose from, tasks (create, read, change, and those completed since a time), and the events of its calendars.
package opentodo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/outbound"
)

// Provider names People in the origin of the tasks it makes, so OpenTodo shows where they came from.
const Provider = "opentodo-people"

// Errors a person can act on.
var (
	ErrToken    = errors.New("OpenTodo refused the token")
	ErrReadOnly = errors.New("the token can only read: make one with full access, or an agent token with writes on")
	ErrAddress  = errors.New("this is not an OpenTodo address")
	ErrGone     = errors.New("the task is no longer in OpenTodo")

	errNotThere = errors.New("OpenTodo answered 404")
)

// Client reaches one OpenTodo as one person.
type Client struct {
	base  string
	token string
	out   *outbound.Client
}

// New makes a client for the OpenTodo at address (its root, such as https://todo.example.com).
func New(out *outbound.Client, address, token string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return nil, ErrAddress
	}
	if err := out.Check(u); err != nil {
		return nil, err
	}
	u.Path, u.RawQuery, u.Fragment = strings.TrimRight(u.Path, "/"), "", ""
	return &Client{base: u.String(), token: strings.TrimSpace(token), out: out}, nil
}

// Base is the address as it is used.
func (c *Client) Base() string { return c.base }

// Origin says where a task came from: the person it is about.
type Origin struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider,omitempty"`
	ID       string `json:"id,omitempty"`
	URL      string `json:"url,omitempty"`
	Title    string `json:"title,omitempty"`
}

// Due is a day, and an hour when there is one, in the zone it names or in any.
type Due struct {
	Date string `json:"date"`
	Time string `json:"time,omitempty"`
	Zone string `json:"tz,omitempty"`
}

// Event is an appointment of a calendar shown in OpenTodo.
type Event struct {
	ID       string `json:"id"`
	UID      string `json:"uid"`
	Title    string `json:"summary"`
	Location string `json:"location"`
	Start    Due    `json:"start"`
}

// Task is the part of an OpenTodo task People reads or writes.
type Task struct {
	ID          string   `json:"id,omitempty"`
	Title       string   `json:"title,omitempty"`
	Description *string  `json:"description,omitempty"`
	ProjectID   *string  `json:"project_id,omitempty"`
	Labels      []string `json:"labels,omitempty"`
	Due         *Due     `json:"due,omitempty"`
	Origin      *Origin  `json:"origin,omitempty"`
	CompletedAt *int64   `json:"completed_at,omitempty"`
	DeletedAt   *int64   `json:"deleted_at,omitempty"`
}

// Named is a project or a label.
type Named struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Archived bool   `json:"archived,omitempty"`
	Deleted  *int64 `json:"deleted_at,omitempty"`
}

// Me says whose the token is, and refuses a token that cannot write.
func (c *Client) Me(ctx context.Context) (string, error) {
	var me struct {
		User struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"user"`
		Auth struct {
			Scope         string `json:"scope"`
			WritesAllowed *bool  `json:"writes_allowed"`
		} `json:"auth"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/me", nil, &me); err != nil {
		return "", err
	}
	if me.Auth.Scope == "read" || (me.Auth.Scope == "agent" && me.Auth.WritesAllowed != nil && !*me.Auth.WritesAllowed) {
		return "", ErrReadOnly
	}
	name := me.User.Name
	if name == "" {
		name = me.User.Email
	}
	if name == "" {
		return "", ErrAddress
	}
	return name, nil
}

// Projects lists the live projects.
func (c *Client) Projects(ctx context.Context) ([]Named, error) {
	var out struct {
		Projects []Named `json:"projects"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/projects", nil, &out)
	return live(out.Projects), err
}

// Labels lists the live labels.
func (c *Client) Labels(ctx context.Context) ([]Named, error) {
	var out struct {
		Labels []Named `json:"labels"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/labels", nil, &out)
	return live(out.Labels), err
}

func live(all []Named) []Named {
	out := []Named{}
	for _, n := range all {
		if n.Deleted == nil && !n.Archived {
			out = append(out, n)
		}
	}
	return out
}

// Create makes a task; key makes a repeated create (after a lost answer) make it once.
func (c *Client) Create(ctx context.Context, t Task, key string) (*Task, error) {
	var out Task
	return &out, c.send(ctx, http.MethodPost, "/api/v1/tasks", t, &out, key)
}

// Get reads a task; ErrGone when it was deleted.
func (c *Client) Get(ctx context.Context, id string) (*Task, error) {
	var out Task
	if err := c.do(ctx, http.MethodGet, "/api/v1/tasks/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	if out.DeletedAt != nil {
		return nil, ErrGone
	}
	return &out, nil
}

// Change writes the fields of t that are set.
func (c *Client) Change(ctx context.Context, id string, t Task) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/tasks/"+url.PathEscape(id), t, nil)
}

// Complete completes a task at a time.
func (c *Client) Complete(ctx context.Context, id string, at time.Time) error {
	ms := at.UnixMilli()
	return c.Change(ctx, id, Task{CompletedAt: &ms})
}

// Reopen opens a completed task again.
func (c *Client) Reopen(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodPatch, "/api/v1/tasks/"+url.PathEscape(id), map[string]any{"completed_at": nil}, nil)
}

// Open lists the open tasks. An OpenTodo that cannot filter, because it is encrypted or older, gives them all.
func (c *Client) Open(ctx context.Context) ([]Task, error) {
	var out struct {
		Tasks []Task `json:"tasks"`
	}
	err := c.do(ctx, http.MethodPost, "/api/v1/tasks/query", map[string]string{"query": "no date | !no date"}, &out)
	if err == nil || errors.Is(err, ErrToken) || errors.Is(err, outbound.ErrRefused) {
		return out.Tasks, err
	}
	out.Tasks = nil
	err = c.do(ctx, http.MethodGet, "/api/v1/tasks", nil, &out)
	return out.Tasks, err
}

// CompletedSince lists the tasks completed at or after since.
func (c *Client) CompletedSince(ctx context.Context, since time.Time) ([]Task, error) {
	var out struct {
		Tasks []Task `json:"tasks"`
	}
	q := url.Values{"completed_after": {fmt.Sprint(since.UnixMilli())}}
	err := c.do(ctx, http.MethodGet, "/api/v1/tasks?"+q.Encode(), nil, &out)
	return out.Tasks, err
}

// Events lists the appointments between two days, both in it: at most 92 days. None when that OpenTodo shows no calendars.
func (c *Client) Events(ctx context.Context, from, to string) ([]Event, error) {
	var out struct {
		Events []Event `json:"events"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/calendar-feeds/events?"+url.Values{"from": {from}, "to": {to}}.Encode(), nil, &out)
	if errors.Is(err, errNotThere) {
		return nil, nil
	}
	return out.Events, err
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	return c.send(ctx, method, path, in, out, "")
}

func (c *Client) send(ctx context.Context, method, path string, in, out any, key string) error {
	h := http.Header{"Authorization": {"Bearer " + c.token}, "Accept": {"application/json"}}
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
		h.Set("Content-Type", "application/json")
	}
	if key != "" {
		h.Set("Idempotency-Key", key)
	}
	a, err := c.out.Send(ctx, method, c.base+path, h, body, 16<<20)
	if err != nil {
		return err
	}
	switch {
	case a.Status == http.StatusUnauthorized:
		return ErrToken
	case a.Status == http.StatusForbidden && bytes.Contains(a.Body, []byte("insufficient_scope")):
		return ErrReadOnly
	case a.Status == http.StatusNotFound && strings.HasPrefix(path, "/api/v1/tasks/"):
		return ErrGone
	case a.Status == http.StatusNotFound:
		return errNotThere
	case a.Status < 200 || a.Status > 299:
		return fmt.Errorf("OpenTodo answered %d: %s", a.Status, problem(a.Body))
	}
	if out == nil || len(a.Body) == 0 {
		return nil
	}
	if err := json.Unmarshal(a.Body, out); err != nil {
		return ErrAddress
	}
	return nil
}

// problem is the message of an OpenTodo error, or the start of the answer.
func problem(body []byte) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	s := strings.TrimSpace(string(body))
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}
