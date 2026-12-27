package server

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/contacts"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// People in from a file and out to one (OpenSpec: files). What a file says is read into the same people as everything
// else, only adds, and is one change with its undo.
func (s *Server) fileRoutes() {
	s.handle("POST /api/v1/import", signedIn, s.importFile)
	s.handle("GET /api/v1/export", signedIn, s.export)
}

var errFile = &failure{http.StatusBadRequest, "file", "This file could not be read. Send a vCard (.vcf), a CSV from Google, Outlook, LinkedIn or a sheet, or Monica's JSON."}

// importFile reads a file of contacts. With preview it says what it would do and keeps nothing; columns says what each
// column of a CSV is, in order, when the guess is wrong.
func (s *Server) importFile(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	preview := q.Get("preview") == "1" || q.Get("preview") == "true"
	var list []store.Import
	var table *contacts.Table
	kind := "vcard"
	switch start := bytes.TrimLeft(raw, "\ufeff \r\n\t"); {
	case bytes.Contains(bytes.ToUpper(raw[:min(len(raw), 4096)]), []byte("BEGIN:VCARD")):
		list, err = contacts.ReadCards(raw)
	case bytes.HasPrefix(start, []byte("{")):
		kind = "monica"
		list, err = contacts.ReadMonica(raw)
	default:
		if table, err = contacts.ReadTable(raw); err != nil {
			break
		}
		kind = table.Kind
		if asked, ok := q["columns"]; ok {
			columns := strings.Split(asked[0], ",")
			if len(columns) != len(table.Header) {
				return errFile
			}
			for _, c := range columns {
				if c != "" && !slices.Contains(contacts.Targets, c) {
					return errFile
				}
			}
			table.Columns = columns
		}
		list = table.People(s.today(r.Context()))
	}
	if err != nil {
		s.Log.Info("a file of contacts could not be read", "kind", kind)
		return errFile
	}
	done, err := s.Store.ImportPeople(r.Context(), list, "people.imported", preview, s.Now())
	if err != nil {
		return err
	}
	if !preview {
		s.wakeLinks()
	}
	out := map[string]any{"kind": kind, "people": len(list), "done": done}
	if table != nil {
		out["table"], out["targets"] = table, contacts.Targets
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

var errFormat = &failure{http.StatusBadRequest, "format", "The format is vcf, csv or json."}

// export writes everyone, and with json everything, for elsewhere.
func (s *Server) export(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	ctx := r.Context()
	all, err := s.Store.Dossiers(ctx)
	if err != nil {
		return err
	}
	circles, err := s.Store.Circles(ctx)
	if err != nil {
		return err
	}
	name := map[int64]string{}
	for _, c := range circles {
		name[c.ID] = c.Name
	}
	format := r.URL.Query().Get("format")
	var out bytes.Buffer
	var kind string
	switch format {
	case "vcf":
		kind = "text/vcard; charset=utf-8"
		for i := range all {
			var picture []byte
			if all[i].Photo != "" {
				if _, picture, err = s.Store.Photo(ctx, all[i].Photo); err != nil {
					return err
				}
			}
			contacts.WriteCard(&out, &all[i], circleList(all[i].Circles, name), picture)
		}
	case "csv":
		kind = "text/csv; charset=utf-8"
		if err := writeCSV(&out, all, name); err != nil {
			return err
		}
	case "json":
		kind = "application/json; charset=utf-8"
		fields, err := s.Store.Fields(ctx)
		if err != nil {
			return err
		}
		moments, err := s.Store.AllMoments(ctx)
		if err != nil {
			return err
		}
		e := json.NewEncoder(&out)
		e.SetIndent("", "  ")
		if err := e.Encode(map[string]any{"app": "OpenTodo People", "version": s.Version, "exportedAt": s.Now().UTC(), "circles": nonNil(circles),
			"fields": nonNil(fields), "people": nonNil(all), "moments": nonNil(moments)}); err != nil {
			return err
		}
	default:
		return errFormat
	}
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", `attachment; filename="people-`+s.today(ctx)+"."+format+`"`)
	_, err = w.Write(out.Bytes()) // #nosec G705 -- a download, never shown as a page
	return err
}

func circleList(ids []int64, name map[int64]string) []string {
	var all []string
	for _, id := range ids {
		all = append(all, name[id])
	}
	return all
}

// writeCSV writes a row for each person, under the names an import reads back.
func writeCSV(out io.Writer, all []store.Dossier, circle map[int64]string) error {
	c := csv.NewWriter(out)
	header := []string{"name", "given", "family", "nickname", "pronouns", "birthday", "email", "email", "phone", "phone", "address", "link", "work", "role", "place",
		"timezone", "circles", "interests", "howMet", "metOn", "about", "remember", "lastMoment"}
	if err := c.Write(header); err != nil {
		return err
	}
	for _, d := range all {
		ways := map[string][]string{}
		for _, x := range d.Ways {
			ways[x.Kind] = append(ways[x.Kind], x.Value)
		}
		way := func(kind string, i int) string {
			if i < len(ways[kind]) {
				return ways[kind][i]
			}
			return ""
		}
		birthday := ""
		for _, x := range d.Dates {
			if x.Kind == "birthday" {
				birthday = x.On()
			}
		}
		var remember []string
		for _, n := range d.Notes {
			if n.Kind == "remember" {
				remember = append(remember, n.Text)
			}
		}
		row := []string{d.Name, d.Given, d.Family, d.Nickname, d.Pronouns, birthday, way("email", 0), way("email", 1), way("phone", 0), way("phone", 1), way("address", 0), way("link", 0),
			d.Work, d.Role, d.Place, d.Timezone, strings.Join(circleList(d.Circles, circle), ", "), strings.Join(d.Interests, ", "), d.HowMet, d.MetOn, d.About, strings.Join(remember, "\n"), d.Last}
		for i, v := range row {
			// A sheet would run a cell that starts so as a formula.
			if v != "" && strings.ContainsRune("=@\t\r", rune(v[0])) {
				row[i] = "'" + v
			}
		}
		if err := c.Write(row); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}
