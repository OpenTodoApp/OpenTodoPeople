# OpenTodo People: the plan

27 December 2026

**The people who matter, remembered.**

A personal CRM for one person, on their own server: who you know, what you talked about, what you promised, and a gentle word
when it has been a while. Part of the OpenTodo family, beside OpenTodo, OpenTodo Read and OpenTodo Family.

## 1. What we learned first

Before the plan we looked at Monica, Dex, Mesh (formerly Clay), folk, Covve, Nametag and the newer self-hosted ones, and at what
people say of them.

| What we found | What it means here |
| --- | --- |
| People stop because of the typing. Every account of quitting a personal CRM names it | One field for anything, one tap for "we spoke", and the calendar proposes what to write down |
| The commercial ones read your email, messages and LinkedIn to avoid that typing | We do not. Your calendar and your OpenTodo already say whom you met, and they are yours |
| Monica's most wanted requests are CardDAV and CalDAV, contact import, a graph of relationships, dark mode, "me" | CardDAV on the first day, both ways; the orbit; every OpenTodo theme |
| Self-hosted ones ask for PHP, MariaDB, Redis, queues | One container, one file, nothing required |
| Sales words (pipeline, leads, score) and red "overdue" lists make friends feel like chores | No pipeline, no score, no streak, no red. Today has an end |
| Research on friendship finds layers of about 5, 15, 50 and 150 people, each with its own rhythm of contact | Circles with a rhythm, which the person changes or turns off |

Sources: [Dunbar's layers in phone data](https://arxiv.org/abs/1604.02400), [Monica's most wanted issues](https://github.com/monicahq/monica/issues?q=is%3Aissue+sort%3Areactions-%2B1-desc),
[a prototype that stopped at the typing](https://ellemorrill.substack.com/p/prototyping-a-personal-crm-lessons-learned-so-far),
[Dex against Monica, by Dex](https://getdex.com/blog/dex-vs-monica/).

## 2. Its place in the family

| App | Holds | Answers |
| --- | --- | --- |
| OpenTodo | tasks, notes, calendar | What do I do? |
| OpenTodo Family | the home's chores, meals, lists | What does the home need? |
| OpenTodo Read | what you follow and keep | What do I read? |
| **OpenTodo People** | who you know and what you share with them | **Who do I think of?** |

People runs on its own, as Read does, and is better with the others. It does not copy tasks: what must be done is a task in
OpenTodo, and People only knows whom it is about. It is **one server, one person**: what you write about others is the most
private thing you have, so there are no other accounts, no sharing and no roles.

## 3. Principles

1. **It remembers, it does not judge.** No score, no streak, no red, no "overdue". "Last spoke in March, on the phone" is enough.
2. **It ends.** Today proposes a few people and then says that is all.
3. **Less typing every time.** What the calendar or OpenTodo knows is proposed, and one tap keeps it.
4. **These are other people's lives.** Something can be kept from AI and from every token. Deleting for good is for good.
5. **You can always go back.** Every change, by you, a script or an agent, is in the history with its Undo.
6. **Useful without AI.** With one of your choice (a local one counts), it prepares, answers and drafts. It never sends.
7. **Yours to take away.** vCard, CSV and JSON out; CardDAV for every phone.

## 4. Features

### Today
Whom to say hello to (a few, chosen by rhythm, with what you last spoke of), the dates coming up, what you promised, today's
appointments with the people in them, and "Did you see Marta yesterday?" from the calendar. Not now: a week, a month, or never.

### One field for anything
"Coffee with Marta yesterday, she is moving to Lisbon; remind me to send her the book on Friday" becomes a moment and a promise.
Read by rules on the server, in English and Italian, and by your AI if you ask. Always shown before it is saved.

### People
Name, pronouns if they told you, photo, ways to reach them, work, place and local time, how you met and through whom, what to
remember, dates, moments, promises both ways, what to talk about next time, gifts, ties to other people, and your own fields.
Someone who died keeps their page: no more reminders to call, and their dates if you want them.

### When you talk
What you wait for from someone, what to talk about and what is yours to do, on one page to tick while you talk: your notes and
your OpenTodo's tasks together, by their name as a label. It is under their appointments in Today, and can be a word before you
meet.

### Circles
Groups with a colour and a rhythm: every week, month, season, year, or none. A person can have their own.

### Orbit
Everyone around you at once: the closer the rhythm the closer the ring, and faces drift out a little as time passes. Lines say who knows whom.

### Places
Who lives where, by city, with their local time: whom to see when you travel. No map from a third party.

### Search
Words over everything, and filters written as text: `circle:friends`, `place:lisbon`, `quiet:3m`, `met:2024`, `has:birthday`.

### Tidy
Duplicates found and merged, with Undo. The history of every change. Custom fields, custom kinds of moment, the order and the
choice of what a person's page shows, themes.

### In and out
vCard, Google, Outlook and LinkedIn CSV, any CSV, Monica's export. Export to vCard, CSV and JSON. A calendar address with
everyone's dates. **CardDAV**: the phone's own Contacts app reads and writes People; and an address book you have elsewhere
(iCloud, Nextcloud, Fastmail) can be read from, only adding, and only whom you choose. **CalDAV**: the calendars you choose in an
account are read, and a meeting planned with someone goes into one of them, inviting nobody.

### For agents and scripts
REST with an OpenAPI description, the `otpe` command, an MCP server, skills for agents, signed webhooks. Tokens that read only.

## 5. With OpenTodo

| | From People | From OpenTodo |
| --- | --- | --- |
| **Promises** | "Send Marta the book" is a task, due when you said, with a link back | Done there is kept here |
| **Hello** | The people of Today can be tasks | Ticking "Say hello to Marta" writes down that you did |
| **Dates** | A task some days before a birthday, to think of a present; or the calendar address in OpenTodo's calendar | |
| **Calendar** | | Appointments show who is in them, with what to remember; once past, one tap keeps the moment |
| **Tasks** | | A completed "Call Marta" is proposed as a moment |
| **Open tasks** | Ticked here, done there | Those about someone are on their page, by a label or the title; nobody needs an account |

Each is a choice, all in Settings › OpenTodo, and everything that comes from there is proposed, never written by itself, except
what People itself had sent.

**With OpenTodo Read:** what someone cares about ("jazz, sailing") finds articles you kept: something to send, or to talk about.

**With OpenTodo Family, later:** the dates of the home belong to the home. A birthday could be offered from one to the other.

## 6. Decisions

| Subject | Decision |
| --- | --- |
| Base | OpenTodo Read's code: Go, SQLite, React; one container. Its sign-in, OpenID Connect, tokens, outbound guard, backups, push, themes and MCP server are the family's |
| Names | `opentodopeople`, `otpe`, `OTPE_`, tokens `otpe_…`. Not `otp`: it reads as one-time password |
| Languages | Code and documentation in English; app in English and Italian |
| Licence | AGPL-3.0, no paid tier |
| Phone | An installable web app made for the phone first. Native apps after, as Read and Family did |

## 7. Not now, and never

**Later:** native apps, a browser extension, the home's dates with Family, photos of moments, finding people by meaning.

**Never:** reading your messages or email, looking people up on the web, guessing gender or pronouns, scores, streaks,
rankings, sending anything to anyone in your name, telemetry.
