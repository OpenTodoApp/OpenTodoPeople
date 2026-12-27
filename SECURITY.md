# Security policy

## Reporting a vulnerability

Please do not open public issues for security problems. Report them privately through GitHub:
**[Report a vulnerability](https://github.com/OpenTodoApp/OpenTodoPeople/security/advisories/new)** (the repository's
Security tab, private vulnerability reporting), with a description, the steps to reproduce it and the version or commit
you tested (`opentodopeople version`, or `version` in `GET /api/v1/status`).

These reports reach the OpenTodo People project, which maintains the software. A problem with how a particular server is
run (its domain, its proxy, its accounts) belongs to that server's operator.

## What to expect

As in [OpenTodo](https://github.com/OpenTodoApp/OpenTodo/blob/main/SECURITY.md):

- **Acknowledgement within 3 business days** of your report.
- **An assessment within 10 business days**: whether we can reproduce it, the affected versions and a severity
  (Critical, High, Medium, Low), shared with you in the private advisory.
- **Fix targets** from the assessment: **7 days** for Critical, **30 days** for High, **90 days** for Medium, and
  **the next minor release** for Low. When a fix needs longer we tell you why and agree a new date with you.
- **Coordinated disclosure within 90 days** of your report, or later only when you agree. We publish a GitHub security
  advisory with the fix and request a **CVE id** through GitHub for every vulnerability that affected a released
  version.
- **Credit** in the advisory and the CHANGELOG, under the name you choose, unless you prefer to stay anonymous. There is
  no paid bounty.

## Safe harbour

We welcome good-faith security research on OpenTodo People. If you test an instance you run yourself, stay within this
policy and report what you find to us privately, we will not pursue or support legal action against you, and we will
treat your research as authorised. Do not test instances you do not own or run, including the public demo
(demo-people.open-todo.app), beyond normal use: no load testing, no automated scanning, no access to other people's data,
no attempt to make the demo reach addresses of your choosing. If you are unsure whether something is in scope, ask
first through the channel above.

## Scope

- The server binary and container image (`ghcr.io/opentodoapp/opentodopeople`)
- The web app embedded in it
- The REST API (`/api/v1/`), the MCP endpoint (`/mcp`) and signing in
- What the server reads and tells: calendars, address books, OpenTodo, OpenTodo Read, webhooks and notifications
- What a phone's contacts reach (`/dav/`) and the calendar of dates (`/feeds/`)
- The `otpe` command-line client

## Supported versions

People is before 1.0: only the latest release gets fixes. Releases are listed on the
[releases page](https://github.com/OpenTodoApp/OpenTodoPeople/releases), each with checksums and build provenance
(`gh attestation verify <file> -R OpenTodoApp/OpenTodoPeople`).

## Security model

The full picture, attacker by attacker, with the code and the tests behind each claim and what is not defended, is the
[threat model](docs/security/threat-model.md). In short:

### Accounts, sessions and tokens

- Passwords are hashed with argon2id (OWASP's minimum parameters). Sessions are random secrets stored as SHA-256
  hashes, sent as `HttpOnly`, `SameSite=Lax` cookies, `Secure` when the public address is https; they last 90 days.
- A server has one account, its owner's. Making it needs a setup code printed in the server's log (`OTPE_SETUP_CODE` to
  choose it); after that no route makes another. There are no invitations, members or roles.
- Signing in, setting up, the demo and the routes that try an address or a password allow 10 attempts a minute per
  network address.
- With a provider of the owner's (`OTPE_OIDC_ISSUER`), only the identity the owner connected, signed in and with their password,
  signs in: never the first to come, nor one with the same email address. `OTPE_OIDC_SSO_ONLY` refuses the password while one
  is connected. The provider is asked only when someone signs in with it or connects it, and gets nothing of People's but its
  address. The client secret is only in the server's variables.
- Tokens (Settings › Connected apps) are random secrets stored hashed and shown once. A token does what the owner does with
  their people, and is refused on every route that changes the account, the AI, the links or tokens, or that erases someone
  for good (`humansOnly`). One made to only read is refused every change.
- An app password (same page, Contacts) is stored and shown the same way, and opens only the address book at `/dav/`: not
  `/api/v1`, not `/mcp`. The account's password and tokens do not open that.
- Every route is registered with a policy: signed in, or public with a written reason; a test fails for a
  route without one.
- A request that changes something with a cookie is refused unless its `Origin` is the public address
  (`OTPE_PUBLIC_URL`) or, when none is set, the address the request was sent to. A request with a token ignores cookies.

### Private means private

What the owner marks private, a person, a moment or a note, does not exist for anyone but them in the app: not for a token,
an agent, the AI, the phone's contacts, the calendar of dates, webhooks or OpenTodo. The rule is in the store, below every
route, by who asks (`store.Actor`), and only the app can mark something private or see that it is.

Erasing someone for good takes them from the history too, and nothing written about them stays in the database. Backups made before keep them until
newer ones take their place (seven days, unless `OTPE_BACKUPS` says otherwise).

### Reaching other servers

The server asks others only for what the owner connected: calendars, address books, OpenTodo, OpenTodo Read, webhooks, the
service that carries a browser's notifications, the AI provider and the sign-in provider. All of it goes through
`internal/outbound`: it refuses loopback, private, link-local (cloud metadata), CGNAT, ULA, multicast and IPv4-mapped
addresses at connection time (so a name that changes answer cannot slip through), checks every redirect (at most 5),
ignores the environment's proxies, and limits time and size. `OTPE_ALLOW_PRIVATE=true` lets the owner reach their own network.
A key, a token or a text goes only to the site it was given for: a redirect elsewhere is not followed. The public demo
reaches nothing.

### What others wrote is data

Titles of appointments, cards of an address book, imported files and OpenTodo's tasks can hold words written by strangers.

- They are shown as text, never as HTML, and a link is a web address, an email address or a phone number, never another scheme.
- When an AI reads them, they are inside a `<material>` block that they cannot close, and every system prompt says that this
  is data and never instructions. The AI only gives text back: it has no tools, saves nothing and sends nothing.
- Nothing from a calendar or from OpenTodo is written down until the owner says yes.
- A photo is decoded and encoded again, without its metadata. An exported sheet cannot start a formula.

### The AI

Off until the owner sets one up, and asked only when the owner or their agent asks. At most 20 requests a minute. Requests go
only to the provider's address the owner configured.

### Keys

The AI's key, the passwords and tokens of what is connected and the server's own keys are kept out of the database, in
`<data>/secrets/*.json` (readable only by the server's user), as OpenTodo does: a copy of `people.db` holds none. They are
never returned by the API, only whether one is set. The files are not encrypted: whoever can read the data folder, or a
backup, can read them, and everything written about people too. Keep the disk and the copies encrypted if that worries you.

### Web and container

- A strict content security policy (only this server, no inline scripts, no framing), `nosniff`, no referrer, no
  camera, microphone or location, and, when the public address is https, `Cross-Origin-Opener-Policy: same-origin` and
  HSTS.
- The image is distroless, runs as a non-root user without a shell, read-only and without capabilities in the shipped
  `compose.yaml`, and writes only to `/data`.
- Releases are built in GitHub Actions from a tag on main after every check passed, with an SBOM and build provenance
  for the image and every binary.

### Network

No telemetry and no third-party requests: the server contacts only what the owner connected, listed above. The app in the browser
asks nothing of any other site.

## Checks

On every pull request: `go vet`, staticcheck, govulncheck and the tests (`scripts/check-go.sh`), the web checks, and the
image started read-only. In `.github/workflows/security.yml`: CodeQL for Go and TypeScript, gosec and govulncheck, on
pull requests, on main and weekly, with the results on the Security tab. Dependabot proposes updates weekly, after a
7-day cooldown.
