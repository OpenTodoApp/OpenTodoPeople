# Packages and conventions

The long form of `AGENTS.md`: where things live and how they are written. When a rule is missing here, do what
OpenTodo does (`docs/contributing/packages.md` in its repository).

## Server (Go)

| Package | What it does |
| --- | --- |
| `cmd/opentodopeople` | The server: one binary, one SQLite file, the web app embedded. Variables start with `OTPE_`; none is required. |
| `skills` | The agent skills (`opentodo-people-cli`, `opentodo-people-mcp`), embedded for `otpe skill`, zipped in each release and copied into the Claude Code plugin in `deploy/claude-plugin/opentodo-people`; tests check they name every MCP tool and `otpe` command and nothing else. |
| `cmd/otpe` | The command line, with a personal token: every feature of the app but those only a person may do. |
| `internal/server` | Every route, with its policy (`signedIn`, `public("reason")`, `contactsApp`, `.demoDenied()`, `.humansOnly()`), one file per subject; the MCP server at `/mcp`, whose tools call the same routes; the address book for phones (`dav.go`); the background jobs; the demo, a `Server` on made-up people for each visitor (`demo.go`). |
| `internal/store` | Everything People knows, in SQLite with FTS5. One database, one person: no function takes a user. Every write goes through the journal (`journal.go`), which gives its Undo; `Actor` says who asks, and what is private is left out here. Migrations are added after main's last one, never changed once on main (`scripts/check-migrations.sh`). |
| `internal/capture` | A sentence into moments, promises, things to remember, gifts and dates, by rules, in English and Italian. A new way of saying something starts as a line in its test. |
| `internal/names` | Which of the people someone knows a text names. |
| `internal/day` | Days as text, also half known ones: `2019-06`, `--04-12`. |
| `internal/contacts` | vCard, the CSV of Google, Outlook, LinkedIn and others, Monica's JSON. What a card has that we do not know is kept and given back. |
| `internal/ical` | Reads calendars, repeating events too; writes the calendar of dates. |
| `internal/photo` | A small square JPEG out of any picture, or a photo in two sizes, without its metadata. |
| `internal/opentodo` | A person's own OpenTodo, through its API. |
| `internal/push` | Web Push messages, as OpenTodo writes them. |
| `internal/outbound` | The only way out to another server: refuses private and local addresses unless `OTPE_ALLOW_PRIVATE`; a secret stays on its site. |
| `internal/oidc` | Signing in with the owner's OpenID Connect provider, with the standard library alone. Ported from OpenTodo's package of the same name; a fix there belongs here too. `oidctest` is a provider for tests. |
| `internal/secrets` | Keys and tokens in files beside the database. |
| `internal/backup` | A copy a day, and restoring it. |
| `internal/themes` | Checks a theme document as OpenTodo does; its code and examples are copied by `scripts/sync-themes.mjs`. |
| `internal/observe` | How the server is doing: metrics in Prometheus's format, what each background job did last, spans over OTLP. Written by hand, no dependency. A new background job runs through `Server.every`. |
| `internal/ai` | The model the owner configured; the pretend model of the demo. What it reads is always data. |

## Web app (React, TypeScript)

| Path | What it holds |
| --- | --- |
| `web/src/ui/` | Tokens and primitives, ported from OpenTodo's code (`Button`, `Field`, `Select`, `Switch`, `SettingsSection`, `SidebarItem`…), exported by `index.ts`. A screen never hand-makes one. |
| `web/src/app/` | The frame: the shell and its menu, the address (`route.ts`), the state and calls every page shares (`useApp.ts`), days in words (`day.ts`), and the fixture server of the tests (`testServer.ts`). |
| `web/src/today/` | Today. |
| `web/src/people/` | People, someone's page, the one field (`Capture.tsx`), circles, orbit, places, promises, search, tidy, and their dialogs. `kinds.ts` and `orbit.ts` hold the arithmetic, without React. |
| `web/src/settings/` | The settings page, one file per section, at `/settings/<section>`. |
| `web/src/theme/` | Themes: OpenTodo's documents, catalogue and kit (copied by `scripts/sync-themes.mjs`), the choice, and reading a theme from a file, a paste or a link. |
| `web/src/offline/`, `web/src/notify/`, `web/src/update/`, `web/public/sw.js` | The copy on the device, notifications, a new version, and the worker they need. |
| `web/src/help/` | The guide beside a title; its pages are `docs/guide/`. |
| `web/src/keys/` | Shortcuts and the command bar. |
| `web/src/i18n/` | Every word a person reads, in English and Italian. |
| `web/src/api.ts` | The HTTP API's types and calls. |

## Conventions

- **Go:** errors returned, not logged and returned; context first; time from `Server.Now`; table tests next to the code.
- **TypeScript:** no `any`; a component's props are typed where it is declared; state in the screen, drawing in the
  pieces; tests with Testing Library in what a person sees (roles and names).
- **Design:** tokens only (the token test fails on a raw colour); icons from `web/src/ui/icons.ts` (copied from
  OpenTodo's set), never emoji; every new piece has its story, every story passes axe and has visual baselines.
- **Words:** plain and short, the person's language, no taglines or helper text a layout could make unneeded.
- **Data:** dates are stored in UTC and shown in the person's language and zone.
