package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Kind is a kind of moment of the owner's own.
type Kind struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Silent ones do not count as having been in touch.
	Silent bool `json:"silent,omitempty"`
}

// Sections are the parts of a person's page, in the order they come unless the owner chose another.
var Sections = []string{"next", "promises", "remember", "moments", "life", "dates", "ties", "gifts", "fields", "reading"}

// Choices are how the owner likes things.
type Choices struct {
	// Hellos is how many people a day proposes; 0 none.
	Hellos int `json:"hellos"`
	// Before is how many days before a date to say so.
	Before int `json:"before"`
	// Memories says whether a day recalls what happened around it in other years.
	Memories bool `json:"memories"`
	// Timezone is the owner's, as Europe/Rome; empty is the server's.
	Timezone string `json:"timezone"`
	// Digest is the hour of the one notification of a day, as 08:00; empty is none.
	Digest string `json:"digest"`
	// Ahead is how many minutes before an appointment with someone to say what is open with them; 0 never.
	Ahead int `json:"ahead"`
	// Kinds are the kinds of moment of their own.
	Kinds []Kind `json:"kinds"`
	// Page is the parts of a person's page, in order; those left out are hidden.
	Page []string `json:"page"`
	// Sort is the order of the list: name, family, last, added.
	Sort string `json:"sort"`
	// Language is the one of notifications: en or it.
	Language string `json:"language"`
}

func defaults() Choices {
	return Choices{Hellos: 3, Before: 7, Memories: true, Digest: "08:30", Kinds: []Kind{}, Page: slices.Clone(Sections), Sort: "name", Language: "en"}
}

const choicesSetting = "choices"

// Choices reads them.
func (s *Store) Choices(ctx context.Context) (Choices, error) {
	c := defaults()
	raw, err := s.Setting(ctx, choicesSetting)
	if errors.Is(err, ErrNotFound) {
		return c, nil
	} else if err != nil {
		return c, err
	}
	return c, json.Unmarshal(raw, &c)
}

// SetChoices writes them. A kind that is in use cannot go.
func (s *Store) SetChoices(ctx context.Context, c Choices) (Choices, error) {
	if c.Hellos < 0 || c.Hellos > 10 {
		return c, invalid("hellos is between 0 and 10 a day")
	}
	if c.Before < 0 || c.Before > 60 {
		return c, invalid("before is between 0 and 60 days")
	}
	if _, err := time.LoadLocation(c.Timezone); err != nil || c.Timezone == "Local" {
		return c, invalid("there is no time zone %q: write it as Europe/Rome", c.Timezone)
	}
	if c.Digest != "" && !clock.MatchString(c.Digest) {
		return c, invalid("digest is an hour, as 08:30")
	}
	if c.Ahead < 0 || c.Ahead > 240 {
		return c, invalid("ahead is between 0 and 240 minutes")
	}
	if !slices.Contains([]string{"name", "family", "last", "added"}, c.Sort) {
		return c, invalid("sort is name, family, last or added")
	}
	if c.Language != "en" && c.Language != "it" {
		return c, invalid("language is en or it")
	}
	page := []string{}
	for _, p := range c.Page {
		if !slices.Contains(Sections, p) {
			return c, invalid("there is no section %q", p)
		}
		if !slices.Contains(page, p) {
			page = append(page, p)
		}
	}
	c.Page = page
	if len(c.Kinds) > 30 {
		return c, invalid("at most 30 kinds of your own")
	}
	kinds := []Kind{}
	for _, k := range c.Kinds {
		name, err := line("The name", k.Name)
		if err != nil {
			return c, err
		}
		if name == "" || slices.ContainsFunc(kinds, func(o Kind) bool { return strings.EqualFold(o.Name, name) || o.ID == k.ID && k.ID != "" }) {
			return c, invalid("each kind needs a name of its own")
		}
		if !strings.HasPrefix(k.ID, "k-") || len(k.ID) > 30 {
			k.ID = "k-" + strings.ToLower(NewID()[:8])
		}
		kinds = append(kinds, Kind{ID: k.ID, Name: name, Silent: k.Silent})
	}
	c.Kinds = kinds
	var used string
	raw, _ := json.Marshal(kinds)
	err := s.rd.QueryRowContext(ctx, `SELECT coalesce(min(kind), '') FROM moments WHERE kind LIKE 'k-%'
		AND kind NOT IN (SELECT json_extract(value, '$.id') FROM json_each(?))`, string(raw)).Scan(&used)
	if err != nil {
		return c, err
	}
	if used != "" {
		return c, invalid("a kind that moments have cannot be removed")
	}
	if raw, err = json.Marshal(c); err != nil {
		return c, err
	}
	return c, s.SetSetting(ctx, choicesSetting, raw)
}

// HasKind says whether there is such a kind of moment.
func (c Choices) HasKind(id string) bool {
	return slices.Contains(Kinds, id) || IsLife(id) || slices.ContainsFunc(c.Kinds, func(k Kind) bool { return k.ID == id })
}

// Zone is the owner's time zone.
func (c Choices) Zone() *time.Location {
	if c.Timezone != "" {
		if z, err := time.LoadLocation(c.Timezone); err == nil {
			return z
		}
	}
	return time.Local
}

// silentKinds are those that do not count as having been in touch, as JSON.
func (s *Store) silentKinds(ctx context.Context) (string, error) {
	c, err := s.Choices(ctx)
	silent := append([]string{"other"}, LifeKinds...)
	for _, k := range c.Kinds {
		if k.Silent {
			silent = append(silent, k.ID)
		}
	}
	raw, _ := json.Marshal(silent)
	return string(raw), err
}
