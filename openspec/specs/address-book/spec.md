# address-book Specification

## Purpose
The owner's people in the contacts of their phone, and contacts kept elsewhere read into People.

## Requirements

### Requirement: A phone's own contacts

The server SHALL be an address book (CardDAV) that phones and computers sign in to with an app password made in the
app. A change there SHALL be a change here, with its Undo and the name of the device. Cards SHALL hold how to reach
someone, birthday, work, place and photo, and SHALL keep what a phone wrote that People does not know. Moments,
promises, notes, and whoever is private or archived SHALL not be sent.

#### Scenario: A number changed on the phone

- **WHEN** someone changes a number in their phone's contacts
- **THEN** the page here has it, and the history says which device did it

#### Scenario: A password that only reads

- **WHEN** a phone with one that only reads changes a card
- **THEN** the answer is 403 and nothing changes

#### Scenario: Changed on both sides

- **WHEN** a phone sends a card made from an older version
- **THEN** the answer is 412 and the phone asks again

#### Scenario: Signed out

- **WHEN** a request comes without an app password, or with the account's
- **THEN** the answer is 401

### Requirement: An app password opens only contacts

An app password SHALL open the address book and nothing else, SHALL be shown once, and SHALL be removed at any time.

#### Scenario: Elsewhere

- **WHEN** an app password is sent to `/api/v1` or `/mcp`
- **THEN** the answer is 401

### Requirement: Address books elsewhere

The owner SHALL connect up to ten CardDAV address books with a user name and an app password. They SHALL be read every
6 hours and on request, add who is new, fill only what is missing, and never be written to. The address SHALL be a
public one unless private ones are allowed.

#### Scenario: A wrong password

- **WHEN** the server refuses the password
- **THEN** nothing is saved, and the app says that the password was refused

#### Scenario: Signed out

- **WHEN** someone signed out adds one
- **THEN** the answer is 401
