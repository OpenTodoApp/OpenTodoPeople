package server

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// way says how a route's feature is reached besides the app: the MCP tool and the otpe command that do the same, or
// why it is the app's alone. Every feature is on the API, MCP and the CLI (AGENTS.md), so a route with
// neither a tool and a command nor a reason is a gap: gap names what is missing, until it is closed.
type way struct {
	mcp, cli string // tools of mcpTools, separated by spaces; an otpe command, with its flag if it takes one
	only     string // why the app alone does it: a secret, the browser, signing in
	gap      string // what is still missing
}

// maxGaps only goes down: close a gap, then lower it.
const maxGaps = 0

// ways is every /api/v1 route, by its pattern.
var ways = map[string]way{
	"GET /api/v1/status":                    {only: "who is signed in: the app asks at start, otpe whoami prints it, an MCP client is signed in by its token"},
	"POST /api/v1/setup":                    {only: "the account is made once, in the browser, with the code in the log"},
	"POST /api/v1/signin":                   {only: "signing in makes a browser session"},
	"POST /api/v1/signout":                  {only: "ends a browser session"},
	"POST /api/v1/password":                 {only: "changes the password"},
	"GET /api/v1/tokens":                    {only: "tokens are made and revoked by the person"},
	"POST /api/v1/tokens":                   {only: "tokens are made and revoked by the person"},
	"DELETE /api/v1/tokens/{id}":            {only: "tokens are made and revoked by the person"},
	"POST /api/v1/demo":                     {only: "the public demo's visitors"},
	"GET /api/v1/oidc/start":                {only: "signing in makes a browser session"},
	"GET /api/v1/oidc/callback":             {only: "signing in makes a browser session"},
	"POST /api/v1/oidc/connect":             {only: "changes how the person signs in, with their password"},
	"POST /api/v1/oidc/disconnect":          {only: "changes how the person signs in, with their password"},
	"PATCH /api/v1/me":                      {only: "the person's own name"},
	"PUT /api/v1/me/email":                  {only: "changes the address the person signs in with, with their password"},
	"PUT /api/v1/me/face":                   {only: "how the app draws the person"},
	"PUT /api/v1/me/picture":                {only: "how the app draws the person"},
	"GET /api/v1/me/picture":                {only: "the person's photo, for the app"},
	"GET /api/v1/today":                     {mcp: "get_today", cli: "today"},
	"POST /api/v1/today/more":               {mcp: "more_hellos", cli: "today -more"},
	"POST /api/v1/people/{id}/rest":         {mcp: "not_now", cli: "rest"},
	"GET /api/v1/appointments":              {mcp: "list_appointments", cli: "appointments"},
	"POST /api/v1/appointments/{id}/keep":   {mcp: "keep_appointment", cli: "appointments -keep"},
	"DELETE /api/v1/appointments/{id}":      {mcp: "drop_appointment", cli: "appointments -drop"},
	"POST /api/v1/capture":                  {mcp: "read_sentence", cli: "add"},
	"POST /api/v1/capture/save":             {mcp: "save_items", cli: "add"},
	"GET /api/v1/search":                    {mcp: "search", cli: "search"},
	"GET /api/v1/people":                    {mcp: "list_people", cli: "people"},
	"POST /api/v1/people":                   {mcp: "add_person", cli: "new"},
	"POST /api/v1/people/many":              {mcp: "change_many", cli: "many"},
	"GET /api/v1/people/loose":              {mcp: "people_without_circle", cli: "people is:loose"},
	"GET /api/v1/strangers":                 {only: "whom the calendar names and People does not know is the owner's to see"},
	"POST /api/v1/strangers/pass":           {only: "it answers a question only the app asks"},
	"GET /api/v1/people/{id}":               {mcp: "get_person", cli: "person"},
	"PATCH /api/v1/people/{id}":             {mcp: "change_person", cli: "set"},
	"DELETE /api/v1/people/{id}":            {mcp: "remove_person", cli: "rm"},
	"DELETE /api/v1/people/{id}/forever":    {only: "deleting someone for good cannot be undone: a person does it in the app"},
	"PUT /api/v1/people/{id}/photo":         {only: "a picture is chosen in the app, or comes with a vCard through otpe import"},
	"DELETE /api/v1/people/{id}/photo":      {only: "a picture is chosen in the app"},
	"GET /api/v1/photos/{hash}":             {only: "the photos the app shows"},
	"POST /api/v1/people/{id}/ties":         {mcp: "add_tie", cli: "tie"},
	"GET /api/v1/ties":                      {mcp: "list_ties", cli: "ties"},
	"GET /api/v1/matters":                   {mcp: "open_matters", cli: "matters"},
	"GET /api/v1/tasks":                     {mcp: "find_tasks", cli: "tasks"},
	"POST /api/v1/tasks/{task}/done":        {mcp: "finish_task", cli: "tasks -done"},
	"POST /api/v1/people/{id}/tasks":        {mcp: "link_task", cli: "tasks -for"},
	"DELETE /api/v1/ties/{id}":              {mcp: "remove_tie", cli: "tie -rm"},
	"GET /api/v1/fields":                    {mcp: "list_fields", cli: "fields"},
	"POST /api/v1/fields":                   {mcp: "add_field", cli: "fields -add"},
	"PATCH /api/v1/fields/{id}":             {mcp: "change_field", cli: "fields -rename"},
	"DELETE /api/v1/fields/{id}":            {mcp: "remove_field", cli: "fields -rm"},
	"POST /api/v1/moments/{id}/photos":      {only: "a picture is a file: it is chosen in the app, or sent with otpe moment -photo"},
	"DELETE /api/v1/moments/photos/{id}":    {only: "a photo is taken away looking at it"},
	"GET /api/v1/memories":                  {mcp: "memories", cli: "memories"},
	"GET /api/v1/moments":                   {mcp: "list_moments", cli: "moments"},
	"POST /api/v1/moments":                  {mcp: "add_moment", cli: "moment"},
	"GET /api/v1/moments/{id}":              {mcp: "get_moment", cli: "moments"},
	"PATCH /api/v1/moments/{id}":            {mcp: "change_moment", cli: "moment -edit"},
	"DELETE /api/v1/moments/{id}":           {mcp: "remove_moment", cli: "moment -rm"},
	"GET /api/v1/notes":                     {mcp: "list_notes", cli: "notes"},
	"POST /api/v1/people/{id}/notes":        {mcp: "add_note", cli: "note"},
	"PATCH /api/v1/notes/{id}":              {mcp: "change_note", cli: "done"},
	"DELETE /api/v1/notes/{id}":             {mcp: "remove_note", cli: "note -rm"},
	"GET /api/v1/dates":                     {mcp: "upcoming_dates", cli: "dates"},
	"POST /api/v1/people/{id}/dates":        {mcp: "add_date", cli: "date"},
	"PATCH /api/v1/dates/{id}":              {mcp: "change_date", cli: "date -edit"},
	"DELETE /api/v1/dates/{id}":             {mcp: "remove_date", cli: "date -rm"},
	"GET /api/v1/circles":                   {mcp: "list_circles", cli: "circles"},
	"POST /api/v1/circles":                  {mcp: "add_circle", cli: "circles -add"},
	"PATCH /api/v1/circles/{id}":            {mcp: "change_circle", cli: "circles -edit"},
	"DELETE /api/v1/circles/{id}":           {mcp: "remove_circle", cli: "circles -rm"},
	"GET /api/v1/tidy":                      {mcp: "list_duplicates", cli: "tidy"},
	"POST /api/v1/tidy/apart":               {mcp: "keep_apart", cli: "tidy -apart"},
	"POST /api/v1/people/{id}/merge":        {mcp: "merge_people", cli: "merge"},
	"GET /api/v1/history":                   {mcp: "history", cli: "history"},
	"POST /api/v1/history/{id}/undo":        {mcp: "undo", cli: "undo"},
	"POST /api/v1/import":                   {only: "a file is chosen in the app, or given to otpe import"},
	"GET /api/v1/export":                    {mcp: "export_people", cli: "export"},
	"GET /api/v1/feed":                      {only: "the address is a secret"},
	"POST /api/v1/feed":                     {only: "the address is a secret"},
	"DELETE /api/v1/feed":                   {only: "the address is a secret"},
	"GET /api/v1/calendars":                 {mcp: "list_calendars", cli: "links"},
	"POST /api/v1/calendars":                {only: "the address of a calendar is a secret of the person's"},
	"POST /api/v1/calendars/find":           {only: "it takes the password of another service"},
	"POST /api/v1/plans":                    {mcp: "plan_meeting", cli: "plan"},
	"DELETE /api/v1/plans/{uid}":            {mcp: "cancel_meeting", cli: "plan -cancel"},
	"DELETE /api/v1/calendars/{id}":         {only: "beside adding one, in the app"},
	"GET /api/v1/books":                     {mcp: "list_address_books", cli: "links"},
	"POST /api/v1/books":                    {only: "it takes the password of another service"},
	"GET /api/v1/books/{id}/cards":          {only: "whom to let in from another address book is the person's choice, and the list shows everyone in it"},
	"PUT /api/v1/books/{id}/cards":          {only: "whom to let in from another address book is the person's choice"},
	"DELETE /api/v1/books/{id}":             {only: "beside adding one, in the app"},
	"POST /api/v1/links/read":               {mcp: "read_links_now", cli: "links -now"},
	"GET /api/v1/hooks":                     {only: "a webhook sends private data elsewhere: the person decides in the app"},
	"POST /api/v1/hooks":                    {only: "a webhook sends private data elsewhere: the person decides in the app"},
	"DELETE /api/v1/hooks/{id}":             {only: "a webhook sends private data elsewhere: the person decides in the app"},
	"POST /api/v1/hooks/{id}/test":          {only: "a webhook sends private data elsewhere: the person decides in the app"},
	"GET /api/v1/opentodo":                  {mcp: "opentodo_state", cli: "opentodo"},
	"PUT /api/v1/opentodo":                  {only: "links OpenTodo with a token of the person's"},
	"DELETE /api/v1/opentodo":               {only: "unlinks OpenTodo"},
	"POST /api/v1/opentodo/try":             {only: "tries an OpenTodo token"},
	"GET /api/v1/opentodo/projects":         {mcp: "opentodo_projects", cli: "opentodo -projects"},
	"PUT /api/v1/opentodo/choices":          {mcp: "set_opentodo_choices", cli: "opentodo -set"},
	"POST /api/v1/opentodo/sync":            {mcp: "sync_opentodo", cli: "opentodo -sync"},
	"GET /api/v1/read":                      {mcp: "read_link", cli: "links"},
	"PUT /api/v1/read":                      {only: "links OpenTodo Read with a token of the person's"},
	"DELETE /api/v1/read":                   {only: "unlinks OpenTodo Read"},
	"GET /api/v1/people/{id}/reading":       {mcp: "reading_for", cli: "reading"},
	"GET /api/v1/ai":                        {mcp: "ai_state", cli: "ai"},
	"PUT /api/v1/ai":                        {only: "sets the AI's key"},
	"DELETE /api/v1/ai":                     {only: "removes the AI's key"},
	"POST /api/v1/ai/test":                  {only: "tries the AI's key"},
	"POST /api/v1/ai/try":                   {only: "tries an AI's key before saving it"},
	"GET /api/v1/ai/wait":                   {mcp: "get_ai_wait", cli: "ai"},
	"PUT /api/v1/ai/wait":                   {mcp: "set_ai_wait", cli: "ai -wait"},
	"GET /api/v1/ai/used":                   {mcp: "ai_used", cli: "ai"},
	"POST /api/v1/ask":                      {mcp: "ask_people", cli: "ask"},
	"POST /api/v1/people/{id}/brief":        {mcp: "prepare_for", cli: "brief"},
	"POST /api/v1/people/{id}/draft":        {mcp: "draft_message", cli: "draft"},
	"GET /api/v1/choices":                   {mcp: "get_choices", cli: "choices"},
	"PATCH /api/v1/choices":                 {mcp: "set_choices", cli: "choices -set"},
	"GET /api/v1/appearance":                {mcp: "appearance", cli: "theme"},
	"PATCH /api/v1/appearance":              {mcp: "set_appearance", cli: "theme"},
	"POST /api/v1/appearance/themes":        {mcp: "add_theme", cli: "theme -file"},
	"DELETE /api/v1/appearance/themes/{id}": {mcp: "remove_theme", cli: "theme -rm"},
	"GET /api/v1/push":                      {only: "notifications belong to a browser, which allows them"},
	"PUT /api/v1/push/device":               {only: "notifications belong to a browser, which allows them"},
	"DELETE /api/v1/push/devices/{id}":      {only: "notifications belong to a browser, which allows them"},
	"POST /api/v1/push/test":                {only: "notifications belong to a browser, which allows them"},
	"GET /api/v1/health":                    {mcp: "server_health", cli: "health"},
	"GET /api/v1/backups":                   {mcp: "list_backups", cli: "backups"},
	"POST /api/v1/backups":                  {mcp: "make_backup", cli: "backup"},
	"GET /api/v1/backups/{name}":            {only: "a backup holds the whole server, the key's file and all"},
}

