// Package store keeps everything OpenTodo People knows in one SQLite file.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/secrets"

	_ "modernc.org/sqlite" // the "sqlite" driver
)

// Store is safe for use by several goroutines.
type Store struct {
	// db is the writer: one connection, so this process never contends with itself for SQLite's one write lock. rd is
	// the reader pool: query-only connections that, in WAL mode, read a consistent snapshot while the writer commits,
	// so lists and searches do not queue behind a fetch. A pure read (no write in the same transaction) uses rd; a
	// reader sees every transaction committed before its read began, so a read after one's own write sees it. This is
	// OpenTodo's split (its internal/store/store.go).
	db, rd *sql.DB
	// file is the database's address for the driver, up to its options; dir is the data folder.
	file, dir string
	// Keys and tokens live outside the database (package secrets): the AI's key; the tokens of OpenTodo and OpenTodo
	// Read, the passwords of address books, the addresses of calendars and the keys of webhooks; the server's own keys.
	aiKeys, tokens, serverKeys *secrets.File
}

// ErrNotFound says that there is no such row.
var ErrNotFound = errors.New("not found")

const databaseFile = "people.db"

// Open opens or creates the database in dir.
func Open(ctx context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := writable(dir); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, databaseFile)
	file := "file:" + (&url.URL{Path: path}).EscapedPath() + "?"
	// temp_store(MEMORY): sorts and temporary tables need no writable temp folder (the image is read-only).
	// synchronous(NORMAL) is safe in WAL mode: a power cut can lose the last commits, never corrupt the file.
	query := url.Values{"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)", "secure_delete(1)",
		"synchronous(NORMAL)", "temp_store(MEMORY)"}, "_txlock": {"immediate"}}
	db, err := sql.Open("sqlite", file+query.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, file: file, dir: dir, aiKeys: secrets.Open(dir, "ai"), tokens: secrets.Open(dir, "links"), serverKeys: secrets.Open(dir, "server")}
	if err := s.prepare(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	// The reader opens after the writer made and migrated the file.
	read := url.Values{"_pragma": {"busy_timeout(5000)", "query_only(1)", "temp_store(MEMORY)"}}
	if s.rd, err = sql.Open("sqlite", file+read.Encode()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	s.rd.SetMaxOpenConns(ReaderConns)
	s.rd.SetMaxIdleConns(ReaderConns)
	if err := s.rd.PingContext(ctx); err != nil {
		return nil, errors.Join(err, s.rd.Close(), db.Close())
	}
	return s, os.Chmod(path, 0o600)
}

// writable says what to do when the folder belongs to someone else, as a folder of the host does that Docker made.
func writable(dir string) error {
	f, err := os.CreateTemp(dir, ".try-")
	if errors.Is(err, fs.ErrPermission) {
		me := fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
		return fmt.Errorf("cannot write to %s, because this app runs as user %s and the folder is not theirs. "+
			"If it is a folder of your server, run there: sudo chown -R %s <the folder>. Or use a Docker volume instead", dir, me, me)
	}
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), os.Remove(f.Name()))
}

func (s *Store) prepare(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("the database is from a newer version of the app (%d, this one knows %d)", version, len(migrations))
	}
	for i, migration := range migrations[version:] {
		err := s.inTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, migration); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version+i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %d: %w", version+i+1, err)
		}
	}
	return nil
}

// File is the name of the database file in the data folder.
const File = databaseFile

// Dir is the data folder the store was opened in.
func (s *Store) Dir() string { return s.dir }

// SchemaVersion is the version of the database this app makes: the number of its migrations.
func SchemaVersion() int { return len(migrations) }

// Snapshot writes a consistent copy of the database to path (VACUUM INTO), which must not exist. It reads a snapshot
// on a connection of its own, so the writer and the readers go on meanwhile.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", s.file+url.Values{"_pragma": {"busy_timeout(5000)", "temp_store(MEMORY)"}}.Encode())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	_, err = db.ExecContext(ctx, "VACUUM INTO ?", path)
	return err
}

// ReaderConns is the size of the reader pool.
const ReaderConns = 4

// Close closes the database.
func (s *Store) Close() error { return errors.Join(s.rd.Close(), s.db.Close()) }

// Ping says whether the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) inTx(ctx context.Context, do func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := do(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// Setting reads one setting.
func (s *Store) Setting(ctx context.Context, name string) (value []byte, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT value FROM settings WHERE name = ?", name).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return value, err
}

// SetSetting writes one setting.
func (s *Store) SetSetting(ctx context.Context, name string, value []byte) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO settings VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET value = excluded.value", name, value)
	return err
}

// Key returns the random key stored under name, making it the first time.
func (s *Store) Key(_ context.Context, name string) ([]byte, error) {
	key, err := s.serverKeys.Get(name)
	if err != nil || key != "" {
		return []byte(key), err
	}
	if err := s.serverKeys.Set(name, Secret()); err != nil {
		return nil, err
	}
	key, err = s.serverKeys.Get(name)
	return []byte(key), err
}

// RenewKey replaces the random key stored under name with a new one, and returns it.
func (s *Store) RenewKey(_ context.Context, name string) ([]byte, error) {
	if err := s.serverKeys.Set(name, Secret()); err != nil {
		return nil, err
	}
	key, err := s.serverKeys.Get(name)
	return []byte(key), err
}

// DeleteSetting removes one setting.
func (s *Store) DeleteSetting(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM settings WHERE name = ?", name)
	return err
}
