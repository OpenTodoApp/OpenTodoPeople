# people Specification

## Purpose
Everyone someone cares about, and a page for each: who they are, how to reach them, circles, ties, dates and fields of
one's own.

## Requirements

### Requirement: Someone has a page

A person SHALL have a name, and may have other names, pronouns, a photo, ways to reach them, work, a place and time
zone, how they met and since when, interests, a few words, circles, a rhythm, dates, ties and fields of the owner's
own. Only the name SHALL be needed. The app SHALL never guess a gender or pronouns.

#### Scenario: Only a name

- **WHEN** the owner adds Anna with nothing else
- **THEN** Anna has a page, and no empty field asks to be filled

#### Scenario: No name

- **WHEN** a request adds someone without a name
- **THEN** the answer is 400 and says what is missing

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Circles have a rhythm

The owner SHALL group people in circles with a name, a colour and a rhythm in days, or none. Someone in several SHALL
follow the most frequent; a rhythm of their own SHALL win; none SHALL mean that they are never proposed. Removing a
circle SHALL leave its people.

#### Scenario: Two circles

- **WHEN** Tom is in one of 14 days and one of 90
- **THEN** his rhythm is 14 days

#### Scenario: Removed

- **WHEN** the owner removes a circle
- **THEN** its people stay, and Undo brings the circle back with them in it

### Requirement: Ties are on both pages

A tie SHALL say who someone is to someone else, in a word each way, and SHALL show on both pages. Those who introduced
someone SHALL be a tie too. Ties that follow from others, such as a sister's mother, SHALL be proposed with why, and written
only when the owner adds them.

#### Scenario: Parent and child

- **WHEN** Anna is written as Luca's mother
- **THEN** Luca is on Anna's page as her child

#### Scenario: A tie that follows

- **WHEN** Luca is Anna's child and Sara is Luca's sister
- **THEN** Anna's page proposes Sara as her child, through Luca

### Requirement: The archive and those who died

Someone archived SHALL keep their page and be proposed for nothing. For someone who died the owner SHALL write the
day: they SHALL not be proposed, promises to them SHALL stay, and their dates SHALL be told gently or not at all, as
the owner chose.

#### Scenario: A birthday after

- **WHEN** it is the birthday of someone who died
- **THEN** Today remembers them without an age and without a button to call

### Requirement: Photos are small and say nothing else

A photo SHALL be cut to a square, made small and drawn again without the data its file carried. Files that are not a
picture SHALL be refused.

#### Scenario: A photo from a phone

- **WHEN** a photo with a place in its data is added
- **THEN** what is stored has no such data

#### Scenario: Not a picture

- **WHEN** a file that is not a picture is sent
- **THEN** the answer is 400 and the photo stays as it was

### Requirement: Orbit and Places show the same people another way

Orbit SHALL draw everyone with a rhythm around the owner: the ring by the rhythm, the distance from it by the time
since they last spoke, always at the same angle. Beside it a list SHALL say the same, for keyboards and screen
readers. A line SHALL join two on it who are tied, clearer when one of them is near, and named in words. Places SHALL group people by where they live, with their local time.

#### Scenario: A year without a word

- **WHEN** someone with a rhythm of 30 days was last seen a year ago
- **THEN** their face is outside its ring, and nothing is red

#### Scenario: Less motion

- **WHEN** the device asks for less motion
- **THEN** nothing in Orbit moves by itself

### Requirement: Thousands of people

The app SHALL stay quick with five thousand people: a list SHALL draw the first ones, and the rest as they are reached
or asked for. Going back to a list SHALL find it where it was left. The orbit SHALL draw as many on a ring as can be
told apart, those with a star and those heard last first, and SHALL say how many are only in the list.

#### Scenario: Back to the list

- **WHEN** the owner opens someone far down the list and goes back
- **THEN** the list is where they left it
