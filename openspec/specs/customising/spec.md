# customising Specification

## Purpose
How the app works for its owner: a day's choices, what a page shows, and fields of their own.

## Requirements

### Requirement: Choices

The owner SHALL choose how many hellos a day, how many days before a date it is told, the hour of the notification,
how long before an appointment to be told what is open, whether Today recalls other years,
their time zone and language. Each SHALL apply on every device.

#### Scenario: A number out of range

- **WHEN** a request asks for 100 hellos a day
- **THEN** the answer is 400 and nothing changes

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Someone's page

The owner SHALL turn the parts of someone's page on and off and order them. What is hidden SHALL be kept.

#### Scenario: Hidden and back

- **WHEN** gift ideas are hidden, then shown again
- **THEN** those written before are there

### Requirement: Fields and kinds of one's own

The owner SHALL add fields of their own (words, a number, a date, yes or no, a link, one of some) and kinds of moment,
which SHALL be searched, exported and offered to agents like the others.

#### Scenario: Found by a field

- **WHEN** a field Eats has vegetarian for Anna
- **THEN** `eats:vegetarian` finds her
