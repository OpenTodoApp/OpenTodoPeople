package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/contacts"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/photo"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// People in from a file and out to one (OpenSpec: files). What a file says is read into the same people as everything
// else, only adds, and is one change with its undo.
func (s *Server) fileRoutes() {
	s.handle("POST /api/v1/import", signedIn, s.importFile)
	s.handle("GET /api/v1/export", signedIn, s.export)
}

var errFile = &failure{http.StatusBadRequest, "file", "This file could not be read. Send a vCard (.vcf), a CSV from Google, Outlook, LinkedIn or a sheet, Monica's JSON, or what People itself exported (.zip or .json)."}

// importFile reads a file of contacts. With preview it says what it would do and keeps nothing; columns says what each
// column of a CSV is, in order, when the guess is wrong; only keeps some of them, by their place in the names of the preview.
func (s *Server) importFile(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	// An archive with every photo takes longer than a request has.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(10 * time.Minute)) // of the network, not of the owner's day
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	q := r.URL.Query()
	preview := q.Get("preview") == "1" || q.Get("preview") == "true"
	var list []store.Import
	var archive *store.Archive // of another People
	var table *contacts.Table
	kind := "vcard"
	switch start := bytes.TrimLeft(raw, "\ufeff \r\n\t"); {
	case bytes.Contains(bytes.ToUpper(raw[:min(len(raw), 4096)]), []byte("BEGIN:VCARD")):
		list, err = contacts.ReadCards(raw)
	case bytes.HasPrefix(raw, []byte("PK\x03\x04")):
		kind = "people"
		archive, err = unzipped(raw)
	case bytes.HasPrefix(start, []byte("{")):
		kind = "people"
		if archive, err = contacts.ReadOwn(raw, func(string) []byte { return nil }); err != nil {
			kind = "monica"
			list, err = contacts.ReadMonica(raw)
		}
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
	own := archive != nil
	if !own {
		archive = &store.Archive{People: list}
	}
	if only := q.Get("only"); only != "" {
		if err := pickImports(archive, only); err != nil {
			return errFile
		}
	}
	list = archive.People
	if own {
		if err := s.prepare(r.Context(), archive, preview); err != nil {
			return err
		}
	}
	done, err := s.Store.ImportArchive(r.Context(), archive, "people.imported", preview, s.Now())
	if err != nil {
		return err
	}
	if !preview {
		s.wakeLinks()
	}
	out := map[string]any{"kind": kind, "people": len(list), "done": done}
	if preview {
		names := make([]string, len(list))
		for i, p := range list {
			if p.Name != nil {
				names[i] = *p.Name
			}
		}
		out["names"] = names
	}
	if table != nil {
		out["table"], out["targets"] = table, contacts.Targets
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// pickImports keeps the ones at some places of a list, written as 0-4,8.
func pickImports(a *store.Archive, only string) error {
	list := a.People
	at := map[int]int{} // where each goes
	var kept []store.Import
	for part := range strings.SplitSeq(only, ",") {
		a, b, ranged := strings.Cut(part, "-")
		from, err := strconv.Atoi(a)
		to := from
		if err == nil && ranged {
			to, err = strconv.Atoi(b)
		}
		if err != nil || from < 0 || to < from || to >= len(list) {
			return errFile
		}
		for i := from; i <= to; i++ {
			if _, twice := at[i]; !twice {
				at[i] = len(kept)
				kept = append(kept, list[i])
			}
		}
	}
	for i := range kept {
		var ties []store.ImportTie
		for _, t := range kept[i].Ties {
			if to, ok := at[t.To]; ok {
				ties = append(ties, store.ImportTie{To: to, Kind: t.Kind})
			}
		}
		kept[i].Ties = ties
	}
	a.People = kept
	for i := range a.Moments {
		var with []int
		for _, x := range a.Moments[i].With {
			if to, ok := at[x]; ok {
				with = append(with, to)
			}
		}
		a.Moments[i].With = with
	}
	return nil
}

// Of an archive: how large everything in it may be once open, and how many files. A small one can say it is huge.
const (
	mostArchived = 1 << 30
	mostFiles    = 50_000
)

// unzipped reads the archive of another People: its JSON and the photos beside it. Nothing of it is written to the disk,
// and only the names an export has are looked for.
func unzipped(raw []byte) (*store.Archive, error) {
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(z.File) > mostFiles {
		return nil, errFile
	}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		files[f.Name] = f
	}
	left := int64(mostArchived)
	open := func(name string, most int64) []byte {
		f := files[name]
		if f == nil {
			return nil
		}
		r, err := f.Open()
		if err != nil {
			return nil
		}
		defer func() { _ = r.Close() }()
		most = min(most, left)
		data, err := io.ReadAll(io.LimitReader(r, most+1))
		if err != nil || int64(len(data)) > most {
			return nil
		}
		left -= int64(len(data))
		return data
	}
	return contacts.ReadOwn(open("people.json", maxImport*4), func(hash string) []byte { return open("photos/"+hash+".jpg", maxPhoto) })
}

// prepare makes the pictures of an archive again, as any that is sent, and adds the owner's own kinds of moment that
// are not here. To look at it does neither.
func (s *Server) prepare(ctx context.Context, a *store.Archive, preview bool) error {
	c, err := s.Store.Choices(ctx)
	if err != nil {
		return err
	}
	had := len(c.Kinds)
	for _, k := range a.Kinds {
		if !c.HasKind(k.ID) {
			c.Kinds = append(c.Kinds, k)
		}
	}
	if len(c.Kinds) > had && !preview {
		if _, err := s.Store.SetChoices(ctx, c); err != nil && !errors.As(err, new(store.Invalid)) {
			return err
		}
	}
	if preview {
		return nil
	}
	for i := range a.People {
		p := &a.People[i]
		if len(p.Photo) == 0 {
			continue
		}
		made, err := photo.Make(p.Photo)
		if err != nil {
			made = nil
		}
		p.Photo, p.PhotoType = made, photo.Type
	}
	for _, m := range a.Moments {
		for i := range m.Photos {
			p := &m.Photos[i]
			if p.Whole, p.Small, p.Width, p.Height, err = photo.Pair(p.Whole); err != nil {
				p.Small = nil // not a picture: it is left out
			}
			p.Type = photo.Type
		}
	}
	return nil
}

var errFormat = &failure{http.StatusBadRequest, "format", "The format is vcf, csv, json or zip."}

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
	case "json", "zip":
		kind = "application/json; charset=utf-8"
		fields, err := s.Store.Fields(ctx)
		if err != nil {
			return err
		}
		choices, err := s.Store.Choices(ctx)
		if err != nil {
			return err
		}
		cards := map[int64]string{} // by which another People knows them again
		for _, p := range all {
			cards[p.ID] = p.UID
		}
		moments, err := s.Store.AllMoments(ctx)
		if err != nil {
			return err
		}
		e := json.NewEncoder(&out)
		e.SetIndent("", "  ")
		if err := e.Encode(map[string]any{"app": "OpenTodo People", "version": s.Version, "exportedAt": s.Now().UTC(), "circles": nonNil(circles), "cards": cards, "kinds": nonNil(choices.Kinds),
			"fields": nonNil(fields), "people": nonNil(all), "moments": nonNil(moments)}); err != nil {
			return err
		}
		if format == "zip" {
			s.download(ctx, w, "application/zip", format)
			if err := s.zipped(ctx, w, out.Bytes(), all, moments); err != nil {
				s.Log.Error("an archive ended before its end", "error", err)
				panic(http.ErrAbortHandler) // cut, so that nobody keeps half of it for the whole
			}
			return nil
		}
	default:
		return errFormat
	}
	s.download(ctx, w, kind, format)
	_, err = w.Write(out.Bytes()) // #nosec G705 -- a download, never shown as a page
	return err
}

