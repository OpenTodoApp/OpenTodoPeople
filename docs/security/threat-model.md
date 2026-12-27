# Threat model

This page says what an OpenTodo People server protects, from whom, and how we know. It follows
[OpenTodo's threat model](https://github.com/OpenTodoApp/OpenTodo/blob/main/docs/security/threat-model.md) in shape.
Each attacker profile lists:

- **Defended:** what the attacker cannot do.
- **Mechanism:** the code that stops them.
- **Verified by:** the tests that fail if the mechanism breaks.
- **Not defended:** what remains possible, said plainly.

Where a control has no automated test, the page says so. It describes the code on `main` at the time of writing and is
reviewed by the project's maintainer; an independent review is welcome. [SECURITY.md](../../SECURITY.md) is the summary
for people who run People and the disclosure policy.

## Assets

| Asset | Where it lives | Why it matters |
| --- | --- | --- |
| What someone wrote about others: who they are, how to reach them, what happened, promises, dates, ties, health, family, photos | `<data>/people.db` | The most private thing here, about people who did not choose it. Its leak harms them, not only the owner |
| What is marked private | The same, with a mark | What the owner keeps even from their own assistant |
| The history of the last 30 days | `changes` in `<data>/people.db` | Holds what was changed and removed, so that it can come back |
| Account credentials | `owner` (argon2id), `sessions`, `tokens` (SHA-256 of random secrets, app passwords too) | Account takeover |
| Who the owner is to their sign-in provider | The `identity` setting; the client secret only in the server's variables | Whoever changes it signs in as the owner |
| The AI provider's key | `<data>/secrets/ai.json` (0600) | Spending the owner's AI account |
| Passwords and tokens of what is connected: OpenTodo, Read, address books, calendar accounts; the secret addresses of calendars, also that of the calendar of dates; the keys of webhooks | `<data>/secrets/links.json` (0600) | Reads and writes the owner's tasks, contacts and calendars elsewhere |
| The server's own key for notifications | `<data>/secrets/server.json` (0600) | Passing for this server to a browser |
| Backups | `<data>/backups/people-*.tar.gz` (0600, folder 0700): the database and every secrets file | Everything above at once |
| The copy on a device, to read without a network | The browser's storage (`web/src/offline/`) | People's names and notes on a phone |
| The server's network position | The machine People runs on | It reads addresses the owner types: a way in for SSRF |

## Trust boundaries and entry points

| Boundary | Entry point | Who is on the other side |
| --- | --- | --- |
| Internet → server | The app's files, `/api/v1/*`, `/mcp`, `/healthz`, `/readyz`, `/metrics` | Anyone; the owner signed in; tokens of scripts, the CLI and agents |
| Contacts app → server | `/dav/*`, `/.well-known/carddav` | A phone or computer with an app password |
| Calendar app → server | `/feeds/{secret}/dates.ics` | Whoever has the address |
| Server → calendars and address books | `internal/server/links.go`, `calendars.go`, `elsewhere.go` through `outbound` | The servers the owner named, with their password for an address book or a calendar account |
| Server → OpenTodo and OpenTodo Read | `internal/opentodo`, `internal/server/reading.go` through `outbound` | The owner's other servers, with a token made there |
| Server → webhooks | `tellHook` through `outbound` | The https addresses the owner added |
| Server → push services | `internal/push` through `outbound` | Google's, Apple's, Mozilla's, for a browser the owner allowed |
| Server → AI provider | `internal/ai` through `outbound.ForModel` | The provider the owner configured |
| Server → sign-in provider and back | `internal/oidc` through `outbound.ForSignIn`; `/api/v1/oidc/*` | The provider in `OTPE_OIDC_ISSUER`; anyone with an account there |
| Server → trace collector | `internal/observe` through `outbound.ForCollector` | The collector in `OTPE_OTLP_URL`, only when set |
| What others wrote → browser and AI | Titles of appointments, cards, imported files, tasks | Whoever sent the invitation or wrote the card, trying to steer the model or the page |
| Host → data | `/data` | The operator, a backup, a stolen disk |

## Attacker profiles

### Anonymous internet user

- **Defended:** reading or changing anything without signing in; making the account without the setup code, or a
  second one with it; guessing passwords quickly; making a signed-in browser change something from another
  site (CSRF); framing the app (clickjacking).
- **Mechanism:** every route registered with `s.handle(pattern, policy, handler)` (`internal/server/server.go`), public
  only with a written reason; argon2id passwords and hashed session and token secrets
  (`internal/store/owner.go`, `tokens.go`); an `owner` table of at most one row; 10 attempts a minute per address on setup, sign-in, the demo and routes that
  try an address or a password (`internal/server/limit.go`); the `Origin` check for every non-GET request without a token; `/mcp` refuses
  those with 401 whatever their `Origin`, before the cookie is looked at (`TestMCPNeedsAToken`); `SameSite=Lax`
  cookies; `frame-ancestors 'none'`.
- **Public by design:** `GET /api/v1/openapi.json`, the API's description: routes and shapes, no one's data; without a
  session or token it says the API's version (1), not the server's (`TestOpenAPIServed`).
- **Verified by:** `TestEveryRouteHasAPolicy`, `TestSignedOutAndUnknownRoutes`, `TestChangesFromAnotherSiteAreRefused`,
  `TestHealthAndStatus` (`internal/server/server_test.go`), `TestSetupCode` (`cmd/opentodopeople/main_test.go`).
- **Rate limit:** 10 attempts a minute per IPv4 address or IPv6 `/64` on signing in, setup and the demo;
  spraying addresses cannot reset it, because a full table refuses new addresses instead of forgetting the old ones
  (`TestLimiterIsNotResetBySprayingAddresses`, `TestLimitsCountAnIPv6NetworkAsOne`).
- **Without `OTPE_PUBLIC_URL`** the `Origin` must be the request's own `Host` (`ownOrigin`,
  `TestWithoutAPublicAddressTheOneInUseCounts`). A page whose name is made to resolve to the server (DNS rebinding) passes
  that check, but holds no cookie, so it can only try the setup code or a password, 10 times a minute. A server the
  internet reaches should set it. `X-Forwarded-Proto` is believed only from a private network, and decides only whether
  the visitor's own cookie is `Secure`.
