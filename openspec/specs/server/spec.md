# server Specification

## Purpose
The server itself: one binary and one SQLite file, every route with a policy, no telemetry and no required variable.

## Requirements

### Requirement: The server starts with nothing to set

The server SHALL start with no environment variable set, keep its data in `/data`, listen on port 8080 and refuse to
start when a variable it reads is malformed, naming every malformed one.

#### Scenario: First start

- **WHEN** the image starts with no variables
- **THEN** it creates its database in `/data` and its health check passes

#### Scenario: A wrong variable

- **WHEN** `OTPE_ADDR` is `8080` and `OTPE_DEMO` is `maybe`
- **THEN** the server does not start, and the message names both variables

### Requirement: Every route has a policy

Every route SHALL be signed in, public with a written reason, or open to an app password alone. A signed-in route
SHALL answer 401 `signed_out` to a request without a sign-in.

#### Scenario: Signed out

- **WHEN** someone without a sign-in asks for any signed-in `/api/` route
- **THEN** the answer is 401 with the code `signed_out`

#### Scenario: Unknown file

- **WHEN** someone asks for a file the app does not have, or a hidden one
- **THEN** the answer is 404 with the code `not_found`

### Requirement: Changes come only from the app's own address

A request that is not GET or HEAD SHALL be refused with 403 `wrong_address` unless its `Origin` is the public address
(`OTPE_PUBLIC_URL`) or, when none is set, the address the request was sent to. A request with a token or an app
password needs no `Origin`.

#### Scenario: Another site

- **WHEN** a page on another site makes a browser send a POST to the server
- **THEN** the answer is 403 and nothing changes

### Requirement: The server says what it is

`GET /api/v1/status` SHALL be public and answer the version and whether this is the demo, with no data of anyone. On
the demo every answer SHALL carry `X-Robots-Tag: noindex, nofollow`.

#### Scenario: The demo

- **WHEN** the server runs with `OTPE_DEMO=true`
- **THEN** the status says `demo: true` and the app says that it is a public demo

#### Scenario: The server cannot read its database

- **WHEN** the database does not answer
- **THEN** `/healthz` answers 503 and the container is unhealthy

### Requirement: The same protections as OpenTodo

Every answer SHALL carry a strict content security policy, `nosniff`, `no-referrer` and no framing; over https also
HSTS. API answers SHALL not be cached. The image SHALL run as a non-root user on a read-only filesystem, writing only
to `/data`.

#### Scenario: Read-only image

- **WHEN** the image runs with `--read-only --cap-drop ALL --security-opt no-new-privileges`
- **THEN** it becomes healthy

### Requirement: Outbound requests go only where the owner said

The server SHALL reach other servers only for what the owner connected, SHALL refuse private, local and special
addresses, also after a redirect, unless `OTPE_ALLOW_PRIVATE` is `true`, and SHALL send a key or a token only to the
site it was given for. There SHALL be no telemetry.

#### Scenario: A calendar at a private address

- **WHEN** the owner adds `http://192.168.1.2/cal.ics` and private addresses are not allowed
- **THEN** it is refused and nothing is asked

#### Scenario: A redirect elsewhere

- **WHEN** a server the owner connected answers with a redirect to another site
- **THEN** the token is not sent there

### Requirement: Keys and tokens are kept out of the database

The server SHALL keep the AI's key, the passwords and tokens of what is connected and its own keys in files under
`<data>/secrets/`, readable only by the server's user, and never in the database. Disconnecting something SHALL remove
its key. No answer, log or export SHALL contain one.

#### Scenario: A copy of the database

- **WHEN** someone gets `people.db` without the `secrets` folder
- **THEN** it holds no key and no token but the hashes of those that sign in

### Requirement: API description

The server SHALL describe every `/api/v1` route in an OpenAPI 3.1 document made from the server's own tests and code,
never by hand, and SHALL serve it at `GET /api/v1/openapi.json` to anyone. The checks SHALL fail when the document in
the repository is not the one the tests make, or when a route has no test that calls it successfully, or no summary.

#### Scenario: Signed out

- **WHEN** someone not signed in asks for `/api/v1/openapi.json`
- **THEN** the answer is the description, with the version of the API and not the server's

#### Scenario: A new route without a test

- **WHEN** a route is added and no test calls it
- **THEN** the server's checks fail and name the route

### Requirement: Backups

The server SHALL write a backup of its database and secrets to its data folder once a day and keep the newest 7, or as
many as `OTPE_BACKUPS` says (0 keeps none); the demo SHALL keep none. Each backup SHALL be one archive whose manifest
gives the versions and the size and SHA-256 of each file. A person SHALL list backups and make one now in the app, on
the API, over MCP and with `otpe`, and download one in the app. Restoring SHALL need the server stopped, check every
file, refuse a backup from a newer version, and keep what it replaces.

#### Scenario: The daily backup

- **WHEN** a day has passed since the newest backup
- **THEN** the server writes a new one, and the oldest beyond the number kept goes

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

#### Scenario: A token downloads a backup

- **WHEN** a token asks to download a backup
- **THEN** the answer is 403, and the list and making one now still work with it

#### Scenario: A damaged backup

- **WHEN** the owner restores a backup whose database does not match its checksum
- **THEN** the restore stops before touching anything and says so

### Requirement: Observability

`GET /metrics` SHALL answer in Prometheus's text format, only to the owner or to the bearer token in
`OTPE_METRICS_TOKEN`, which SHALL open no other route. `GET /readyz` SHALL be public and say only whether the server
can do its work, and which part cannot. `GET /api/v1/health`, MCP and `otpe` SHALL say how it is now. With
`OTPE_OTLP_URL`, requests and jobs SHALL be sent there as traces. No metric, trace or request line SHALL name a
person, a search or an address someone opened.

#### Scenario: Prometheus reads the metrics

- **WHEN** a request for `/metrics` carries the token in `OTPE_METRICS_TOKEN`
- **THEN** the answer is 200, and the same token is refused with 401 by every other signed-in route

#### Scenario: Signed out

- **WHEN** someone signed out asks for `/metrics` or `/api/v1/health`
- **THEN** the answer is 401

#### Scenario: A search in the log

- **WHEN** someone searches while the log's level is `debug`
- **THEN** the line has the route, the status and the duration, and not the words searched

### Requirement: Installed where people already are

Each release SHALL be an image for amd64 and arm64, a binary for each system, Linux packages, a Helm chart, and
entries for the project's own stores; templates for the other platforms SHALL be in `deploy/` and SHALL set only
variables the server reads.

#### Scenario: A template with a wrong variable

- **WHEN** a template sets a variable the server does not read
- **THEN** `make deploy` fails and names both
