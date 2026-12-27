# accounts Specification

## Purpose
Who a server belongs to: the one person who sets it up, signing in and sessions, and a visitor of the demo.

## Requirements

### Requirement: The owner is made with the code in the log

While no account exists, the server SHALL print a setup code in its log and accept `POST /api/v1/setup` with that code
to make the account of the person the server belongs to. `OTPE_SETUP_CODE` SHALL choose the code. A server SHALL have
one account: once it exists, setup SHALL be refused, and no route SHALL make another.

#### Scenario: Wrong code

- **WHEN** someone sends setup with another code
- **THEN** the answer is 403 `wrong_code` and no account is made

#### Scenario: Second owner

- **WHEN** setup is sent again after the owner exists
- **THEN** the answer is 409 `set_up`

### Requirement: Signing in

The owner SHALL sign in with their email address, in any case, and password. Ten attempts a minute per network address
SHALL be allowed on each route that takes a secret; more SHALL get 429 `slow_down`. A sign-in SHALL last 90 days from
its last use.

#### Scenario: Wrong password

- **WHEN** the password is wrong
- **THEN** the answer is 401 `wrong_sign_in`, the same as for an unknown address

### Requirement: A forgotten password

`opentodopeople reset-password`, run where the server's data is, SHALL give the owner a new password made at random,
print it once with the address to sign in with, disconnect the identity of their provider and end every sign-in. It
SHALL change nothing else. With `OTPE_NEW_PASSWORD` it SHALL set that password instead and SHALL NOT print it. No
route SHALL do the same.

#### Scenario: The owner forgot it

- **WHEN** they run `opentodopeople reset-password` on their server
- **THEN** the password it prints signs them in, the old one does not, and their people are as before

#### Scenario: Nobody has an account yet

- **WHEN** the command runs on a server that was never set up
- **THEN** it fails, and says to open the server's address to make the account

### Requirement: The person changes who they are

The owner SHALL change their name, email address and picture in the settings. A new address SHALL need their password,
SHALL apply at once and SHALL end no sign-in. The picture SHALL be their initials or one of five drawings, or a photo
of which only the pixels chosen are kept. Tokens and the demo's visitors SHALL change none of these.

#### Scenario: A new address

- **WHEN** the owner writes a new address and their password
- **THEN** the new address signs in and the old one does not, and every device signed in stays so

#### Scenario: Signed out

- **WHEN** someone signed out asks for the picture or changes any of these
- **THEN** the answer is 401

#### Scenario: A wrong password

- **WHEN** the password is wrong
- **THEN** the answer is 403 `wrong_password` and the address stays as it was

### Requirement: Signing in with a provider

With `OTPE_OIDC_ISSUER` and `OTPE_OIDC_CLIENT_ID`, the owner SHALL be able to sign in with that OpenID Connect
provider, through the authorization-code flow with PKCE. Only the identity the owner connected, by its issuer and
subject, SHALL sign in: neither the first to come nor one with the owner's email address. Connecting and disconnecting
SHALL need a session and the owner's password, and SHALL be refused to tokens. The server SHALL not start with a
provider that is not https, or without `OTPE_PUBLIC_URL`. With `OTPE_OIDC_SSO_ONLY=true` the password SHALL sign
nobody in while an identity is connected, and SHALL sign in while none is. The demo SHALL have no provider.

#### Scenario: Somebody else of the same provider

- **WHEN** another identity of the provider signs in, with the owner's email address
- **THEN** nobody is signed in, and the sign-in page says that it is not the account connected to the server

#### Scenario: Nothing is connected

- **WHEN** a provider is set and no identity is connected
- **THEN** the sign-in page does not offer it, and nobody signs in with it

#### Scenario: The password refused

- **WHEN** the owner's address and password are sent while an identity is connected and the provider alone signs in
- **THEN** the answer is 403 `sso_only`

### Requirement: The demo gives each visitor a sandbox

On a server with `OTPE_DEMO=true`, a visitor SHALL get, with one button and without a password, a whole server of
their own with made-up people, apart from every other visitor's, deleted after a day and when the server starts. At
most 40 SHALL live at once: a new visitor SHALL take the place of the one unused for longest when it has not been used
for 20 minutes, and SHALL otherwise be asked to come back later. Its days SHALL be reckoned from today, so that Today
always has something to say.

#### Scenario: Two visitors

- **WHEN** two visitors try the demo and one removes a person
- **THEN** the other still has them

#### Scenario: Too many visitors

- **WHEN** 40 sandboxes are in use and someone tries the demo
- **THEN** the answer is 503 `demo_full`

#### Scenario: Abuse is closed

- **WHEN** a visitor of the demo adds a calendar, a webhook, an AI or a token
- **THEN** the answer is 403 and nothing is asked of any address