- **A forgotten password** is replaced only by `opentodopeople reset-password`, run where the data folder is
  (`cmd/opentodopeople/main.go`): no route, no link and no mail does it. It makes a password of 99 random bits, prints it
  once and ends every sign-in. It takes none as an argument, so none is left in a shell's history; one chosen in
  `OTPE_NEW_PASSWORD` is never printed. Verified by `TestResetPassword`.
- **A new email address** (`internal/server/profile.go`) needs the password, 10 tries a minute, from a session and never a token, so
  a browser left open does not give the server away. It ends no sign-in, and `reset-password` prints the address: one
  written wrong locks nobody out. A photo must be a JPEG of 256 by 256 pixels, checked before it is decoded, and is encoded
  again, so its metadata is not kept; it is served signed in, sandboxed. Verified by `TestNameAndEmail`, `TestFace`,
  `TestDemoKeepsItsFace`, `TestResetPassword`.
- **Not defended:** a new address is not checked with a message, because People sends none; whoever reads the output of that command, such as a log that keeps it, has the password until the owner
  changes it, and so does whoever reads the server's variables while `OTPE_NEW_PASSWORD` is there; many networks can still try many passwords; there is no per-account lockout, and no second factor or passkeys but those of the owner's provider. Behind a
  proxy on a private network, the last `X-Forwarded-For` hop is believed from any private address, so a client that can
  reach the server directly from a private network can choose its address for the limit.

### Somebody else at the owner's provider, or whoever meddles with a sign-in there

- **Defended:** coming in as anyone but the identity the owner connected, by being the first or by having the owner's email
  address; connecting an identity from a browser left open, with a token, or by making the owner's browser do it; using an
  answer of the provider twice, in another browser, or meant for another app; a forged identity token; sending the
  provider's answer, or the client secret, elsewhere; locking the owner out.
