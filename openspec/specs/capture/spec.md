# capture Specification

## Purpose
One field for anything, read into what it is about before it is saved.

## Requirements

### Requirement: A sentence becomes what it says

The server SHALL read a sentence, in English or Italian, into moments, things to remember, things for next time,
promises, gifts and dates, with people and days, by rules and without an AI. What it understood SHALL be shown and
corrected before anything is saved. A name nobody has SHALL be proposed as someone new.

#### Scenario: Three things at once

- **WHEN** the owner writes "Coffee with Marta yesterday, she is moving to Lisbon; send her the book on Friday"
- **THEN** it shows a moment of yesterday, something to remember and a promise for Friday, all of Marta

#### Scenario: Two Martas

- **WHEN** two people have the name
- **THEN** it asks which, and saves nothing until it knows

#### Scenario: Nobody is named

- **WHEN** a sentence names nobody and is not written on someone's page
- **THEN** it is shown as unsure, and cannot be saved until someone is chosen

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Saved together, undone together

Everything read from one sentence SHALL be saved as one change, with one Undo.

#### Scenario: Undo

- **WHEN** the owner presses Undo after saving three things
- **THEN** the three are gone, with whoever was added for them

### Requirement: Read again by the AI

With an AI set up, the owner SHALL have a sentence read by it on request. Its answer SHALL be checked like anything
else and shown the same way, never saved by itself.

#### Scenario: An answer that makes no sense

- **WHEN** the model answers something that is not items
- **THEN** the answer is an error in words, and what the rules read stays

### Requirement: Without a network

What is written in the one field while the server does not answer SHALL wait on the device, unless the owner keeps no
copy there, and SHALL be sent when the server answers again, once, with the day it was written. What cannot be told SHALL
be shown on Today for the owner to say. What waits SHALL be shown there and SHALL be possible to take out.

#### Scenario: On a train

- **WHEN** "Saw Marta yesterday" is written on Friday without a network, and the network is back on Sunday
- **THEN** a moment of Thursday is kept, and the app says so

#### Scenario: The answer was lost

- **WHEN** the server saved a sentence and its answer did not arrive
- **THEN** it is sent again, and is there once

#### Scenario: Who

- **WHEN** a sentence that waited names two people it could be about
- **THEN** it is on Today, and is kept once the owner chooses
