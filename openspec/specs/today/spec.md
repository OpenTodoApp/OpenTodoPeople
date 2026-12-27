# today Specification

## Purpose
What the day has to say about one's people, short and with an end.

## Requirements

### Requirement: A few hellos

Today SHALL propose as many people as the owner chose, 3 at first and none allowed, among those whose rhythm has come
round, each with when they last spoke and what to ask next. The choice SHALL be made once a day and SHALL not grow
with those not greeted. People just imported SHALL not all come at once. One more SHALL be proposed only when asked.

#### Scenario: Nobody greeted

- **WHEN** the owner greeted nobody yesterday
- **THEN** today there are as many as chosen, not more

#### Scenario: Two hundred people imported

- **WHEN** two hundred people with a rhythm come in on one day
- **THEN** the day proposes as many as chosen, and they are spread over the days after

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`

### Requirement: Not now

The owner SHALL put someone off for some days, until a day, or until they say so, without a reason and without a trace
on the page of Today.

#### Scenario: Until they say so

- **WHEN** the owner chooses never to be proposed someone
- **THEN** they are not, and the rest of their page works as before

### Requirement: The rest of the day

Today SHALL show appointments of the day with people the owner knows, and under each what is open with them, the dates coming up, the owner's promises whose
day is near, appointments that ended and wait for a yes, and what happened around this day in other years. A part with nothing SHALL not show. Then it SHALL say
that this is all.

#### Scenario: A quiet day

- **WHEN** there is nothing to say
- **THEN** the page says so in one line, and proposes nothing else

#### Scenario: Someone the owner waits for

- **WHEN** there is an appointment with Yusuf today, and a task waits for him
- **THEN** the task is under the appointment, and touching it opens the page to talk with him

### Requirement: No judgement

No page SHALL show a score, a streak, a rank, a count of days late, the word overdue or a warning colour for time that
passed.

#### Scenario: A long silence

- **WHEN** someone was last heard from two years ago
- **THEN** the page says when, in the same colour as for last week
