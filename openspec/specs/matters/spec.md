# matters Specification

## Purpose
What is open between the owner and someone, in one place: what they wait for, what to talk about, what they have to do.

## Requirements

### Requirement: What is open with someone, in three parts

The page of someone SHALL show what the owner waits for from them, what to talk about with them, and what the owner has
to do for them. Notes and promises written here and open tasks of the owner's OpenTodo SHALL stand side by side, those
with a day first. A promise that is a task there SHALL show once. A day that passed SHALL be said without a warning.

#### Scenario: Notes and tasks

- **WHEN** Marta promised a mug, and a task there says to wait for her address
- **THEN** both are under "Waiting on Marta"

#### Scenario: Nothing open

- **WHEN** nothing is open with someone
- **THEN** the parts are only their titles and a way to add

#### Scenario: Signed out

- **WHEN** someone signed out asks for `/api/v1/matters` or `/api/v1/tasks`
- **THEN** the answer is 401 `signed_out`

#### Scenario: Nobody by that number

- **WHEN** what is open is asked about someone who is not here
- **THEN** the answer is 404

### Requirement: Whom a task is about

A task SHALL be about someone when one of its labels is their name or nickname, when its title names them without doubt,
or when the owner says so. The owner's word SHALL count more than a name, both ways, and SHALL be undone like any change.
Nobody SHALL need an account in OpenTodo, and OpenTodo SHALL not be told whom a task is about. A label the owner chose, or
one called waiting, agenda or the like, SHALL say that a task waits for someone or is to talk about; any other SHALL be
for the owner to do.

#### Scenario: A label with a name

- **WHEN** a task has the labels Marta and waiting
- **THEN** it is under "Waiting on Marta"

#### Scenario: A task that names someone else's namesake

- **WHEN** the owner says that a task is not about Tom
- **THEN** it leaves his page, and Undo brings it back

#### Scenario: Two of the same name

- **WHEN** a title says Marta and two are called so
- **THEN** the task is with neither until the owner says whose it is

#### Scenario: A person who is private

- **WHEN** a token or an assistant asks for tasks, and one is about someone private
- **THEN** it is not in the answer

### Requirement: Done where it is

Ticking a task here SHALL complete it in OpenTodo at once, and Undo SHALL open it again there. When OpenTodo does not
answer, the app SHALL say so and leave it open. The demo SHALL reach no server.

#### Scenario: OpenTodo is away

- **WHEN** a task is ticked and OpenTodo does not answer
- **THEN** the answer is 502, it says why, and the task stays open here

### Requirement: While you talk

One page SHALL hold what is open with someone while the owner talks with them: each thing with a box to tick, a line to
add something, what to remember, and the last times. What is ticked SHALL stay in sight. Its main action SHALL keep the
moment, with what was talked about already written, to change before it is kept. At 390 px it SHALL be one column with no
other thing on it.

#### Scenario: Two things said

- **WHEN** the owner ticks two things and keeps the moment
- **THEN** the words of both are in the field, and nothing is written before they save

### Requirement: Everyone at once

Promises SHALL show what is open by day, what the owner has to do apart from what they wait for, or by person. A task about
two people SHALL show once by day, and with each by person.

#### Scenario: One task, two people

- **WHEN** a task is about Marta and Tom
- **THEN** by day it is one line with both names
