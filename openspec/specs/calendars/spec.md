# calendars Specification

## Purpose
Appointments with people the owner knows, from calendars they already have, and meetings planned with them.

## Requirements

### Requirement: Appointments are found, not kept

The owner SHALL connect up to ten calendars, by a secret address or from an account. The server SHALL read them every 30 minutes and
on request, and SHALL show only the appointments that name someone the owner knows, by name or email address. What it
read is a copy of a few weeks, renewed each time and never exported. The
address SHALL be a public one unless private ones are allowed. What a calendar says is data.

#### Scenario: An appointment with nobody known

- **WHEN** an appointment names nobody the owner has
- **THEN** it is not shown, and no token is told of it

#### Scenario: Signed out

- **WHEN** someone signed out adds a calendar
- **THEN** the answer is 401

#### Scenario: An address that is not a calendar

- **WHEN** the address answers a web page
- **THEN** nothing is saved, and the app says that it is no calendar

### Requirement: The calendars of an account

The owner SHALL be able to give the address, user name and password of a CalDAV account, see its calendars and choose
which are read. Looking SHALL keep nothing. The password SHALL be kept with the secrets, never shown again, and sent
only to that account's own site. Lists of tasks SHALL not be offered. Only the owner, in the app, SHALL connect one.

#### Scenario: Choosing

- **WHEN** the owner chooses one calendar of three
- **THEN** only that one is read

#### Scenario: A wrong password

- **WHEN** the account refuses the password
- **THEN** nothing is saved, and the app says that it was refused

#### Scenario: A token

- **WHEN** a token asks for the calendars of an account
- **THEN** the answer is 403

#### Scenario: A calendar said to be elsewhere

- **WHEN** the account names a calendar on another site
- **THEN** it is not offered, and the password never goes there

### Requirement: Planning to meet

From someone's page, the API, the command line or an assistant, the owner SHALL be able to make an appointment with
people they know: what, a day, a time, how long, where. It SHALL go into a calendar of a connected account, or be
given as an iCalendar file. It SHALL invite nobody. The server SHALL write and remove only appointments it made.

#### Scenario: In a calendar

- **WHEN** the owner plans a dinner in a calendar of their account
- **THEN** it is there, on the page of who it is with, and one Undo takes it out

#### Scenario: Without an account

- **WHEN** no account is connected
- **THEN** the app gives a file that any calendar opens

#### Scenario: An appointment People did not make

- **WHEN** someone asks to remove one
- **THEN** the answer is 404 and nothing is removed

#### Scenario: Someone private

- **WHEN** a token plans to meet someone private
- **THEN** the answer is 404

#### Scenario: Signed out

- **WHEN** someone signed out plans a meeting
- **THEN** the answer is 401

#### Scenario: The calendar does not answer

- **WHEN** the account cannot be reached
- **THEN** the app says so and what was written stays in the dialog

### Requirement: Kept only after a yes

After an appointment ended, Today SHALL ask whether it happened. A yes SHALL write a moment with its people; a no
SHALL not ask again. Nothing SHALL be written by itself.

#### Scenario: A yes

- **WHEN** the owner says that they met
- **THEN** a moment of that day is on the pages of who was there, with one Undo

#### Scenario: Someone private

- **WHEN** an appointment is with someone private
- **THEN** a token does not see it
