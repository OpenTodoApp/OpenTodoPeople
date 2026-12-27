// Command otpe keeps in touch from a terminal: the people someone knows in OpenTodo People, what happened with them, what to
// remember and whom to say hello to. It signs in with a token made in Settings › Connected apps.
//
//	otpe login https://people.example.com otpe_…
//	otpe today
//	otpe add "Coffee with Marta yesterday, she is moving to Lisbon"
//	otpe person marta
//	otpe skill                the guide for an AI agent
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/skills"
)

const usage = `otpe is OpenTodo People from a terminal. WHO is a name or an id.

Every day
  otpe today [-more]        whom to say hello to, dates coming up, promises due; -more proposes a few more people
  otpe add SENTENCE         write down a sentence: "Coffee with Marta yesterday, she is moving to Lisbon; send her the
                            book on Friday". -with WHO when it names nobody, or its name is of several; -look only
                            shows how it is read; -ai has your AI read it
  otpe rest WHO -days N | -until DAY | -never   do not propose someone for a while, or ever

People
  otpe people [WORDS]       everyone, or those with the words and filters: circle:friends place:lisbon quiet:3m
                            interest:jazz met:2024 born:april is:starred is:loose is:archived, a dash before to turn one around
  otpe person WHO           everything about someone
  otpe new NAME [FLAGS]     add someone
  otpe set WHO FLAGS        change someone. FLAGS, here and for new:
      -name -given -family -nickname -pronouns -work -role -place -timezone -about -met HOW -since WHEN
      -birthday 1986-04-12|--04-12 -interests a,b -circles a,b -rhythm DAYS -email -phone -address -link
      -field NAME=VALUE -starred=true|false -archived=true|false
      (-email and the others like it add one, and leave those there)
  otpe rm WHO               remove someone; undo brings them back
  otpe many WHO WHO… -into CIRCLE | -out CIRCLE | -star | -archive | -rm   the same for several people
  otpe tie WHO KIND WHO     say that the second is KIND (sibling, partner, colleague…) of the first; -rm ID removes one
  otpe ties                 who is something to whom
  otpe search WORDS         people, moments and notes

What happened, what to remember
  otpe moments [WHO] [-from DAY] [-to DAY] [-n 20]   what happened, the last first; -life only what changed in their
                            lives, -photos only those with photos
  otpe memories [-day DAY]  what happened around this day in other years
  otpe moment WHO… [-kind met|call|video|message|email|letter|gift|other] [-day DAY] [-text TEXT] [-place PLACE] [-photo FILE]
      (-kind home|job|study|love|child|loss|milestone is something that changed in their life: -day 2019 will do)
  otpe moment -edit ID [FLAGS] | -rm ID
  otpe notes [WHO] [-kind promise|remember|next|gift] [-of me|them] [-done]
  otpe note WHO TEXT [-kind remember] [-day DAY] [-topic WORD] [-of them]   something to remember, talk about, do or give
  otpe note -rm ID
  otpe done ID… [-undo]     a promise kept, something said, a gift given
  otpe matters [WHO]        what is open with someone, or with everyone: what you wait for, what to talk about, what is on you
  otpe tasks [WORDS]        the open tasks of your OpenTodo, with whom each is about; -about only those about someone,
                            -done ID ticks one (-undo opens it again), -for WHO ID says whom one is about, -not WHO ID not
  otpe dates [-within 60]   birthdays and other dates coming up
  otpe date WHO ON [-label TEXT] [-kind birthday|anniversary|other] [-before DAYS]; -edit ID, -rm ID
  otpe appointments [-from DAY] [-to DAY]   those with people you know; -keep ID writes one down, -drop ID does not
  otpe plan WHO… -day DAY [-time 18:30] [-minutes 60] [-title TEXT] [-place PLACE] [-calendar NAME | -o FILE]
                            an appointment with them, in a calendar of an account or as a file; it invites nobody
  otpe plan -cancel UID -calendar NAME   takes one back

In order
  otpe circles [-add NAME | -edit ID | -rm ID] [-name NAME] [-every DAYS] [-colour HUE]
  otpe fields [-add NAME -kind text|number|date|yesno|link|choice [-options a,b] | -rename ID -name NAME | -rm ID]
  otpe tidy                 who may be there twice; -apart ID ID says that they are two
  otpe merge WHO WHO        make one person of two: the second goes into the first
  otpe history [-n 20]      every change of the last 30 days, and by whom
  otpe undo [ID]            take back the last change, or that one

With your AI (when you set one up)
  otpe ask QUESTION         an answer from what you wrote, with whom it comes from
  otpe brief WHO            what to remember before you see someone
  otpe draft WHO [ABOUT]    a short message to change and send yourself
  otpe reading WHO          what you kept in OpenTodo Read about what they care about
  otpe ai [-wait MINUTES]   which AI is set up, what it was asked, and how long to wait for it

In and out
  otpe import FILE [-preview] [-columns a,b,…]   a vCard, a CSV or Monica's JSON; it only adds, and undo takes it back
  otpe export [-format vcf|csv|json|zip] [-o FILE]
  otpe links [-now]         calendars, address books and OpenTodo Read, and how reading them went; -now reads them now
  otpe opentodo [-sync] [-projects] [-set NAME=on|off,…]   the link with OpenTodo

The server and otpe
  otpe choices [-set NAME=VALUE,…]   how the app works for you: hellos=3 before=7 digest=08:30 timezone=Europe/Rome
  otpe theme [ID | light | dark | system | #rrggbb]   how the app looks; -file FILE adds a theme, -rm ID removes one
  otpe health, otpe backups, otpe backup
  otpe login URL TOKEN      remember the server and a token from Settings › Connected apps
  otpe whoami, otpe logout
  otpe mcp                  the settings for an MCP client, such as Claude
  otpe skill [-mcp]         the guide for an AI agent that uses otpe (or, with -mcp, the MCP server); no sign-in needed
  otpe version

Every command takes -json for the server's answer as it is. OTPE_URL and OTPE_TOKEN override what login saved.
`

