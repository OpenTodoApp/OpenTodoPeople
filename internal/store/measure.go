package store

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// Measures are the sizes and queues of the database, for whoever runs the server.
type Measures struct {
	// Bytes is the size of the database file, WALBytes of its write-ahead log; FreeBytes is the part of the file that
	// deleted rows left, used again before it grows.
	Bytes, WALBytes, FreeBytes int64
	People, Moments            int
	Writer, Reader             Waits
}

// Waits are how often, and how long in all, something waited for a connection.
type Waits struct {
	Count int64
	Took  time.Duration
}

// Measure reads them.
func (s *Store) Measure(ctx context.Context, now time.Time) (Measures, error) {
	var m Measures
	var free, page int64
	for _, q := range []struct {
		sql  string
		args []any
		to   []any
	}{
		{"SELECT (SELECT freelist_count FROM pragma_freelist_count), (SELECT page_size FROM pragma_page_size)", nil, []any{&free, &page}},
		{"SELECT (SELECT count(*) FROM people), (SELECT count(*) FROM moments)", nil, []any{&m.People, &m.Moments}},
	} {
		if err := s.rd.QueryRowContext(ctx, q.sql, q.args...).Scan(q.to...); err != nil {
			return m, err
		}
	}
	m.FreeBytes = free * page
	m.Bytes, m.WALBytes = size(filepath.Join(s.dir, File)), size(filepath.Join(s.dir, File+"-wal"))
	w, r := s.db.Stats(), s.rd.Stats()
	m.Writer, m.Reader = Waits{w.WaitCount, w.WaitDuration}, Waits{r.WaitCount, r.WaitDuration}
	return m, nil
}

func size(path string) int64 {
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.Size()
}
