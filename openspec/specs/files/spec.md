# files Specification

## Purpose
Bringing people in from other apps, and taking everything away in formats others read.

## Requirements

### Requirement: Import only adds

The server SHALL read vCard, the CSV of Google, Outlook, LinkedIn and others with their columns shown and chosen,
Monica's JSON and its own. It SHALL say what a file holds before writing, and let the
owner take only some of the people in it. Who is there already, by email, phone or
whole name, SHALL get only what was missing. One Undo SHALL take back the whole import.

#### Scenario: Twice the same file

- **WHEN** a file is imported again
- **THEN** nobody is added, and nothing changes

#### Scenario: Only some

- **WHEN** the owner takes out two of ten people before importing
- **THEN** eight are looked at and the two are not here

#### Scenario: Not a file it reads

- **WHEN** another file is sent
- **THEN** the answer is 400 and names what can be sent

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Export takes everything

The owner SHALL take away everything as an archive with the photos, everything but the photos as JSON, contacts as
vCard, and a table as CSV. The archive and the JSON SHALL be readable by another People, which SHALL draw the photos
again and limit what an archive may hold. A cell of the table SHALL not start a formula. An export asked with a token SHALL leave out what is
private.

#### Scenario: Another server

- **WHEN** the JSON of one server is imported in an empty one
- **THEN** people, moments, notes, dates and ties are the same

#### Scenario: A name that is a formula

- **WHEN** someone is named `=1+1`
- **THEN** the cell is text in a spreadsheet
