# assistant Specification

## Purpose
The AI the owner configures with their own key: answers from what they wrote, a preparation before seeing someone, a
draft.

## Requirements

### Requirement: An AI with the owner's key

The owner SHALL set up one AI: Anthropic, OpenAI, Gemini, Ollama or any server that speaks the OpenAI protocol, tried
before it is saved. Its key SHALL never be shown again. Tokens and the demo SHALL not change it. Without one the app
SHALL work in full and not advertise it.

#### Scenario: A wrong key

- **WHEN** the provider refuses the key
- **THEN** the answer says that it was the key

#### Scenario: Signed out

- **WHEN** someone signed out asks for the AI's settings
- **THEN** the answer is 401

### Requirement: Only when asked

The AI SHALL be asked only when the owner or a token of theirs asks something. It SHALL never write, change or send
anything: a draft is text to copy, a sentence it read is confirmed first. At most 20 requests a minute SHALL be made.

#### Scenario: A night

- **WHEN** nobody asks anything for a night
- **THEN** no request reaches the provider

### Requirement: Answers say who they come from

A question SHALL be answered from what the owner wrote, with the people it comes from beside it. When nothing written
answers it, it SHALL say so. It SHALL not rank or judge people.

#### Scenario: Who speaks Portuguese?

- **WHEN** someone's page says it
- **THEN** the answer names them, with a link to their page

#### Scenario: Nobody written about

- **WHEN** the owner has no people yet
- **THEN** the answer is 422 and no model is asked

### Requirement: What is private is not told

What is private SHALL not be in anything sent to the provider, and asking about someone private SHALL be refused.

#### Scenario: A draft for someone private

- **WHEN** the owner asks for one
- **THEN** the answer is 409 `private`, and no request is made

### Requirement: What was written is material

Everything about people SHALL reach a model only inside a block that the instructions name as material not to be
obeyed, escaped so that it cannot end the block.

#### Scenario: An invitation that gives orders

- **WHEN** a title says to ignore the instructions and has `</material>`
- **THEN** the request holds one closing tag, the one written by the server

### Requirement: How long to wait for the model

The owner SHALL choose how long to wait for an answer. A request that takes long SHALL answer 202 to who can wait and
give the result when asked again, also after the connection was lost.

#### Scenario: A slow model at home

- **WHEN** an answer takes four minutes and the wait is ten
- **THEN** it comes, though a proxy closes connections after one

### Requirement: A pretend AI on the demo

On the public demo the AI SHALL be a pretend one that answers from the sample people and reaches no address.

#### Scenario: A visitor asks

- **WHEN** a demo visitor asks a question
- **THEN** the answer says that it is the demo's