func TestEveryFeatureHasEveryWay(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	tools := map[string]bool{}
	for _, tool := range mcpTools {
		tools[tool.Name] = true
	}
	otpe, err := os.ReadFile("../../cmd/otpe/main.go")
	if err != nil {
		t.Fatal(err)
	}
	commands := map[string]bool{}
	_, table, _ := strings.Cut(string(otpe), "func commands()")
	for _, m := range regexp.MustCompile(`"([a-z]+)": [a-zA-Z]+,`).FindAllStringSubmatch(table, -1) {
		commands[m[1]] = true
	}
	var gaps []string
	seen := map[string]bool{}
	for _, r := range s.routes {
		if !strings.Contains(r.pattern, " /api/v1/") || r.pattern == "GET /api/v1/openapi.json" {
			continue
		}
		seen[r.pattern] = true
		w, ok := ways[r.pattern]
		switch {
		case !ok:
			t.Errorf("%s: say in ways (parity_test.go) which MCP tool and otpe command do the same, or why only the app does", r.pattern)
			continue
		case w.only == "" && w.gap == "" && (w.mcp == "" || w.cli == ""):
			t.Errorf("%s: an MCP tool and an otpe command, or a reason, or a gap", r.pattern)
		case w.only != "" && (w.mcp != "" || w.cli != ""):
			t.Errorf("%s: app only, yet a tool or a command", r.pattern)
		}
		for _, tool := range strings.Fields(w.mcp) {
			if !tools[tool] {
				t.Errorf("%s: no MCP tool %q", r.pattern, tool)
			}
		}
		if c, _, _ := strings.Cut(w.cli, " "); c != "" && !commands[c] {
			t.Errorf("%s: no otpe command %q", r.pattern, c)
		}
		if w.gap != "" && !slices.Contains(gaps, w.gap) {
			gaps = append(gaps, w.gap)
		}
	}
	for p := range ways {
		if !seen[p] {
			t.Errorf("%s is in ways but is no route", p)
		}
	}
	for tool := range tools {
		used := false
		for _, w := range ways {
			used = used || slices.Contains(strings.Fields(w.mcp), tool)
		}
		if !used && tool != "opentodopeople" {
			t.Errorf("MCP tool %s does what no route does: name it in ways", tool)
		}
	}
	slices.Sort(gaps)
	if len(gaps) > maxGaps {
		t.Errorf("%d gaps, at most %d: a new feature comes with its tool and its command", len(gaps), maxGaps)
	}
	t.Logf("%d gaps:\n- %s", len(gaps), strings.Join(gaps, "\n- "))
}