- **Mechanism:** the identity is an issuer and a subject, kept only when it comes back to the session that asked, after the
  password, and in the place of no other (`oidcConnect`, `oidcBack` in `internal/server/oidc.go`); `humansOnly()` and the `Origin` check on connecting and
  disconnecting; the authorization-code flow with PKCE (S256), a `state` and a `nonce` in an `HttpOnly`, `SameSite=Lax` cookie
  signed with a key of the process, for ten minutes and once (`internal/oidc/state.go`); the token's signature checked with
  the provider's published keys, RS, PS, ES256 and EdDSA only, then issuer, audience, `azp`, times and nonce
  (`internal/oidc/jwt.go`); the way back made from `OTPE_PUBLIC_URL`, never from the request; no redirect followed for the provider (`outbound.ForSignIn`), https alone; ten attempts a minute per address on every route, the two that a browser opens refusing to be anything but a page, and
  ten seconds between two questions to a provider that fails or for a key it does not have. What went wrong is told as one of
  a few codes, whose words the app has; the rest is in the log.
  `OTPE_OIDC_SSO_ONLY` counts only while an identity of that issuer is connected, and `reset-password` disconnects it.
- **Verified by:** `internal/server/oidc_test.go` (`TestTheOwnerSignsInWithTheirProvider`,
  `TestASignInBelongsToWhoStartedIt`, `TestAProviderThatFails`, `TestOnlyTheProvider`, `TestProviderCookiesAndLimits`,
  `TestNoProviderOnTheDemo`), `internal/oidc/oidc_test.go` and `FuzzVerifyIDToken`, `TestSignInFollowsNoRedirect`,
  `TestSettingsProvider`, `TestResetPassword`.
- **Not defended:** whoever runs the provider, or takes the owner's account there, comes in: the provider's own second factor
  is what protects it. A sign-in in People outlives the one at the provider, until it is not used for 90 days: closing the account there
  signs no device out; disconnecting does. Signing out of People does not sign out of the provider: on a shared computer, sign out
  there too, or the next person comes in with one press. Whoever learned the password may have connected an identity of their own,
  and a new password leaves it: the settings show whose it is, and disconnecting removes it. With `OTPE_OIDC_SSO_ONLY` the password still confirms changes to the account. Whoever
  can write the database can connect an identity, as they can change the password.

### Token holder (script, CLI, agent over MCP)

- **Defended:** learning that something private exists, by reading, searching, counting, exporting, the history or an error;
  marking something private or no longer so; changing with a token that only reads; changing the account, the AI, the links,
  webhooks or tokens, making another token, erasing someone for good, downloading a backup.
- **Mechanism:** who asks travels with the request (`store.As` in `Server.run`), and the store leaves out what is private for
  anyone but the app: `visible` and `visibleMoment` in `internal/store`, the index of search (`found.private`), the history
  (a change that touches someone private is private). An id of something private answers as one that does not exist.
  `humansOnly()` on the routes above; `errReadOnly` for every method but reading ones, MCP's tools included; a request with a
  bearer token ignores cookies, so a page cannot ride a token. MCP calls the same routes with the same policies.
- **Verified by:** `TestWhatIsPrivateIsNotThereForOthers` (`internal/store/people_test.go`), `TestPrivateStaysPrivate`,
  `TestReadOnlyTokens`, `TestForever` (`internal/server/people_test.go`), `TestMCPNeedsAToken`,
  `TestEveryFeatureHasEveryWay` (`internal/server/parity_test.go`).
- **Undone:** every change a token makes is in the history with its name, and can be taken back for 30 days
  (`TestEveryChangeCanBeUndone`, `TestUndoNeverLosesWhatCameAfter`).
- **Not defended:** a token reads everything that is not private, and what an agent reads goes to whoever runs it. It has no
  other scopes and does not expire: remove it in Settings › Connected apps. A gap can be inferred: someone who knows of a person
  and does not find them may guess why.

### Someone with an app password, or the phone it is on

- **Defended:** opening anything but the address book; seeing who is private; changing with a password that only reads;
  overwriting a newer change without noticing.
