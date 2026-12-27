package server

import (
	"context"
	"errors"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/day"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// What the server says on the owner's devices (OpenSpec: notifications).

const digestSetting = "digest_day"

// digester sends the one notification of a day, at the owner's hour, when the day has something to say.
func (s *Server) digester(ctx context.Context) {
	s.every(ctx, jobDigest, digestEvery, nil, func(ctx context.Context) error {
		return errors.Join(s.digest(ctx), s.meeting(ctx))
	})
}

const meetingSetting = "meeting_told"

// meeting says what is open with someone a little before an appointment with them, when the owner asked for it.
func (s *Server) meeting(ctx context.Context) error {
	c, err := s.Store.Choices(ctx)
	if err != nil || c.Ahead == 0 {
		return err
	}
	devices, err := s.Store.Devices(ctx)
	if err != nil || len(devices) == 0 {
		return err
	}
	now := s.Now().In(c.Zone())
	today := day.Of(now)
	last := today + " " + now.Format("15:04") // told up to here
	if raw, err := s.Store.Setting(ctx, meetingSetting); err == nil {
		last = max(string(raw), last)
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	until := now.Add(time.Duration(c.Ahead) * time.Minute).Format("2006-01-02 15:04")
	if until <= last {
		return nil
	}
	list, err := s.Store.Appointments(ctx, today, day.Add(today, 1))
	if err != nil {
		return err
	}
	// Noted first, as the notification of a day.
	if err := s.Store.SetSetting(ctx, meetingSetting, []byte(until)); err != nil {
		return err
	}
	for _, a := range list {
		if at := a.Day + " " + a.Time; a.Time == "" || a.Source == otdTasks || a.Dropped() || at <= last || at > until {
			continue
		}
		var with []int64
		for _, w := range a.With {
			with = append(with, w.ID)
		}
		open, err := s.Store.Matters(ctx, with...)
		if err != nil {
			return err
		}
		title, body := meetingOf(c.Language, a, open)
		for i := range devices {
			if _, err := s.push(ctx, &devices[i], pushed{Title: title, Body: body, Path: "/people/" + itoa(with[0]) + "/talk", until: time.Duration(c.Ahead) * time.Minute}, "meeting-"+itoa(a.ID), s.Now()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Server) digest(ctx context.Context) error {
	c, err := s.Store.Choices(ctx)
	if err != nil || c.Digest == "" {
		return err
	}
	now := s.Now().In(c.Zone())
	today := day.Of(now)
	if at := now.Format("15:04"); at < c.Digest {
		return nil
	}
	if last, err := s.Store.Setting(ctx, digestSetting); err == nil && string(last) >= today {
		return nil
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return err
	}
	devices, err := s.Store.Devices(ctx)
	if err != nil || len(devices) == 0 {
		return err
	}
	// Noted first: a day is told once or, if this fails, not at all.
	if err := s.Store.SetSetting(ctx, digestSetting, []byte(today)); err != nil {
		return err
	}
	if at := now.Format("15:04"); at > "22:00" && c.Digest < "21:00" {
		return nil // the server was off all day: tomorrow, then
	}
	t, err := s.Store.Today(ctx, today)
	if err != nil {
		return err
	}
	title, body := digestOf(c.Language, t)
	if title == "" {
		return nil
	}
	for i := range devices {
		if _, err := s.push(ctx, &devices[i], pushed{Title: title, Body: body}, "today", s.Now()); err != nil {
			return err
		}
	}
	return nil
}