// version is set by the release build with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "otpe:", err)
		os.Exit(1)
	}
}

// command is one run of otpe: what was asked, and where the answer goes.
type command struct {
	*client
	ctx  context.Context
	out  io.Writer
	name string
	args []string
	// json has the server's answer printed as it is.
	json bool
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, err := fmt.Fprint(out, usage)
		return err
	}
	name, args := args[0], args[1:]
	switch name {
	case "version", "-version", "--version":
		_, err := fmt.Fprintln(out, version)
		return err
	case "skill":
		text := skills.CLI
		if len(args) > 0 && strings.TrimLeft(args[0], "-") == "mcp" {
			text = skills.MCP
		}
		_, err := fmt.Fprint(out, text)
		return err
	case "login":
		return login(ctx, args, out)
	case "logout":
		return logout(out)
	}
	do, ok := commands()[name]
	if !ok {
		return fmt.Errorf("no command %q: otpe help lists them", name)
	}
	c, err := loadConfig()
	if err != nil {
		return err
	}
	return do(&command{client: &client{config: c, http: &http.Client{Timeout: time.Minute}}, ctx: ctx, out: out, name: name, args: args})
}

// commands is every command that talks to the server.
func commands() map[string]func(*command) error {
	return map[string]func(*command) error{
		"today": today, "add": add, "rest": rest,
		"people": people, "person": person, "new": newPerson, "set": setPerson, "rm": removePerson, "many": many, "tie": tie, "search": search,
		"moments": moments, "moment": moment, "memories": memories, "notes": notes, "matters": matters, "tasks": tasks, "ties": ties, "note": note, "done": done, "dates": dates, "date": date, "appointments": appointments, "plan": plan,
		"circles": circles, "fields": fields, "tidy": tidy, "merge": merge, "history": history, "undo": undo,
		"ask": ask, "brief": brief, "draft": draft, "reading": reading, "ai": showAI,
		"import": importFile, "export": export, "links": links, "opentodo": openTodo,
		"choices": choices, "theme": theme, "health": health, "backups": backups, "backup": backup, "whoami": whoami, "mcp": mcp,
	}
}

