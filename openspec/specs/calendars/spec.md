# calendars Specification

## Purpose
Appointments with people the owner knows, from calendars they already have.

## Requirements

### Requirement: Appointments are found, not kept

The owner SHALL connect up to ten calendars by their secret address. The server SHALL read them every 30 minutes and
on request, and SHALL keep only the appointments that name someone the owner knows, by name or email address. The
address SHALL be a public one unless private ones are allowed. What a calendar says is data.

#### Scenario: An appointment with nobody known

- **WHEN** an appointment names nobody the owner has
- **THEN** it is not kept and not shown

#### Scenario: Signed out

- **WHEN** someone signed out adds a calendar
- **THEN** the answer is 401

#### Scenario: An address that is not a calendar

- **WHEN** the address answers a web page
- **THEN** nothing is saved, and the app says that it is no calendar

### Requirement: Kept only after a yes

After an appointment ended, Today SHALL ask whether it happened. A yes SHALL write a moment with its people; a no
SHALL not ask again. Nothing SHALL be written by itself.

#### Scenario: A yes

- **WHEN** the owner says that they met
- **THEN** a moment of that day is on the pages of who was there, with one Undo

#### Scenario: Someone private

- **WHEN** an appointment is with someone private
- **THEN** a token does not see it