// download says that what follows is a file to keep.
func (s *Server) download(ctx context.Context, w http.ResponseWriter, kind, ending string) {
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", `attachment; filename="people-`+s.today(ctx)+"."+ending+`"`)
}

// zipped writes an archive with the JSON of everything and the photos beside it under the names it calls them, one at a
// time: years of photos are more than a small server's memory.
func (s *Server) zipped(ctx context.Context, out io.Writer, everything []byte, all []store.Dossier, moments []store.Moment) error {
	z := zip.NewWriter(out)
	file := func(name string, method uint16, data []byte) error {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: s.Now()})
		if err == nil {
			_, err = w.Write(data)
		}
		return err
	}
	if err := file("people.json", zip.Deflate, everything); err != nil {
		return err
	}
	done := map[string]bool{"": true}
	add := func(hash string) error {
		if done[hash] {
			return nil
		}
		done[hash] = true
		_, data, err := s.Store.Photo(ctx, hash)
		if err != nil {
			return err
		}
		return file("photos/"+hash+".jpg", zip.Store, data)
	}
	for _, p := range all {
		if err := add(p.Photo); err != nil {
			return err
		}
	}
	for _, m := range moments {
		for _, p := range m.Photos {
			if err := add(p.Photo); err != nil {
				return err
			}
		}
	}
	return z.Close()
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
