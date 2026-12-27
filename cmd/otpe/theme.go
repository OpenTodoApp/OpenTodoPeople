package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"text/tabwriter"
)

type look struct {
	Mode, Light, Dark, Accent string
	Themes                    []struct{ ID, Name, Author, Kind string }
}

// find gives the full id of a theme named with or without where it comes from: nord, builtin:nord.
func (l look) find(id string) (full, side string, err error) {
	for _, t := range l.Themes {
		if t.ID == id || t.ID == "builtin:"+id || t.ID == "user:"+id {
			return t.ID, t.Kind, nil
		}
	}
	return "", "", fmt.Errorf("no theme %q: otpe theme lists them", id)
}

// theme shows how the app looks, or changes it: each word is a mode, a theme, or an accent: #rrggbb, or "accent" for the
// theme's own.
func theme(c *command) error {
	var file, rm string
	words, err := c.flags(func(fs *flag.FlagSet) {
		fs.StringVar(&file, "file", "", "")
		fs.StringVar(&rm, "rm", "", "")
	})
	if err != nil {
		return err
	}
	ctx, out := c.ctx, c.out
	const path = "/api/v1/appearance"
	var raw json.RawMessage
	change := map[string]any{}
	switch {
	case file != "":
		var doc []byte
		if doc, err = os.ReadFile(file); err != nil { // #nosec G304 G703 -- the person names the file on their own command line
			return err
		}
		if !json.Valid(doc) {
			return fmt.Errorf("%s is not a theme file", file)
		}
		err = c.call(ctx, "POST", path+"/themes", map[string]any{"theme": json.RawMessage(doc), "use": true}, &raw)
	case rm != "":
		err = c.call(ctx, "DELETE", path+"/themes/"+strings.TrimPrefix(rm, "user:"), nil, &raw)
	default:
		err = c.call(ctx, "GET", path, nil, &raw)
	}
	if err != nil {
		return err
	}
	var l look
	if err := json.Unmarshal(raw, &l); err != nil {
		return err
	}
	if len(words) > 0 {
		for _, w := range words {
			if slices.Contains([]string{"system", "light", "dark"}, w) {
				change["mode"] = w
				continue
			}
			if w == "accent" || strings.HasPrefix(w, "#") {
				change["accent"] = strings.TrimPrefix(w, "accent")
				continue
			}
			id, side, err := l.find(w)
			if err != nil {
				return err
			}
			change[side] = id
		}
		if err := c.call(ctx, "PATCH", path, change, &raw); err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &l); err != nil {
			return err
		}
	}
	if c.json {
		_, err := fmt.Fprintf(out, "%s\n", raw)
		return err
	}
	fmt.Fprintf(out, "Mode: %s\nAccent: %s\n\n", l.Mode, cmp.Or(l.Accent, "the theme's"))
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	for _, t := range l.Themes {
		used := ""
		if t.ID == l.Light || t.ID == l.Dark {
			used = "in use"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", strings.TrimPrefix(strings.TrimPrefix(t.ID, "builtin:"), "user:"), t.Name, t.Kind, t.Author, used)
	}
	return w.Flush()
}
