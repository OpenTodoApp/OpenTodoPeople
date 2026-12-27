# Backups

People keeps copies of everything it knows, so that years of memory survive a broken disk, a bad update or a mistake.

## What the server does by itself

Once a day the server writes a backup to `backups/` in its data folder (`/data/backups` in the image) and keeps the
newest 7. `OTPE_BACKUPS` sets how many (0 to 365; `0` turns the daily backup off). The public demo keeps none.

A backup is one file, `people-YYYYMMDD-HHMMSS.tar.gz`, readable only by the server's user (mode 0600). It holds:

- `manifest.json`: the app's version, the database's version, when it was made, and each file's size and SHA-256;
- `people.db`: a consistent copy of the database, photos included (SQLite `VACUUM INTO`, made while the server keeps working);
- `secrets/*.json`: the AI's key, the passwords and tokens of what you connected, and the server's own
  keys.

It holds everything you wrote about others, and the secrets: treat a backup like a password file. Someone you erased for good is
still in the backups made before, until newer ones take their place.

## Copies elsewhere

A backup in the same volume does not survive the loss of that volume. Copy `/data/backups` somewhere else on a schedule,
with whatever you already use (restic, rsync, your host's volume backups). You can also:

- download one: open `/api/v1/backups/{name}` in a browser where you are signed in (it answers only a signed-in
  person, never a token);
- list them and make one now: `GET` and `POST /api/v1/backups`, MCP `list_backups` and `make_backup`, `otpe backups`
  and `otpe backup`;
- on the server, make one now: `docker exec <container> /opentodopeople backup` (or `opentodopeople backup` from the
  binary, with the same `OTPE_DATA_DIR`).

## Restoring, and a drill

Restore with the server stopped: the database must not be in use.

```bash
docker stop people
docker run --rm -v people:/data ghcr.io/opentodoapp/opentodopeople:latest restore /data/backups/people-20270101-030000.tar.gz
docker start people
```

From the binary: `OTPE_DATA_DIR=/path/to/data opentodopeople restore ARCHIVE`.

Restore checks the archive before it touches anything: the manifest must be People's, every file must match its size and
checksum, and a backup from a newer version of the app is refused (update the app first). The database and the secrets
it replaces stay beside the new ones, named `*.before-restore-<time>`; delete them once all is well. At the next start
the server brings an older database up to its own version, as after any update.

Try it once before you need it: restore the newest backup into an empty folder with a second container on another port,
sign in, and look for someone you wrote about last week.
