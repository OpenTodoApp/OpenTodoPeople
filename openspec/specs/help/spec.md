# help Specification

## Purpose
The guide to every feature, in two languages, beside what it explains.

## Requirements

### Requirement: Help beside a title

Each page and section of the settings SHALL have one question mark beside its title that opens its page of the guide
over what someone was doing. No page SHALL explain itself with lines of text instead.

#### Scenario: From Orbit

- **WHEN** someone presses the question mark
- **THEN** the page about Orbit opens beside it, in the app's language

### Requirement: The guide

The guide SHALL have a page for each feature, in English and Italian, in the repository, in the app and on the
website. A bold word SHALL be a word of the app.

#### Scenario: A page without its twin

- **WHEN** a page exists in one language only
- **THEN** the web checks fail