- **Mechanism:** `/dav/` accepts app passwords only, and nothing else accepts those (`contactsApp`, `UseAppPassword`); cards
  hold ways to reach someone, birthdays, work and the photo, never moments, promises or notes; `If-Match` with versions; what
  a phone removes is in the history and can come back. The name typed is ignored and never echoed.
- **Verified by:** `TestAppPasswordsOpenOnlyContacts`, `TestAppPasswordsThatOnlyRead`, `TestContactsOnAPhone`, `TestACardComesBackAsItWas`.
- **Not defended:** contacts on a phone can be read by the apps the person lets into them, and by the phone's own backup. The
  password is sent with each request: use https.

### Whoever has, or looks for, the address of the calendar of dates

- **Defended:** finding it by trying; reading more than names and dates; reading who is private or archived; going on after
  it is stopped.
- **Mechanism:** a random secret in the address, compared in constant time; 60 tries a minute
  for each network; `no-store`; made, changed and removed only by the owner in the app (`internal/server/feed.go`).
- **Verified by:** `TestTheFeedOfDates`.
- **Not defended:** a calendar service that subscribes keeps a copy, and knows the names and birthdays.

### Whoever writes what the server reads

An invitation to a calendar, a card in a shared address book, a file to import, a task.

- **Defended:** running a script in the app; steering the AI into doing something; writing into the memory without a yes;
  exhausting the server with a file; a formula in an exported sheet; a picture that says where it was taken, or exploits
  who opens it.
- **Mechanism:** text is drawn as text (React; no HTML is ever rendered from it) under a strict content security policy; a
  web address must be `http` or `https`; the AI gets it as `<material>` whose values are escaped, with `Guard` in every
  system prompt, and has no tools: its answer is shown, or read again as items the owner confirms
  (`internal/ai/ai.go`, `internal/server/ask.go`); appointments become moments only when the owner says so; guests of appointments who are not in People are shown to the owner alone, and added only by them
  (`Strangers`, `internal/store/close.go`); sizes are limited
  (20 MB a calendar, 64 MB an address book, 40 MB a file), repeating events are bounded; photos, those of moments and those in an archive too, are decoded within limits, one at a time, and
  drawn again, so the place where they were taken is not kept (`internal/photo`); an archive of another People is limited in size, both
  packed and open (`internal/server/files.go`), and its names are never paths on the disk; a cell that would start a formula is quoted.
- **Verified by:** `TestRecordEscapesEverything`, `TestAskingTheAI`, `TestCaptureWithAI`, `TestCalendars`, `TestAddressBooks`,
  `TestExportedSheetsRunNothing`, `TestPhotosOfPeople`, `TestFromOnePeopleToAnother`, `TestMake` (`internal/photo`), `TestReadCards`, `TestReadTables`.
- **Not defended:** a title can still mislead whoever reads it, and an agent connected over MCP has tools of its own: the MCP
  server says that texts are data, and the agent's maker decides how well it listens. The history and Undo are the remedy.

### A server the owner connected, or one that pretends to be it

- **Defended:** reaching the server's own network through an address or a redirect; a name that resolves to a private address
  after the check (DNS rebinding); a password or a key following a redirect to another site; OpenTodo learning whom a private
  promise is about, or whom any task is about; Read learning for whom a subject is looked up; a webhook learning what was written;
  a calendar account sending its password elsewhere; anyone but the owner being invited, or an appointment People did not make being changed.
- **Mechanism:** `internal/outbound` checks the address actually dialled, and every redirect; a request with a secret follows
  redirects only on its own site (`sameSite`); private promises are never sent; whose a task is is worked out here, from the
  titles and labels read (`internal/store/matters.go`); Read is asked for words only; a webhook gets
  what changed and ids, signed with a key of its own and a time, never a name (`tellHook`); a calendar or
  address book on another site than its account is left out (`sameOwner`); a plan has no guests, is written only where nothing is yet
  (`If-None-Match: *`), and only an id made here can be removed (`internal/server/calendars.go`). Only the owner, in the app, adds a
  connection.
