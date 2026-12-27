package main

import (
	"fmt"
	"time"
)

// health prints how the server is, what is wrong first.
func health(c *command) error {
	if _, err := c.flags(nil); err != nil {
		return err
	}
	out := c.out
	var h struct {
		Version       string
		UptimeSeconds int64
		Ready         bool
		Checks        map[string]string
		Requests      struct {
			Count, Failed uint64
			MedianMS      float64
			P95MS         float64
		}
		Database struct {
			Bytes, WALBytes int64
			People, Moments int
		}
		DiskFreeBytes *uint64
		Jobs          []struct {
			Name        string
			Runs        int
			Failures    int
			LastRun     *time.Time
			LastSeconds float64
			LastError   string
		}
		MemoryBytes int64
	}
	if printed, err := c.ask("GET", "/health", nil, &h); err != nil || printed {
		return err
	}
	state := "ready"
	if !h.Ready {
		state = "NOT READY"
		for part, is := range h.Checks {
			if is != "ok" {
				state += ", " + part + " " + is
			}
		}
	}
	mb := func(n int64) string { return fmt.Sprintf("%.1f MB", float64(n)/(1<<20)) }
	fmt.Fprintf(out, "%s: version %s, up %s, %s of memory\n", state, h.Version, (time.Duration(h.UptimeSeconds) * time.Second).String(), mb(h.MemoryBytes))
	fmt.Fprintf(out, "requests: %d, %d failed; half within %.0f ms, 95%% within %.0f ms\n", h.Requests.Count, h.Requests.Failed, h.Requests.MedianMS, h.Requests.P95MS)
	fmt.Fprintf(out, "database: %s (log %s), %d people, %d moments", mb(h.Database.Bytes), mb(h.Database.WALBytes), h.Database.People, h.Database.Moments)
	if h.DiskFreeBytes != nil {
		fmt.Fprintf(out, "; %.1f GB free on the disk", float64(*h.DiskFreeBytes)/(1<<30))
	}
	fmt.Fprintln(out)
	fmt.Fprintln(out, "jobs:")
	for _, j := range h.Jobs {
		last := "not yet"
		if j.LastRun != nil {
			last = fmt.Sprintf("%s in %.2f s", j.LastRun.Local().Format("2006-01-02 15:04:05"), j.LastSeconds)
		}
		fmt.Fprintf(out, "  %-9s %s", j.Name, last)
		if j.Failures > 0 {
			fmt.Fprintf(out, "; FAILED %d times: %s", j.Failures, oneLine(j.LastError))
		}
		fmt.Fprintln(out)
	}
	return nil
}
