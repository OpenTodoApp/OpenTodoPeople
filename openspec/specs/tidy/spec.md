# tidy Specification

## Purpose
Finding who is there twice, and making one of two without losing a word.

## Requirements

### Requirement: Duplicates are proposed

The server SHALL list pairs of people with the same name, email address or phone number. The owner SHALL say that they
are two, and the pair SHALL not come back, or make them one.

#### Scenario: The same phone

- **WHEN** two people share a phone number written in two ways
- **THEN** they are proposed

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Merging loses nothing

Making one of two SHALL keep the moments, notes, dates, ties, ways to reach them, circles and fields of both; where
both say something different the first's SHALL win and the other's SHALL be kept at the end of the words about them.
It SHALL be one change with one Undo.

#### Scenario: Undone

- **WHEN** the owner undoes a merge
- **THEN** both people are as they were
