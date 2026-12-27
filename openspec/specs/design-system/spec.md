# design-system Specification

## Purpose
The look every page shares, which is that of OpenTodo: tokens, primitives and their checks.

## Requirements

### Requirement: Tokens

Every colour, size and radius of a page SHALL be a token, right in light, in dark and in every theme.

#### Scenario: A raw colour

- **WHEN** a page uses a raw colour
- **THEN** the web checks fail and name the file

### Requirement: Workbench

Every primitive SHALL have a story in the workbench, checked for accessibility in light and dark and compared with its
pictures at 390 and 1280 px.

#### Scenario: A contrast too low

- **WHEN** a primitive's text is too faint
- **THEN** the check fails and names the story

### Requirement: Zoom only when it is wanted

No field SHALL be small enough for a phone to enlarge the page when it is touched. The owner SHALL choose whether two
fingers enlarge the page.

#### Scenario: A field on an iPhone

- **WHEN** someone touches a field
- **THEN** the page stays as large as it was

### Requirement: Names for everything

Every button and link that is only an icon SHALL have a name for screen readers, which SHALL show beside it when
pointed at.

#### Scenario: An icon alone

- **WHEN** a button has only an icon and no name
- **THEN** the web checks fail
