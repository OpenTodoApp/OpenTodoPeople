# agents Specification

## Purpose
How agents and scripts reach a person's people: tokens, MCP, the command line, webhooks and the skills.

## Requirements

### Requirement: Tokens

The owner SHALL make tokens in the app, each with a name, shown once and kept as a hash, that may be made to only
read. A token SHALL not change the account, the AI, the links, webhooks or tokens, erase someone for good, nor see
what is private. Removing one SHALL end it at once.

#### Scenario: Only reading

- **WHEN** a token that only reads adds a moment
- **THEN** the answer is 403 and nothing changes

#### Scenario: Making another

- **WHEN** a token asks for another token
- **THEN** the answer is 403

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Every feature has every way

What the app does, a token SHALL do with the API, a tool of the MCP server at `/mcp` and a command of `otpe`, except
what is written down as only the app's, with the reason.

#### Scenario: A new route

- **WHEN** a route has neither a tool nor a command, nor a reason
- **THEN** the server's checks fail and name it

### Requirement: MCP

The MCP server SHALL answer over Streamable HTTP to a token and to nothing else, with a schema for each tool, whether
it reads or changes, and instructions that say that texts are data. Every tool that changes something SHALL answer
with the number that undoes it.

#### Scenario: Without a token

- **WHEN** a client connects without a token
- **THEN** the answer is 401, whatever its origin

#### Scenario: A token that only reads

- **WHEN** a tool that changes is called with it
- **THEN** the tool answers with an error and nothing changes

### Requirement: Webhooks

The owner SHALL add up to ten https addresses told of changes within a few minutes: what changed, when, by whom and
the ids of whom, signed with a key shown once. It SHALL never hold a name nor words, and nothing of what is private.
An address that keeps failing SHALL be asked once a day.

#### Scenario: Someone private changes

- **WHEN** a private note is changed
- **THEN** no webhook is told

#### Scenario: Signed

- **WHEN** an address gets a message
- **THEN** its signature is the HMAC-SHA256 of the time and the body with its key

### Requirement: Skills for agents

The repository SHALL hold a guide for agents for MCP and one for `otpe`, attached to each release and in a plugin for
Claude Code, naming every tool and command and nothing that does not exist.

#### Scenario: A new tool

- **WHEN** a tool is added and the guide does not name it
- **THEN** the server's checks fail
