<h1 align="center">
  <img src="web/public/icon.svg" width="96" alt="">
  <br>OpenTodo People
</h1>

<p align="center"><strong>The people who matter, remembered.</strong></p>

<p align="center">A personal CRM: what you last spoke of, what you promised, their birthdays, and who to write to today.<br>
Free, open source, on your own server. Part of the <a href="https://github.com/OpenTodoApp/OpenTodo">OpenTodo</a> family.</p>

<p align="center">
  <a href="https://demo-people.open-todo.app"><strong>Demo</strong></a> ·
  <a href="docs/install.md"><strong>Install</strong></a> ·
  <a href="https://people.open-todo.app"><strong>Website</strong></a> ·
  <a href="https://github.com/OpenTodoApp/OpenTodoPeople/releases"><strong>Releases</strong></a> ·
  <a href="SECURITY.md"><strong>Security</strong></a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: AGPL-3.0" src="https://img.shields.io/badge/license-AGPL--3.0-blue.svg"></a>
  <a href="https://github.com/OpenTodoApp/OpenTodoPeople/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/OpenTodoApp/OpenTodoPeople/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="https://github.com/OpenTodoApp/OpenTodoPeople/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/OpenTodoApp/OpenTodoPeople"></a>
  <a href="https://discord.gg/mmSsuCRduD"><img alt="Discord" src="https://img.shields.io/badge/Discord-join-5865F2?logo=discord&logoColor=white"></a>
</p>

<p align="center">
  <a href="https://github.com/sponsors/pixari"><img alt="Sponsor on GitHub" src="https://img.shields.io/badge/GitHub%20Sponsors-EA4AAA?style=for-the-badge&logo=githubsponsors&logoColor=white"></a>
  <a href="https://buymeacoffee.com/pixari"><img alt="Buy me a coffee" src="https://img.shields.io/badge/Buy%20me%20a%20coffee-FFDD00?style=for-the-badge&logo=buymeacoffee&logoColor=black"></a>
</p>

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/today-1280-dark.png"><img src="docs/images/today-1280-light.png" alt="Today: a field to write what happened, two people to say hello to with the reason beside each, a promise due and a birthday coming up."></picture>

## What it does

- **Today:** a few people to say hello to, each with the reason, the dates coming up and the promises due. It has an end,
  and no streaks or scores.
- **Write a sentence:** "Coffee with Marta yesterday, she is moving to Lisbon; send her the book on Friday" becomes a
  moment, something to remember and a promise. Read on your server, in English and Italian, without an AI.
- **Someone's page:** what happened, what to ask about, gifts, dates, who they are tied to, what they love, and fields of
  your own.
- **Orbit:** everyone at a glance, near or far by when you last spoke, around the rhythm you chose for each circle.
- **Your contacts and calendars:** it can be the address book of your phone (CardDAV), reads the ones you have at iCloud,
  Fastmail or Nextcloud, turns appointments with people you know into moments, and imports vCard, CSV and Monica's JSON.
- **Private means private:** what you mark private stays in the app, out of the AI's, the agents' and the phone's sight.
- **AI, bring your own:** Anthropic, OpenAI, Gemini or a model on your network (Ollama), to answer from your notes, prepare
  you before you meet someone or draft a message you send yourself. Everything else works without one.
- **For agents too:** an MCP server, a command line, a REST API and webhooks.
- **On the phone:** an app you install from the browser, which opens without a connection and sends one notification a day
  at most.

<table>
<tr>
<td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/person-1280-dark.png"><img src="docs/images/person-1280-light.png" alt="Someone's page: who they are, what to remember, and what happened."></picture></td>
<td width="50%"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/orbit-1280-dark.png"><img src="docs/images/orbit-1280-light.png" alt="Orbit: faces around you, nearer the more recently you spoke."></picture></td>
</tr>
</table>

## Run it

```sh
docker run -d -p 8082:8080 -v people:/data ghcr.io/opentodoapp/opentodopeople
```

Then open http://localhost:8082. With Docker Compose: [`compose.yaml`](compose.yaml) and `docker compose up -d`. Each [release](https://github.com/OpenTodoApp/OpenTodoPeople/releases) is also a single binary for
Linux, macOS, Windows and FreeBSD (`opentodopeople-<os>-<arch>`, data in `OTPE_DATA_DIR`). Images are tagged with the
version (`0.1.0`), the minor line (`0.1`) and `latest`, the newest release. From the source: `docker build -t opentodopeople .`.

Umbrel, CasaOS, Unraid, TrueNAS, Synology, Home Assistant, Coolify, Kubernetes, Render, Fly.io, Debian and Fedora packages,
Homebrew, Uberspace and more: **[the install guide](docs/install.md)** has a section for each.