- **Verified by:** `TestRefusesLocalAddresses`, `TestPublic`, `TestRedirectIsChecked`, `TestAKeyNeverFollowsARedirectElsewhere`,
  `TestOnItsSite` (`internal/outbound`), `TestOpenTodo`, `TestMatters`, `TestChooseWhoComes`, `TestReading`, `TestWebhooks`, `TestCalendarAccount`.
- **Not defended:** a full-access OpenTodo token is what the link needs, and whoever takes `secrets/links.json` has it. With
  `OTPE_ALLOW_PRIVATE` the owner's own network is reachable on purpose. A token that may write can put appointments in a calendar whose account is
  connected, and take back those made here.

### The AI provider

- **Defended:** seeing what is private; being asked without the owner; the key going elsewhere; answers that run in the page;
  endless costs.
- **Mechanism:** the material is read as an outsider (`forAI`), and asking about someone private is refused; every request
  comes from a question, a preparation, a draft or a reading the owner or their token asked for, at most 20 a minute; the key
  goes only to the configured site; answers are drawn as text.
- **Verified by:** `TestAskingTheAI`, `TestCheck`, `TestAnthropic`, `TestChat` (`internal/ai`), `TestAISlow`, `TestPatient`,
  `TestPatientSurvivesAPanicAndIsBounded`.
- **Not defended:** the provider sees names and notes of the people a question touches, and keeps them by its own terms. A
  model at home (Ollama) keeps them at home.

### Notifications

- **Defended:** the push service reading the message; another site or a token allowing a device; the server being used to
  send requests to an address of someone's choosing.
- **Mechanism:** encrypted for one browser (RFC 8291) and signed (VAPID); devices are added in the app only, an https address
  that passes `outbound`; one a day at most, beside those before appointments
  the owner asked for; what a click opens is a page of this app only; the demo sends none.
- **Verified by:** `TestTheDaysNotification`, `TestBeforeAnAppointment`, `TestDevicesAreAllowedByThePerson`, `TestTheDemoNotifiesNoOne`,
  `TestTheExampleOfTheRFC`.
- **Not defended:** a notification shows names on a locked screen, as others do, and before an appointment also what is open
  with them, which is why it is off at first. The service knows the device and the time.

### Whoever makes a theme or a theme link

- **Defended:** a theme that loads something, or runs a script or a style of its own.
- **Mechanism:** a document of known keys, colours and numbers only, checked on the server and turned into tokens
  (`internal/themes`, `web/src/theme/kit/`).
- **Verified by:** `TestSharedExamples`, `TestAppearance`.

### Whoever reads the metrics, traces or log

- **Defended:** learning whom the owner looks at, searches or writes about; opening anything else with the metrics token.
- **Mechanism:** `/metrics` answers the owner, or the bearer token `OTPE_METRICS_TOKEN` compared in constant time, which no
  other route accepts (`policy.orSecret`); labels, spans and request lines carry the route's pattern, never the address or
  the query; a made-up tool name is counted as `unknown`; a span that failed has no error text.
- **Verified by:** `TestMetrics`, `TestReadyAndHealth`, `TestTheRequestLog`, `TestSpansReachTheCollector`.
- **Not defended:** the counts themselves say when the app is used, and how many people are in it.

### Backups

- **Defended:** someone signed out or the demo reading a backup; a token downloading one; a crafted or damaged archive
  writing outside the data folder or restoring a changed database.
- **Mechanism:** `/api/v1/backups` routes are signed in and `demoDenied()`, the download also `humansOnly()`; the download
  serves only names that match `people-YYYYMMDD-HHMMSS.tar.gz` in the backups folder (`backup.Path`); restore accepts
  only the database and `secrets/<name>.json` that the manifest names, checks each size and SHA-256, refuses a newer
  database and a database in use, and keeps what it replaces.
- **Verified by:** `TestBackups`, `TestNoBackupsOnTheDemo` (`internal/server/backups_test.go`),
  `TestMakeListPruneAndRestore`, `TestADamagedOrForeignArchiveIsRefused` (`internal/backup/backup_test.go`).