var yearless = regexp.MustCompile(`^--\d\d-\d\d$`)

// flags reads the flags of a command, which can come before or after its words, and gives the words.
func (c *command) flags(set func(*flag.FlagSet)) ([]string, error) {
	fs := flag.NewFlagSet(c.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&c.json, "json", false, "")
	if set != nil {
		set(fs)
	}
	var words []string
	args := slices.Clone(c.args)
	for i, a := range args { // --04-12 is a day without its year, not a flag
		if yearless.MatchString(a) && (i == 0 || !strings.HasPrefix(args[i-1], "-")) {
			args[i] = "=" + a
		}
	}
	for {
		if err := fs.Parse(args); err != nil {
			return nil, fmt.Errorf("%w: otpe help says how %s is used", err, c.name)
		}
		if fs.NArg() == 0 {
			return words, nil
		}
		words = append(words, strings.TrimPrefix(fs.Arg(0), "="))
		args = fs.Args()[1:]
	}
}

// ask asks the server, and prints its answer as it is when that is what was wanted: then it says true.
func (c *command) ask(method, path string, body, out any) (printed bool, err error) {
	var raw json.RawMessage
	if err := c.call(c.ctx, method, "/api/v1"+path, body, &raw); err != nil {
		return false, err
	}
	if c.json {
		if len(raw) == 0 {
			raw = []byte("{}")
		}
		_, err := fmt.Fprintf(c.out, "%s\n", strings.TrimSpace(string(raw)))
		return true, err
	}
	if out == nil || len(raw) == 0 {
		return false, nil
	}
	return false, json.Unmarshal(raw, out)
}

// change makes a change and says how to take it back.
func (c *command) change(method, path string, body any, said string) error {
	var a struct{ Change, ID int64 }
	if printed, err := c.ask(method, path, body, &a); err != nil || printed {
		return err
	}
	id := ""
	if a.ID != 0 {
		id = fmt.Sprintf(" (id %d)", a.ID)
	}
	if a.Change == 0 {
		return c.say("%s%s", said, id)
	}
	return c.say("%s%s. To take it back: otpe undo %d", said, id, a.Change)
}

func (c *command) say(format string, args ...any) error {
	_, err := fmt.Fprintf(c.out, format+"\n", args...)
	return err
}

func (c *command) usage(how string) error { return errors.New("write it as: otpe " + how) }

func login(ctx context.Context, args []string, out io.Writer) error {
	if len(args) != 2 {
		return errors.New("write it as: otpe login https://people.example.com TOKEN")
	}
	conf := config{URL: strings.TrimRight(args[0], "/"), Token: args[1]}
	c := &command{client: &client{config: conf, http: &http.Client{Timeout: time.Minute}}, ctx: ctx, out: out, name: "login"}
	if err := whoami(c); err != nil {
		return err
	}
	p, err := configPath()
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(conf)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return os.WriteFile(p, raw, 0o600)
}

func logout(out io.Writer) error {
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_, err = fmt.Fprintln(out, "Signed out here. Revoke the token in Settings › Connected apps.")
	return err
}

func whoami(c *command) error {
	if _, err := c.flags(nil); err != nil {
		return err
	}
	var s struct {
		Me *struct{ Name, Email string }
	}
	if printed, err := c.ask("GET", "/status", nil, &s); err != nil || printed {
		return err
	}
	if s.Me == nil {
		return errors.New("this token does not sign in here")
	}
	return c.say("%s (%s) at %s", s.Me.Name, s.Me.Email, c.URL)
}

func mcp(c *command) error {
	at := strings.TrimRight(c.URL, "/") + "/mcp"
	raw, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"opentodopeople": map[string]any{
		"type": "http", "url": at, "headers": map[string]string{"Authorization": "Bearer " + c.Token}}}}, "", "  ")
	return c.say("%s\n\nWith Claude Code: claude mcp add --transport http --scope user opentodopeople %s --header \"Authorization: Bearer %s\"", raw, at, c.Token)
}
