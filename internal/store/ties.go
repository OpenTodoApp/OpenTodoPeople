package store

import (
	"context"
	"strings"
	"time"
)

// Tie is what another person is to someone: their sister, their colleague.
type Tie struct {
	ID     int64  `json:"id"`
	Person int64  `json:"person"` // the other one
	Name   string `json:"name"`
	Kind   string `json:"kind"`
}

// ties that are not the same from both sides. The rest is: a friend's friend, a sibling's sibling.
var reciprocal = map[string]string{
	"parent": "child", "child": "parent",
	"grandparent": "grandchild", "grandchild": "grandparent",
	"auntuncle": "niecenephew", "niecenephew": "auntuncle",
	"manager": "report", "report": "manager",
	"mentor": "mentee", "mentee": "mentor",
	"introducer": "introduced", "introduced": "introducer", // who made them known to the owner
}

// TieKinds are those the app has a word for; any other word works too.
var TieKinds = []string{"partner", "spouse", "ex", "parent", "child", "sibling", "grandparent", "grandchild", "auntuncle", "niecenephew",
	"cousin", "relative", "friend", "neighbour", "housemate", "colleague", "manager", "report", "mentor", "mentee", "introducer", "introduced"}

func (s *Store) ties(ctx context.Context, only int64) (map[int64][]Tie, error) {
	all := map[int64][]Tie{}
	hidden := ""
	if Outside(ctx) {
		hidden = " AND p.private = 0"
	}
	return all, each(ctx, s.rd, `SELECT t.me, t.id, p.id, p.name, t.kind FROM (
		SELECT id, a AS me, b AS other, kind FROM ties UNION ALL SELECT id, b, a, back FROM ties) t
		JOIN people p ON p.id = t.other WHERE (?1 = 0 OR t.me = ?1)`+hidden+` ORDER BY t.id`, []any{only}, func(scan func(...any) error) error {
		var me int64
		var t Tie
		err := scan(&me, &t.ID, &t.Person, &t.Name, &t.Kind)
		all[me] = append(all[me], t)
		return err
	})
}

// AddTie says that other is kind to person: their sister, their colleague.
func (s *Store) AddTie(ctx context.Context, person, other int64, kind string, now time.Time) (id, change int64, err error) {
	change, err = s.change(ctx, now, "tie.added", func(c *Change) error {
		id, err = c.addTie(person, other, kind)
		return err
	})
	return id, change, err
}

func (c *Change) addTie(person, other int64, kind string) (int64, error) {
	kind, err := line("The tie", kind)
	if err != nil {
		return 0, err
	}
	if kind == "" {
		return 0, invalid("say what they are: %s, or a word of yours", strings.Join(TieKinds, ", "))
	}
	if person == other {
		return 0, invalid("a tie is between two people")
	}
	name, err := c.see(person)
	if err != nil {
		return 0, err
	}
	otherName, err := c.see(other)
	if err != nil {
		return 0, err
	}
	c.label = name + ", " + otherName
	back := kind
	if b, ok := reciprocal[kind]; ok {
		back = b
	}
	ids, err := c.ids("SELECT id FROM ties WHERE a = ?1 AND b = ?2 AND kind = ?3 OR a = ?2 AND b = ?1 AND back = ?3", person, other, kind)
	if err != nil {
		return 0, err
	}
	if len(ids) > 0 {
		return ids[0], nil
	}
	return c.insert("ties", image{"a": person, "b": other, "kind": kind, "back": back})
}

// RemoveTie removes a tie.
func (s *Store) RemoveTie(ctx context.Context, id int64, now time.Time) (int64, error) {
	return s.change(ctx, now, "tie.removed", func(c *Change) error {
		t, err := c.row("ties", id)
		if err != nil {
			return err
		}
		a, err := c.see(t["a"].(int64))
		if err != nil {
			return err
		}
		b, err := c.see(t["b"].(int64))
		if err != nil {
			return err
		}
		c.label = a + ", " + b
		return c.remove("ties", id)
	})
}
