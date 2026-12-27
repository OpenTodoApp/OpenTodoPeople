# themes Specification

## Purpose
How the app looks: OpenTodo's themes, the same documents.

## Requirements

### Requirement: Choosing a theme

The owner SHALL choose light, dark, the device's, or a theme for each, and an accent, the same on all their devices.
It SHALL be on the page before the first thing is drawn.

#### Scenario: By night

- **WHEN** the device turns dark and the theme follows it
- **THEN** the page turns to the theme of the night without a reload

### Requirement: Themes made elsewhere

A theme of OpenTodo SHALL be added from a file, a text or a link, seen before it is added, and checked: colours,
corners and a typeface only.

#### Scenario: A theme that loads something

- **WHEN** a document has a key that is not a theme's
- **THEN** the answer is 400 and says which

#### Scenario: Signed out

- **WHEN** someone signed out asks
- **THEN** the answer is 401 `signed_out`
