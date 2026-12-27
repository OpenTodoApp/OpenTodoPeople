# shell Specification

## Purpose
The frame around every page, on a phone and on a computer.

## Requirements

### Requirement: Everything is close

From 1024 px the app SHALL have a sidebar with every place; on a phone a bar at the foot with the most used and, in
its middle, the button that writes something down, and a menu with the rest. Every place SHALL have its own address
and a shortcut.

#### Scenario: Reload

- **WHEN** someone reloads `/people/12`
- **THEN** the same page opens

#### Scenario: Back

- **WHEN** someone goes from People to a page and back
- **THEN** the list is where they left it

### Requirement: Search from anywhere

One search SHALL look in people, moments and notes at once, with words and with filters such as `circle:friends
quiet:3m`, written the same in the app, the API, MCP and `otpe`.

#### Scenario: Accents and case

- **WHEN** someone looks for "cafe"
- **THEN** a moment at a café is found

#### Scenario: Signed out

- **WHEN** someone signed out searches
- **THEN** the answer is 401

### Requirement: Offline

The device SHALL keep a copy of the people to read without a network, unless turned off there. The app SHALL say when
it shows the copy, and SHALL refuse changes in words, but for what is written in the one field (capture, "Without a network"). Signing out, or a
sign-in that ended, SHALL delete the copy.

#### Scenario: In a tunnel

- **WHEN** someone opens the app without a network
- **THEN** their people are there, with a line that says from when

#### Scenario: Signed out

- **WHEN** the owner signs out
- **THEN** nothing of the copy is left on the device, nor of what waited to be sent

### Requirement: An app on the phone

The app SHALL install from the browser on a phone, open without the browser's bars, take text shared from other apps
on Android, and have a shortcut to write something down.

#### Scenario: Shared text

- **WHEN** a text is shared to People
- **THEN** the one field opens with it

### Requirement: A new version is ready

When the server has a newer version, the open app SHALL offer to reload, and SHALL not reload by itself.

#### Scenario: In the middle of a sentence

- **WHEN** a new version comes while someone writes
- **THEN** nothing they wrote is lost
