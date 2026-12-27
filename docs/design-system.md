# Design system

People looks like OpenTodo because it uses OpenTodo's design system: its tokens, its type and its way of choosing a
design. The rules are OpenTodo's [design system](https://github.com/OpenTodoApp/OpenTodo/blob/main/docs/design-system.md);
this page says what People has of it.

## Tokens

`web/src/index.css` holds OpenTodo's `--ot-*` values (OKLCH, light and dark) and maps them to the same utilities.
Choose a token by meaning: `bg-canvas` for the window, `bg-sidebar` for the sidebar's column, `bg-surface` for content, `bg-sunken` for wells,
`bg-hover` and `bg-selected` for state; `text-strong`, `text-default`, `text-muted`, `text-faint` to make text quieter
one step at a time; `border-default`, `border-soft`, `border-input`; `bg-accent` only for the one action, links and
focus. A person or a circle takes a palette hue with `data-hue` and `bg-hue-soft text-hue`. Type steps are `text-hint`,
`text-meta`, `text-body`, `text-prose`, `text-h3`, `text-title`, `text-h2`, `text-h1`, `text-display`.

`npm test` fails on a raw colour or a palette class in a screen, and when the two dark blocks differ.

### Themes

A person's theme is one of OpenTodo's documents (`web/src/theme/builtin/`, or their own), turned into the same `--ot-*`
tokens by OpenTodo's own code (`web/src/theme/kit/`). `web/public/appearance.js` puts them on the page's root before the
first paint and is the only place that does; `web/src/theme/appearance.ts` decides which. So a screen that uses tokens
is right in every theme, and one that needs a new colour takes a token OpenTodo has. Take OpenTodo's latest themes and
code with `node scripts/sync-themes.mjs ../OpenTodo`; nothing it writes is edited by hand.

## Primitives

`web/src/ui`: `Button` (primary, secondary, ghost, link, danger; sm, md, lg), `Field`, `Chip`, `Kbd`, `Problem`,
`Notice` (one line of status: info, success, warning, danger), `SaveBar` with `useDraft`,
`ui-range` (a slider in the hue around it; `--fill` is how much of it is full), `useModal`,
`Markdown` (the light Markdown a model writes, with `plainText` and `markdownSource`), `copyText`,
`Sheet` (the content of a page beside the sidebar), `Tips` (below),
`Icon` (a Lucide subset, ISC, in `icons.ts`; copy more from OpenTodo's `web/src/ui/icons/lucide.ts`).

Every scroller has the same thin scrollbar without a track (`index.css`, base layer), a little stronger while the pointer
or the focus is inside; a screen never styles its own. The strip of icons shows none.

`Tips` is mounted once, in `main.tsx`: a button or link that is only an icon shows its `aria-label` there, and its
`aria-keyshortcuts`, with nothing to add. `data-tip` says more than the name, or gives a tip to what is not a control.
The browser's `title` is not used; `npm test` fails on it and on an icon button without a name.

## The screens

Chosen on 2026-12-27 while People was made, from OpenTodo's and Read's; the maintainer has not gone through each yet.

**The frame** is OpenTodo's: a 15rem sidebar from 1024 px with the logo and name, one button to write something down, the places
(Today, People, Orbit, Promises, Places, Search), circles, tidy and the account, with the brand line at the foot. On a phone
a bar at the foot with four places and, in its middle, the button that writes; the rest is in the menu (`web/src/app/Shell.tsx`,
`Menu.tsx`). Every page is a `Page`: a title with its question mark, then content, on one column edge.

**Today** begins and ends: the one field, then only the parts that have something to say, then a line that says that is all. A
person to say hello to is a face, a name, one line with the reason, and two actions. It counts nothing.

**The one field** (`Capture.tsx`) shows what it understood under the text while you write, as rows that can be corrected in
place. Nothing is saved before Return, and what was saved says so with an Undo. It is the same on Today, on someone's page
and in the dialog of `+`.

**Someone's page** is one column on a phone and two from 1024 px: who they are and what is good to know on the left, what
happened on the right. The parts and their order are the person's (`Settings › Someone's page`). An empty part is a quiet
`+` beside its name, not a box that asks to be filled.

**Orbit** is a picture made of buttons: rings are rhythms, the distance from a ring is time. Faces keep their angle, so the
picture becomes familiar. Beside it a list says the same, which is how a keyboard or a screen reader goes through it. Nothing
turns by itself; with reduced motion nothing moves.

**Colours of people and circles** are palette hues (`data-hue`). A face is always round (`Avatar`, `Face`): a photo, or initials
on a hue that comes from the name and stays the same everywhere.

**Never:** red for time passed, a number of days late, a score, a streak, a badge that counts people, the word "overdue".
Danger's colour is for erasing for good. What is private has a small lock, with its name for screen readers.

That the server has a newer version is said by one notice at the foot of the window (`web/src/update/`), as OpenTodo's. What must
not be covered, or would be lost by a reload, carries `data-holds-notice`, and the notice waits.

## Help

As OpenTodo's: a screen does not explain itself with lines of text, it has one question mark right after its title
(`HelpLink`, `web/src/help`), which opens a page of the guide in a panel at the right, the whole screen on a phone, over
what the person was doing. One per screen or dialog, and one per settings section. The pages are `docs/guide/*.md`
(`docs/guide/README.md` says how to write one), also on the website. A screen that is empty until the person makes the
first thing may say what the thing is.

## Settings

As OpenTodo's (its `SettingsView`, `SettingsSection` and `SettingRow`): a page per section at `/settings/<section>`,
beside the app's sidebar, with the list of sections as a pane from 1024 px and their home at `/settings`. What an action did (`onNote`) shows for six seconds at the foot of the window and
goes with its section. Sections are flat with their rows between hairlines. A setting that applies at
once is a `Switch`; a choice in a form is a `Select` or an input in a row. Fields that belong together keep a draft
(`useDraft`) and save from the `SaveBar`, which shows only while something changed. A saved secret is never shown: its
field says it is saved, typing replaces it, a button removes it. Something that can be checked (a model, an address) has
a button beside it that tries the values on screen and answers in a `Notice` right there, not after a reload. One file
per section in `web/src/settings/`. A section starts from what it gives the person, then asks: Connected apps shows what is connected, then what else can be,
and connecting one takes the page until its steps are done.

## Workbench

`make storybook` opens it on http://localhost:6006: foundations, primitives and proposals, light, dark or side by side,
with an accessibility panel. It is never part of the app.

## Proposing a design

A new screen, or a new layout for one, is drawn first in `web/src/proposals/<change>.stories.tsx`, titled
`Proposals/<change>`, one story per alternative, with the primitives and fixture data. `make proposal-shots
NAME=<change>` writes each at 1280 and 390 px, light and dark, to `shots/proposals/<change>/`. The maintainer chooses;
then it is built, and the proposal file goes when the change is archived.

## Gates

CI checks every story that is not a proposal, as OpenTodo does:

- **Accessibility.** axe-core on every story, light and dark; a serious or critical violation fails. The tags and
  impacts, shared with the workbench's panel, are in `web/.storybook/a11y-rules.json`.
- **Visual regression.** Every story at 1280 and 390 px, light and dark, compared with its baseline in
  `web/src/ui/__screenshots__`. Baselines are made only in the pinned Playwright image (`.playwright-version`), because
  fonts render differently elsewhere: `make ui-baselines` rewrites them after a wanted change, and the failing job's
  `ui-check-report` artifact carries the new images too.
- **Tokens.** `web/src/ui/tokens.test.ts` refuses raw colours and palette classes outside `index.css`.

`make ui-check` runs the first two locally (Docker).