| Variable | Default | |
| --- | --- | --- |
| `OTPE_PUBLIC_URL` | the one in use | The address people open, such as `https://people.example.com`. Set it on a server the internet reaches: changes from any other address are then refused. |
| `OTPE_DATA_DIR` | `/data` | Where the database is, and in `secrets/` the AI's keys and the passwords and tokens of what you connect. |
| `OTPE_ADDR` | `:8080` | Where the server listens. |
| `OTPE_DEMO` | `false` | `true` on the public demo: a temporary server for each visitor, with made-up people and a pretend AI. |
| `OTPE_SETUP_CODE` | in the log | The code that makes your account. Without it, a new one is in the log at each start. |
| `OTPE_NEW_PASSWORD` | none | The password `reset-password` sets, instead of making one ([how](docs/install.md#if-you-forgot-the-password)). Remove it once used. |
| `OTPE_OIDC_ISSUER`, `OTPE_OIDC_CLIENT_ID`, `OTPE_OIDC_CLIENT_SECRET` | none | Your OpenID Connect provider, to sign in with it ([how](docs/install.md#sign-in-with-your-own-provider)). Needs `OTPE_PUBLIC_URL`. |
| `OTPE_OIDC_DISPLAY_NAME` | `SSO` | What the button calls it: **Sign in with …** |
| `OTPE_OIDC_SSO_ONLY` | `false` | `true` refuses the password once you connected the provider. |
| `OTPE_ALLOW_PRIVATE` | `false` | `true` lets the server reach calendars, address books, webhooks and an OpenTodo on its own network, such as a home server's. |
| `OTPE_BACKUPS` | `7` | How many daily backups to keep in `/data/backups`; `0` turns them off ([backups](docs/backups.md)). |
| `OTPE_LOG_LEVEL`, `OTPE_LOG_FORMAT` | `info`, `text` | `debug` adds a line per request; `json` for log collectors. |
| `OTPE_METRICS_TOKEN` | none | A token that reads `/metrics`, for Prometheus, and nothing else ([watching the server](docs/observability.md)). |
| `OTPE_OTLP_URL`, `OTPE_OTLP_HEADERS` | none | An OpenTelemetry collector to send traces to. |

The first time, open the address and make your account with the code from the log (`code=`). A server is for one person:
somebody else runs their own.

**[The guide](docs/guide/README.md)** says how to use it, in English and Italian; the question marks in the app open the same
pages.

### The AI

Optional, and set up in Settings › AI: Anthropic, OpenAI, Google Gemini, Ollama, or any server that speaks the OpenAI chat
completions protocol. It answers when you ask and does nothing on its own. The names, moments and notes a question needs go to
the provider you chose, never what is private. The key stays on your server and is never shown again. At most 20 requests a
minute.

For Ollama in Docker, the address is usually `http://host.docker.internal:11434/v1` (or the machine's address on your network),
not `localhost`.

### For agents and scripts

Make a token in Settings › Connected apps. It does what the app does with your people, and cannot see what is private, erase
someone for good, or change your account, the AI, the links or other tokens. It can be made to only read.

- **MCP:** `https://your-server/mcp` (Streamable HTTP), with `Authorization: Bearer otpe_…`. With Claude Code:
  `claude mcp add --transport http --scope user opentodopeople https://your-server/mcp --header "Authorization: Bearer otpe_…"`,
  or the plugin, which adds two skills and `/opentodo-people:today`, `/opentodo-people:before` and `/opentodo-people:after`:
  [docs/claude.md](docs/claude.md), which also has the steps for Claude on the web, computer and phone.
- **CLI:** `otpe-<os>-<arch>` from the [releases](https://github.com/OpenTodoApp/OpenTodoPeople/releases), or
  `go install github.com/OpenTodoApp/OpenTodoPeople/cmd/otpe@latest`. Then `otpe login https://your-server otpe_…`,
  `otpe today`, `otpe add "Coffee with Marta yesterday"`, `otpe people quiet:3m circle:friends`, `otpe undo`. `otpe help` lists
  the rest.
- **REST:** the app's own API, described as OpenAPI 3.1 at `https://your-server/api/v1/openapi.json`, in
  [`docs/openapi.json`](docs/openapi.json) and in each release: [docs/api.md](docs/api.md).
- **Webhooks:** a signed message to an address of yours when something changes: what and whose, never the words.
- **Skills:** two guides that teach an agent to use People well and safely, in [`skills/`](skills/) and in each release.

## The OpenTodo ecosystem

Four apps you host yourself. Family needs an OpenTodo server; Read and People run on their own, and do more beside it.

- **[OpenTodo](https://github.com/OpenTodoApp/OpenTodo)**: tasks, notes and a calendar for your day, your home and your team.
- **[OpenTodo Read](https://github.com/OpenTodoApp/OpenTodoRead)**: what you follow, and what you keep of it.
- **[OpenTodo Family](https://github.com/OpenTodoApp/OpenTodoFamily)**: chores, shopping and meals for the people you live with.
- **OpenTodo People**: the people you care about, and what you want to remember of them.

Connected to OpenTodo, what you promise someone is a task there, ticked in either app; today's hellos and birthdays can be tasks
too; and appointments and completed tasks with people you know are proposed as moments. Connected to Read, someone's page shows
what you kept about the things they love, to send them.

Talk to us on [Discord](https://discord.gg/mmSsuCRduD).

## Work on it

`make check` runs what CI runs. `make run` builds the app and serves it on http://localhost:8080. Changes start as an
OpenSpec change. The rules: [CONTRIBUTING.md](CONTRIBUTING.md); for AI agents, [AGENTS.md](AGENTS.md), with the `ui`
skill and the `ui-reviewer` agent in `.claude/`.

## Support OpenTodo People

People is free and always will be, with no paid tier to fund it. If it helps you, you can help keep it and the rest of
the OpenTodo family going: **[GitHub Sponsors](https://github.com/sponsors/pixari)** or
**[Buy Me a Coffee](https://buymeacoffee.com/pixari)**, whichever you prefer (Buy Me a Coffee needs no GitHub account).
The [support page](https://open-todo.app/support/) says what it costs to run and where the money goes.

## License

[AGPL-3.0](LICENSE). The Inter font is under the [OFL](web/src/assets/fonts/OFL.txt).
