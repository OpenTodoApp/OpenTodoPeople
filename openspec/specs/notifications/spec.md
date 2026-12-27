# notifications Specification

## Purpose
One gentle message a day, and a word before an appointment for who wants it, on the devices the owner chose.

## Requirements

### Requirement: One a day at most

Beside what the owner asked for before appointments, the server SHALL send at most one notification a day, at the owner's hour and in their time zone, when Today has
something to say, and none otherwise. Its choice SHALL be the one Today shows.

#### Scenario: A quiet day

- **WHEN** Today has nothing to say
- **THEN** nothing is sent

#### Scenario: A server that was off

- **WHEN** the server was off at the hour and starts later the same day
- **THEN** it is sent then, once

### Requirement: Before an appointment

The owner SHALL choose to be told, from never, as at first, to two hours before an appointment with someone they know, what
is open with them. It SHALL be sent once for each appointment, only when something is open, and SHALL open the page to talk
with them. One the owner put aside SHALL not be told.

#### Scenario: Something to ask

- **WHEN** a coffee with Marta begins in half an hour, and the owner waits for an address from her
- **THEN** one notification says with whom, when, and what is open

#### Scenario: Nothing open

- **WHEN** nothing is open with those of an appointment
- **THEN** nothing is sent

### Requirement: Devices are allowed in the app

Each device SHALL be allowed in the app by the owner, tested there and removed there. Tokens and the demo SHALL not.
The message SHALL be encrypted for that browser.

#### Scenario: A token

- **WHEN** a token asks to add a device
- **THEN** the answer is 403

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

#### Scenario: A device that is gone

- **WHEN** the push service says that the device is no more
- **THEN** it is removed
