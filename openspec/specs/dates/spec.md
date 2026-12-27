# dates Specification

## Purpose
Birthdays, anniversaries and other days, and the calendar that tells them.

## Requirements

### Requirement: Dates come round

A date SHALL have a day and month, a year when known, a name and how many days before it is told, or never. The 29th
of February SHALL be told on the 28th in other years. An age SHALL be shown only when the year is known and the person
is alive.

#### Scenario: No year

- **WHEN** a birthday is written as 12 April
- **THEN** it is told each year, without an age

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: A calendar of everybody's dates

The owner SHALL make an address that gives any calendar app the dates of the next year. The address SHALL hold a
secret; making another or stopping it SHALL end the old one. It SHALL hold names and dates only, and nobody private or
archived. Tokens SHALL neither make nor see it.

#### Scenario: Stopped

- **WHEN** the owner stops the calendar
- **THEN** its address answers 404

#### Scenario: Guessing

- **WHEN** someone tries many addresses
- **THEN** after 60 in a minute the answer is 429