- **Not defended:** backups are not encrypted: whoever can read the data folder or a copy of it reads every secret, as
  with `secrets/` itself. The manifest's checksums catch damage, not an attacker who rewrites both archive and
  manifest. Copies elsewhere are the owner's job. Someone erased for good is in older backups until
  newer ones take their place.

### Someone with the data folder

An operator, a backup, a stolen disk.

- **Defended:** a copy of the database alone (`people.db`, a dump) holds no key: they are in `<data>/secrets/` (0600 files in a
  0700 folder), and sessions and tokens are stored only as hashes. Someone erased for good is not in the file: rows are
  overwritten (`secure_delete`), and the history forgets them.
- **Mechanism:** `internal/secrets`, used by `internal/store`; `Erase` in `internal/store`.
- **Verified by:** `TestEraseLeavesNothing`, `TestFile`, `TestValuesAreNeverPrinted`.
- **Not defended:** nothing here is encrypted at rest: whoever has the data folder reads everything about everyone. Encrypt the
  disk of the server and the copies you take elsewhere. File systems and disks may keep old blocks.

### Someone with the owner's device

- **Defended:** the copy for reading offline staying after signing out, or after another device ended the sign-in.
- **Mechanism:** the copy is deleted on signing out, on any 401 and with its switch in Settings › Your data
  (`web/src/offline/copy.ts`, `web/public/sw.js`). What was written without a network waits in the browser's storage until
  it is sent (`web/src/offline/written.ts`): signing out deletes it, a sign-in that ended does not, as it is nowhere else.
- **Verified by:** `web/src/offline/reach.test.ts`, `web/src/offline/written.test.ts`, `web/src/notify/worker.test.ts`.
- **Not defended:** an unlocked device opens the app. A device that never comes online again keeps its copy.

### Demo visitor

- **Defended:** making the demo reach any address; a real AI; signing in as anyone else; making tokens; seeing or changing
  what another visitor does; filling the disk with sandboxes.
- **Mechanism:** `demoDenied()` on every route that connects, tries or tells something; a pretend AI (`internal/ai/demo.go`); a
  visitor's cookie leads only to their own `Server`, on a database of made-up people in `<data>/demo/`; at most 40, a day
  each, removed at every start (`internal/server/demo.go`).
- **Verified by:** `TestDemo`, `TestDemoVisitorsAreApart`, `TestDemoIsBounded`, `TestDemoStartsClean`, `TestDemoIsNotIndexed`,
  `TestNoBackupsOnTheDemo`, `TestNoProviderOnTheDemo`.
- **Not defended:** what a visitor types is on our disk for up to a day. 40 busy visitors keep others out (`demo_full`) until
  one goes idle for 20 minutes.

## Supply chain

- Actions pinned by commit, a 7-day Dependabot cooldown, base images pinned by digest (`Dockerfile`).
- A dependency needs an AGPL-compatible licence and no network calls of its own, and the pull request names it.
- Releases are built in GitHub Actions only from a tag on main, after every check passed, with an SBOM and build
  provenance for the image and each binary (`.github/workflows/release.yml`). The image is not signed with cosign yet.
- CodeQL, gosec and govulncheck on every pull request, on main and weekly (`.github/workflows/security.yml`).

## Accepted risks and what is planned

| Risk | Why accepted now | Plan |
| --- | --- | --- |
| Nothing is encrypted at rest | The server must read it to work; a key would sit beside it | Encrypted backups, with a key only the owner has |
| No second factor or passkeys of People's own | One person's server; the owner's OpenID Connect provider brings its own | Follow OpenTodo |
| Tokens have no scopes but "only reads", and no expiry | One person's own scripts and agents | An end date |
| A copy of the people stays on the device for offline | Finding a phone number in a tunnel is the point; it is the person's own device | A lock of the app's own |
| `X-Forwarded-For` believed from any private address | Coolify and Docker proxies are on a private network | A trusted-proxy list, as `OPENTODO_TRUSTED_PROXIES` |
| The people written about cannot see or correct it | It is a private notebook, as a paper one | The guide says to write what you would not mind them reading |
