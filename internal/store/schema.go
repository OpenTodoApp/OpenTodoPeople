package store

// migrations run in order, once each. Add after main's last one; never change one that is on main.
//
// Tables whose changes a person can undo have an id that is never used twice (AUTOINCREMENT) and are written only through
// a Change (journal.go).
var migrations = []string{
	`CREATE TABLE settings (name TEXT PRIMARY KEY, value BLOB NOT NULL) STRICT;
	 CREATE TABLE owner ( -- the person this server belongs to: one row, or none before the server is set up
	   one INTEGER NOT NULL UNIQUE DEFAULT 1 CHECK (one = 1),
	   id TEXT NOT NULL, -- tells this server's owner from another's, to a service both talk to
	   email TEXT NOT NULL COLLATE NOCASE,
	   name TEXT NOT NULL,
	   password TEXT NOT NULL, -- argon2id, encoded; empty on the demo, where nobody signs in with one
	   created_at INTEGER NOT NULL,
	   theme_mode TEXT NOT NULL DEFAULT 'system',
	   theme_light TEXT NOT NULL DEFAULT '',
	   theme_dark TEXT NOT NULL DEFAULT '',
	   theme_accent TEXT NOT NULL DEFAULT ''
	 ) STRICT;
	 CREATE TABLE themes (id TEXT PRIMARY KEY, doc TEXT NOT NULL, created_at INTEGER NOT NULL) STRICT;
	 CREATE TABLE sessions (
	   hash BLOB PRIMARY KEY, -- sha256 of the cookie's secret
	   device TEXT NOT NULL,
	   created_at INTEGER NOT NULL,
	   used_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE tokens ( -- for scripts, the CLI, agents and contacts apps: named, until removed
	   id TEXT PRIMARY KEY,
	   hash BLOB NOT NULL UNIQUE,
	   name TEXT NOT NULL,
	   created_at INTEGER NOT NULL,
	   used_at INTEGER NOT NULL DEFAULT 0,
	   app INTEGER NOT NULL DEFAULT 0,
	   read_only INTEGER NOT NULL DEFAULT 0
	 ) STRICT;
	 CREATE TABLE push_devices (
	   id TEXT PRIMARY KEY,
	   session BLOB NOT NULL UNIQUE REFERENCES sessions(hash) ON DELETE CASCADE,
	   name TEXT NOT NULL,
	   endpoint TEXT NOT NULL UNIQUE,
	   p256dh TEXT NOT NULL,
	   auth TEXT NOT NULL,
	   allowed_at INTEGER NOT NULL,
	   sent_at INTEGER NOT NULL DEFAULT 0,
	   problem TEXT NOT NULL DEFAULT ''
	 ) STRICT;

	 CREATE TABLE people (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   uid TEXT NOT NULL UNIQUE, -- the card's, for address books
	   name TEXT NOT NULL,
	   given TEXT NOT NULL DEFAULT '',
	   family TEXT NOT NULL DEFAULT '',
	   nickname TEXT NOT NULL DEFAULT '',
	   pronouns TEXT NOT NULL DEFAULT '', -- as they told; never guessed
	   work TEXT NOT NULL DEFAULT '',
	   role TEXT NOT NULL DEFAULT '',
	   place TEXT NOT NULL DEFAULT '',
	   timezone TEXT NOT NULL DEFAULT '',
	   about TEXT NOT NULL DEFAULT '',
	   how_met TEXT NOT NULL DEFAULT '',
	   met_on TEXT NOT NULL DEFAULT '', -- YYYY, YYYY-MM or YYYY-MM-DD
	   interests TEXT NOT NULL DEFAULT '[]', -- a JSON list of words
	   hue TEXT NOT NULL DEFAULT '',
	   photo TEXT NOT NULL DEFAULT '', -- the hash of a photo
	   starred INTEGER NOT NULL DEFAULT 0,
	   private INTEGER NOT NULL DEFAULT 0, -- kept from AI, tokens and address books: only in the app
	   archived INTEGER NOT NULL DEFAULT 0,
	   died_on TEXT NOT NULL DEFAULT '', -- a date as met_on, or 'yes' when the day is not known
	   rhythm INTEGER, -- days between two moments; NULL is their circles', 0 none
	   rest_until TEXT NOT NULL DEFAULT '', -- not proposed before this day
	   created_at INTEGER NOT NULL,
	   updated_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE photos (hash TEXT PRIMARY KEY, type TEXT NOT NULL, data BLOB NOT NULL, added_at INTEGER NOT NULL) STRICT;
	 CREATE TABLE ways ( -- how to reach someone
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   kind TEXT NOT NULL CHECK (kind IN ('email', 'phone', 'address', 'link', 'handle')),
	   label TEXT NOT NULL DEFAULT '', -- home, work, or for a handle the service: signal, telegram…
	   value TEXT NOT NULL,
	   position INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX ways_person ON ways(person_id);
	 CREATE TABLE circles (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	   hue TEXT NOT NULL DEFAULT 'slate',
	   rhythm INTEGER NOT NULL DEFAULT 0, -- days; 0 none
	   position INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE circle_people (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   circle_id INTEGER NOT NULL REFERENCES circles(id),
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   UNIQUE (circle_id, person_id)
	 ) STRICT;
	 CREATE INDEX circle_people_person ON circle_people(person_id);
	 CREATE TABLE fields ( -- the person's own
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	   kind TEXT NOT NULL CHECK (kind IN ('text', 'number', 'date', 'yesno', 'choice', 'link')),
	   options TEXT NOT NULL DEFAULT '[]',
	   position INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE field_values (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   field_id INTEGER NOT NULL REFERENCES fields(id),
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   value TEXT NOT NULL,
	   UNIQUE (field_id, person_id)
	 ) STRICT;
	 CREATE INDEX field_values_person ON field_values(person_id);
	 CREATE TABLE ties ( -- b is a's kind: their sister, their colleague
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   a INTEGER NOT NULL REFERENCES people(id),
	   b INTEGER NOT NULL REFERENCES people(id),
	   kind TEXT NOT NULL,
	   back TEXT NOT NULL, -- what a is to b
	   CHECK (a != b),
	   UNIQUE (a, b, kind)
	 ) STRICT;
	 CREATE INDEX ties_b ON ties(b);
	 CREATE TABLE dates (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   kind TEXT NOT NULL CHECK (kind IN ('birthday', 'anniversary', 'other')),
	   label TEXT NOT NULL DEFAULT '',
	   month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
	   day INTEGER NOT NULL CHECK (day BETWEEN 1 AND 31),
	   year INTEGER NOT NULL DEFAULT 0, -- 0 when not known
	   before INTEGER, -- how many days before to say so; NULL is the setting, -1 never
	   otd_year INTEGER NOT NULL DEFAULT 0 -- the last year a task was made of it in OpenTodo
	 ) STRICT;
	 CREATE INDEX dates_person ON dates(person_id);
	 CREATE TABLE moments ( -- they spoke, met, wrote
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   kind TEXT NOT NULL,
	   day TEXT NOT NULL,
	   time TEXT NOT NULL DEFAULT '',
	   text TEXT NOT NULL DEFAULT '',
	   place TEXT NOT NULL DEFAULT '',
	   private INTEGER NOT NULL DEFAULT 0,
	   origin TEXT NOT NULL DEFAULT '', -- calendar, opentodo, import; empty when written here
	   created_at INTEGER NOT NULL,
	   updated_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX moments_day ON moments(day);
	 CREATE TABLE moment_people (
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   moment_id INTEGER NOT NULL REFERENCES moments(id),
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   UNIQUE (moment_id, person_id)
	 ) STRICT;
	 CREATE INDEX moment_people_person ON moment_people(person_id);
	 CREATE TABLE notes ( -- one thing about someone: to remember, to speak of next time, a promise, a gift
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   kind TEXT NOT NULL CHECK (kind IN ('remember', 'next', 'promise', 'gift')),
	   text TEXT NOT NULL,
	   url TEXT NOT NULL DEFAULT '',
	   topic TEXT NOT NULL DEFAULT '', -- remember: food, family…; gift: the occasion
	   who TEXT NOT NULL DEFAULT 'me' CHECK (who IN ('me', 'them')), -- whose promise, who gives
	   day TEXT NOT NULL DEFAULT '', -- when a promise is due, when a gift was given
	   done_at INTEGER NOT NULL DEFAULT 0, -- kept, spoken of, given
	   private INTEGER NOT NULL DEFAULT 0,
	   task TEXT NOT NULL DEFAULT '', -- its task in OpenTodo
	   created_at INTEGER NOT NULL,
	   updated_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX notes_person ON notes(person_id);
	 CREATE INDEX notes_task ON notes(task) WHERE task != '';

	 CREATE TABLE changes ( -- the history, with what it takes to go back
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   at INTEGER NOT NULL,
	   by TEXT NOT NULL, -- '' the person in the app, or the name of a token, a phone, a link
	   what TEXT NOT NULL,
	   label TEXT NOT NULL DEFAULT '',
	   private INTEGER NOT NULL DEFAULT 0,
	   people TEXT NOT NULL DEFAULT '[]', -- the ids it touches
	   rows TEXT NOT NULL, -- JSON: each row before and after
	   undone INTEGER NOT NULL DEFAULT 0 -- the change that undid it
	 ) STRICT;
	 CREATE INDEX changes_at ON changes(at);

	 CREATE TABLE found ( -- what search reads
	   id INTEGER PRIMARY KEY,
	   kind TEXT NOT NULL, -- person, moment, note
	   ref INTEGER NOT NULL,
	   private INTEGER NOT NULL,
	   UNIQUE (kind, ref)
	 ) STRICT;
	 CREATE VIRTUAL TABLE found_fts USING fts5(title, body, content='', contentless_delete=1, tokenize='unicode61 remove_diacritics 2', prefix='2 3');

	 CREATE TABLE picks ( -- whom a day proposed
	   day TEXT NOT NULL,
	   person_id INTEGER NOT NULL,
	   state TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'done', 'later')),
	   task TEXT NOT NULL DEFAULT '',
	   position INTEGER NOT NULL,
	   PRIMARY KEY (day, person_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX picks_task ON picks(task) WHERE task != '';
	 CREATE TABLE calendars (
	   id TEXT PRIMARY KEY,
	   name TEXT NOT NULL,
	   checked_at INTEGER NOT NULL DEFAULT 0,
	   problem TEXT NOT NULL DEFAULT ''
	 ) STRICT;
	 CREATE TABLE events ( -- from a calendar or OpenTodo, copied for a while; never a moment until the person says so
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   source TEXT NOT NULL, -- a calendar's id, 'opentodo' or 'task'
	   uid TEXT NOT NULL,
	   day TEXT NOT NULL,
	   time TEXT NOT NULL DEFAULT '',
	   title TEXT NOT NULL,
	   place TEXT NOT NULL DEFAULT '',
	   emails TEXT NOT NULL DEFAULT '[]',
	   state TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'kept', 'no')),
	   seen INTEGER NOT NULL,
	   UNIQUE (source, uid, day)
	 ) STRICT;
	 CREATE INDEX events_day ON events(day);
	 CREATE TABLE books ( -- address books elsewhere, read from
	   id TEXT PRIMARY KEY,
	   name TEXT NOT NULL,
	   url TEXT NOT NULL,
	   login TEXT NOT NULL,
	   checked_at INTEGER NOT NULL DEFAULT 0,
	   problem TEXT NOT NULL DEFAULT '',
	   cards TEXT NOT NULL DEFAULT '{}' -- each card's address and version
	 ) STRICT;
	 CREATE TABLE hooks (
	   id TEXT PRIMARY KEY,
	   url TEXT NOT NULL,
	   created_at INTEGER NOT NULL,
	   last_change INTEGER NOT NULL, -- the last change told
	   told_at INTEGER NOT NULL DEFAULT 0,
	   failures INTEGER NOT NULL DEFAULT 0,
	   problem TEXT NOT NULL DEFAULT ''
	 ) STRICT;
	 CREATE TABLE used ( -- what the AI cost, by month
	   month TEXT NOT NULL, model TEXT NOT NULL, requests INTEGER NOT NULL, tokens_in INTEGER NOT NULL, tokens_out INTEGER NOT NULL,
	   PRIMARY KEY (month, model)
	 ) STRICT, WITHOUT ROWID;
	 CREATE TABLE distinct_people (a INTEGER NOT NULL, b INTEGER NOT NULL, PRIMARY KEY (a, b)) STRICT, WITHOUT ROWID; -- not duplicates, the person said`,
	`CREATE TABLE tasks ( -- open in the owner's OpenTodo, copied for a while; whom each is about is worked out when read
	   id TEXT PRIMARY KEY,
	   title TEXT NOT NULL,
	   kind TEXT NOT NULL CHECK (kind IN ('waiting', 'talk', 'do')),
	   day TEXT NOT NULL DEFAULT '',
	   url TEXT NOT NULL DEFAULT '',
	   labels TEXT NOT NULL DEFAULT '[]',
	   done INTEGER NOT NULL DEFAULT 0
	 ) STRICT;
	 CREATE TABLE task_links ( -- the owner's word on whom a task is about
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   person_id INTEGER NOT NULL REFERENCES people(id),
	   task_id TEXT NOT NULL,
	   about INTEGER NOT NULL, -- 0: not about them, though it names them
	   UNIQUE (person_id, task_id)
	 ) STRICT;
	 ALTER TABLE books ADD COLUMN choose INTEGER NOT NULL DEFAULT 0; -- only the cards the owner chose are read
	 ALTER TABLE books ADD COLUMN chosen TEXT NOT NULL DEFAULT '[]'; -- their addresses
	 ALTER TABLE calendars ADD COLUMN login TEXT NOT NULL DEFAULT ''; -- of a CalDAV account; its password is with the secrets`,
	`ALTER TABLE events ADD COLUMN names TEXT NOT NULL DEFAULT '{}'; -- of its guests, by address
	 CREATE TABLE passed (email TEXT PRIMARY KEY) STRICT, WITHOUT ROWID; -- in the calendar, and not to be proposed`,
	`CREATE TABLE moment_photos ( -- what was seen: each twice, whole and small, in photos
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   moment_id INTEGER NOT NULL REFERENCES moments(id),
	   photo TEXT NOT NULL,
	   small TEXT NOT NULL,
	   width INTEGER NOT NULL,
	   height INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX moment_photos_moment ON moment_photos(moment_id);
	 -- A page whose parts were chosen before there was this one shows it too.
	 UPDATE settings SET value = CAST(json_insert(CAST(value AS TEXT), '$.page[#]', 'life') AS BLOB)
	   WHERE name = 'choices' AND json_type(CAST(value AS TEXT), '$.page') = 'array'`,
}
