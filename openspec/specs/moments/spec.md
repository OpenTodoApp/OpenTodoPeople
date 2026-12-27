# moments Specification

## Purpose
What happened with people, and what to remember, ask, give or do.

## Requirements

### Requirement: A moment is something that happened

A moment SHALL have a day, one or more people, a kind (met, call, video, message, email, letter, gift, other, or one
of the owner's), and may have a time, a place and words. It SHALL count as being in touch, unless its kind says
otherwise. It SHALL show on the page of everyone in it.

#### Scenario: One tap

- **WHEN** the owner presses "I did" on Today
- **THEN** a moment of today is written with that person, and they are not proposed again until their rhythm comes round

#### Scenario: Nobody in it

- **WHEN** a moment is sent without anyone
- **THEN** the answer is 400

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Notes are of four kinds

A note about someone SHALL be something to remember, something for next time, a promise (of the owner's or theirs,
with or without a day) or a gift idea. Those for next time, promises and gifts SHALL be ticked when done, and what was
done SHALL stay to be found.

#### Scenario: Said

- **WHEN** the owner ticks a thing for next time
- **THEN** it leaves the list and Undo brings it back

#### Scenario: A promise whose day passed

- **WHEN** the day of a promise is yesterday
- **THEN** it says what day it was for, and nothing is red or called late

### Requirement: Every change can be undone

Every change, by the owner, a token, an agent, a phone or a link, SHALL be in the history for 30 days with who made
it, and SHALL be undone on request. Undoing SHALL never lose what was changed after. Its answer SHALL give the number
that undoes it.

#### Scenario: Removed by mistake

- **WHEN** the owner removes someone and presses Undo
- **THEN** they are back with their moments, notes, dates and photo

#### Scenario: Changed since

- **WHEN** a later change touched the same field
- **THEN** the undo is refused, and says that it changed since

#### Scenario: A token undoes what is private

- **WHEN** a token asks to undo a change that touches someone private
- **THEN** the answer is 404
