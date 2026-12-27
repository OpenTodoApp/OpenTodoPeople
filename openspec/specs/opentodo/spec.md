# opentodo Specification

## Purpose
The owner's OpenTodo and People, each doing its part.

## Requirements

### Requirement: Link to OpenTodo

The owner SHALL link their OpenTodo with its address and a token made there, tried before it is kept. Tokens and the
demo SHALL not link nor unlink. The token SHALL never be shown again. Unlinking SHALL forget it and leave the tasks
where they are. The address SHALL be a public one unless private ones are allowed.

#### Scenario: A wrong token

- **WHEN** OpenTodo refuses the token
- **THEN** the answer says that it was the token, and nothing is saved

#### Scenario: Not linked

- **WHEN** a sync is asked without a link
- **THEN** the answer is 409 `opentodo_not_linked`

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: What goes to OpenTodo

As the owner chose, their promises, the hellos of the day and dates coming up SHALL become tasks, once each, with a
link to the person, in the project chosen. Nothing private SHALL go.

#### Scenario: Twice

- **WHEN** the server syncs twice
- **THEN** there is one task for each promise

#### Scenario: Private

- **WHEN** a promise to someone private has a day
- **THEN** no task is made

### Requirement: Done on one side, done on the other

A promise ticked in either SHALL be ticked in both. A completed task of a hello SHALL write that they were in touch.

#### Scenario: Ticked there

- **WHEN** the task of a promise is completed in OpenTodo
- **THEN** the promise is kept here after the next sync

#### Scenario: Ticked here

- **WHEN** the promise is ticked here
- **THEN** the task is completed there after the next sync

### Requirement: Open tasks beside people

As the owner chose, on at first, the open tasks there SHALL be read every ten minutes and on request, only to show those
about someone beside them (matters). They SHALL be forgotten when the choice is turned off or the link removed. A task made
by People SHALL not be read back.

#### Scenario: Turned off

- **WHEN** the owner turns it off
- **THEN** no task of OpenTodo is kept or shown here

### Requirement: What comes from OpenTodo

Appointments of its calendar with people the owner knows, and completed tasks that name someone, SHALL be proposed as
moments and written only after a yes.

#### Scenario: A completed task

- **WHEN** "Call Marta" is completed in OpenTodo
- **THEN** Today asks whether to write down a call with Marta
