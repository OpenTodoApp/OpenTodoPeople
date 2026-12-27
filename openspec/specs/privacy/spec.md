# privacy Specification

## Purpose
What is kept from everyone but the owner in the app, and what is gone for good.

## Requirements

### Requirement: Private does not exist for others

The owner SHALL mark a person, a moment or a note private. For a token, an agent, the AI, a phone's contacts, the
calendar of dates, a webhook, OpenTodo and an export asked with a token, it SHALL not exist: not in a list, a search,
a count, the history nor an error. What involves someone private SHALL be private too. Only the app SHALL mark
something private or no longer so.

#### Scenario: An agent looks for them

- **WHEN** an agent searches for the name of someone private
- **THEN** nothing is found, and nothing says that something was left out

#### Scenario: A token asks by number

- **WHEN** a token asks for the person by their id
- **THEN** the answer is 404 `not_found`, as for an id that never was

#### Scenario: A dinner with two

- **WHEN** a moment is with someone private and someone who is not
- **THEN** a token does not see the moment on either page

#### Scenario: Marked later

- **WHEN** someone becomes private after they were found by a token
- **THEN** the next search with the token does not find them

### Requirement: Someone can be deleted for good

Someone removed SHALL be deletable for good, by the owner in the app only, after saying so twice. Everything about
them SHALL go: their page, their moments with no one else, notes, dates, ties, photo, what the search and the history
hold. It SHALL not be undoable, and older backups SHALL be named as the place where they still are.

#### Scenario: Erased

- **WHEN** the owner erases someone for good
- **THEN** neither their name nor a word written about them is in the database file

#### Scenario: A token

- **WHEN** a token asks to erase someone for good
- **THEN** the answer is 403

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: The app asks nothing of others

The app SHALL load everything it shows from the owner's server: no fonts, images, maps, scripts or statistics from
elsewhere.

#### Scenario: Places

- **WHEN** someone opens Places
- **THEN** the page has names of cities and times, and no request leaves for a map
