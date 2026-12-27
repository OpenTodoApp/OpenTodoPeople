package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "otpe", "config.json"), nil
}

func loadConfig() (config, error) {
	var c config
	if p, err := configPath(); err == nil {
		if raw, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(raw, &c)
		}
	}
	if v := os.Getenv("OTPE_URL"); v != "" {
		c.URL = v
	}
	if v := os.Getenv("OTPE_TOKEN"); v != "" {
		c.Token = v
	}
	if c.URL == "" || c.Token == "" {
		return c, errors.New("not signed in: run otpe login URL TOKEN, or set OTPE_URL and OTPE_TOKEN")
	}
	return c, nil
}

type client struct {
	config
	http *http.Client
}

// download saves the answer to a GET in a new file, without holding it in memory.
func (c *client) download(ctx context.Context, path, to string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(c.URL, "/")+path, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "otpe/"+version)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&e)
		return 0, fmt.Errorf("%s: %s", resp.Status, e.Error.Message)
	}
	f, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // #nosec G304 G703 -- the person names the file on their own command line
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(f, resp.Body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(to) // #nosec G703 -- the file this command just made
	}
	return n, err
}

func (c *client) call(ctx context.Context, method, path string, body, out any) error {
	kind, raw := "", []byte(nil)
	if body != nil {
		var err error
		if raw, err = json.Marshal(body); err != nil {
			return err
		}
		kind = "application/json"
	}
	for {
		// A slow AI is asked for again until it is done: no proxy holds a request open that long.
		if err := c.send(ctx, method, path, kind, bytes.NewReader(raw), out); !errors.Is(err, errWaiting) {
			return err
		}
	}
}

// errWaiting says that the server is still at work: the same request again waits for the same work.
var errWaiting = errors.New("the server is still at work")

// upload sends a file as it is.
func (c *client) upload(ctx context.Context, path, name string, out any) error {
	f, err := os.Open(name) // #nosec G304 G703 -- the person names the file on their own command line
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	slow := *c
	slow.http = &http.Client{Timeout: 10 * time.Minute, Transport: c.http.Transport} // a large file, and what is done with it
	return slow.send(ctx, http.MethodPost, path, "application/octet-stream", f, out)
}

func (c *client) send(ctx context.Context, method, path, kind string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.URL, "/")+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("User-Agent", "otpe/"+version)
	req.Header.Set("Accept", "application/json")
	if method != http.MethodGet {
		req.Header.Set("Prefer", "respond-async")
	}
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Error struct{ Message string } `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
			return errors.New(e.Error.Message)
		}
		return fmt.Errorf("the server answered %s", resp.Status)
	}
	if resp.StatusCode == http.StatusAccepted && resp.Header.Get("Preference-Applied") != "" {
		return errWaiting
	}
	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if p, ok := out.(*json.RawMessage); ok {
		*p = raw
		return nil
	}
	return json.Unmarshal(raw, out)
}
