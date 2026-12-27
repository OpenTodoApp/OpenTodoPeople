# closeness Specification

## Purpose
From everyone in an address book to those the owner wants to keep close, without a chore.

## Requirements

### Requirement: One person at a time

The app SHALL show, one by one, the people who are in no circle and have no rhythm of their own, those the owner has
appointments with first and then those of whom more is known. For each the owner SHALL be able to choose a circle, to
leave them without a rhythm, to archive them, or to go on. Each choice SHALL be one change with one Undo. The app SHALL
say that it can be stopped, and SHALL not ask again by itself.

#### Scenario: Into a circle

- **WHEN** the owner presses a circle, or its number on a keyboard
- **THEN** the person is in it, the next one is shown, and Undo brings the first back

#### Scenario: No circle yet

- **WHEN** there is no circle
- **THEN** the page offers to make the first three

#### Scenario: Nobody left

- **WHEN** everyone has a place
- **THEN** the page says so

#### Scenario: Someone private

- **WHEN** a token asks who is in no circle
- **THEN** whoever is private is not in the answer

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401

### Requirement: Whom the calendar knows

The app SHALL propose, to the owner only, the guests of their appointments who are not in People, by the name in the
invitation or the one that can be read in the address. It SHALL leave out rooms, machines, the owner, and appointments
with more than eight guests. Nobody SHALL be added without a yes, and a no SHALL be remembered.

#### Scenario: Added

- **WHEN** the owner adds one
- **THEN** they are in People with their address, and their appointments are found

#### Scenario: Not this one

- **WHEN** the owner says no
- **THEN** that address is not proposed again

#### Scenario: A token

- **WHEN** a token asks for them
- **THEN** the answer is 403

### Requirement: From the phone itself

Where the browser lets a person pick contacts of the phone, the app SHALL offer it, and SHALL read only those picked,
showing what they are before anything is written.

#### Scenario: A browser without it

- **WHEN** the browser has no such list
- **THEN** the button is not there
