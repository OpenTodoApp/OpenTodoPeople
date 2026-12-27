# reading Specification

## Purpose
What the owner kept in OpenTodo Read, beside those who would like it.

## Requirements

### Requirement: Kept in Read

With their Read linked by a token, someone's page SHALL show what the owner kept there about that person's interests.
Read SHALL be asked for the words only, never told for whom. Someone private SHALL not be looked up. The address SHALL
be a public one unless private ones are allowed.

#### Scenario: Jazz

- **WHEN** Tom's interests have jazz, and two kept articles are about it
- **THEN** they are on Tom's page, with their links

#### Scenario: Read does not answer

- **WHEN** the owner's Read is off
- **THEN** the page says so in a line, and the rest of it is there

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`
