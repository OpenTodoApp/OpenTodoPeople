# memory Specification

## Purpose
What changed in people's lives, the photos of what happened, and finding both again.

## Requirements

### Requirement: Someone's life

The owner SHALL write what changed in someone's life: a move, work, studies, love, a child, a loss or a milestone. Its
day MAY be only a year, or a year and a month. It SHALL not count as being in touch. It SHALL show on the page of
everyone in it, the last first, and under their name when Today proposes to say hello, for four months.

#### Scenario: Only the year

- **WHEN** the owner writes that someone moved in 2019
- **THEN** their page says 2019, and does not invent a day

#### Scenario: Not a contact

- **WHEN** a new job is written with the day of today
- **THEN** the day they were last in touch does not change

#### Scenario: Half a day

- **WHEN** a call is sent with only a year
- **THEN** the answer is 400

### Requirement: Photos of a moment

A moment SHALL hold up to twenty photos. The server SHALL draw each one again in two sizes, upright and without its
metadata, so that where it was taken is not kept. A photo SHALL be read only by who may read its moment. Adding and
removing one SHALL have its Undo, and erasing someone for good SHALL erase the photos of the moments that go with them.

#### Scenario: Where it was taken

- **WHEN** a photo with a position in its metadata is sent
- **THEN** what is kept and served has none

#### Scenario: A photo of a private moment

- **WHEN** a token asks for it by its name
- **THEN** the answer is 404

#### Scenario: On the public demo

- **WHEN** a visitor sends a photo
- **THEN** it is refused, and the page does not offer it

### Requirement: The diary

The app SHALL show every moment by month, the last first, all of them, only those with photos as an album, or only what
changed in people's lives, of one year or of all.

#### Scenario: One year

- **WHEN** the owner chooses 2024 and Photos
- **THEN** only the photos of 2024 are shown

#### Scenario: Nothing yet

- **WHEN** there is no photo
- **THEN** the page says so in one line

### Requirement: In other years

Today SHALL show at most two moments of these days, three before and three after, in other years. It SHALL never show a
loss, nor anyone who died, is archived or is not to be proposed any more. The owner SHALL be able to turn it off.

#### Scenario: A year ago

- **WHEN** there is a moment of 366 days ago
- **THEN** Today shows it last, with its photo

#### Scenario: Someone who died

- **WHEN** a moment of a year ago was with someone who has died
- **THEN** it is not shown
