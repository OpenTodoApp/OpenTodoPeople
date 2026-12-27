package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoPeople/internal/push"
	"github.com/OpenTodoApp/OpenTodoPeople/internal/store"
)

// Notifications on the devices the person allowed (OpenSpec: notifications), with the browsers' own Web Push: one a day,
// at the hour they chose, and only when the day has something to say.
const (
	// pushKeyName is the name of the key that signs them among the server's keys. Browsers are bound to it.
	pushKeyName = "push_key"
	// pushKept is how long a push service keeps one for a device that is off.
	pushKept    = 24 * time.Hour
	pushTimeout = 15 * time.Second
)

func (s *Server) pushRoutes() {
	s.handle("GET /api/v1/push", signedIn.demoDenied(), s.pushDevices)
	// A browser allows itself, by the session it is signed in with, when the person says yes to it.
	s.handle("PUT /api/v1/push/device", signedIn.demoDenied().humansOnly(), s.allowDevice)
	s.handle("DELETE /api/v1/push/devices/{id}", signedIn.demoDenied().humansOnly(), s.removeDevice)
	s.handle("POST /api/v1/push/test", signedIn.demoDenied().humansOnly(), s.testDevice)
}

var (
	errDevice    = &failure{http.StatusBadRequest, "device", "This is not a browser that can be notified: its address must be https, on a network this server may reach, with its keys."}
	errNoDevice  = &failure{http.StatusNotFound, "no_device", "Notifications are not on for this browser."}
	errNotPushed = &failure{http.StatusBadGateway, "not_sent", "The browser's push service did not take the notification."}
)

func (s *Server) pushKey(ctx context.Context) (*push.Key, error) {
	secret, err := s.Store.Key(ctx, pushKeyName)
	if err != nil {
		return nil, err
	}
	return push.NewKey(string(secret))
}

func (s *Server) pushDevices(w http.ResponseWriter, r *http.Request, v *visitor) error {
	key, err := s.pushKey(r.Context())
	if err != nil {
		return err
	}
	list, err := s.Store.Devices(r.Context())
	if err != nil {
		return err
	}
	for i := range list {
		list[i].Here = !v.token && string(list[i].Session) == string(v.session)
	}
	s.answer(w, http.StatusOK, map[string]any{"key": key.Public(), "devices": list})
	return nil
}

func (s *Server) allowDevice(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Endpoint string `json:"endpoint"`
		P256DH   string `json:"p256dh"`
		Auth     string `json:"auth"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	b := push.Browser{Endpoint: in.Endpoint, P256DH: in.P256DH, Auth: in.Auth}
	u, err := url.Parse(in.Endpoint)
	if err != nil || len(in.Endpoint) > 2048 || u.Scheme != "https" || s.Client.Check(u) != nil || b.Check() != nil {
		return errDevice
	}
	d := store.Device{Session: v.session, Name: device(r), Endpoint: in.Endpoint, P256DH: in.P256DH, Auth: in.Auth}
	if err := s.Store.AllowDevice(r.Context(), &d, s.Now()); err != nil {
		return err
	}
	d.Here = true
	s.answer(w, http.StatusOK, map[string]any{"device": d})
	return nil
}

func (s *Server) removeDevice(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveDevice(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) testDevice(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	d, err := s.Store.DeviceOf(r.Context(), v.session)
	if errors.Is(err, store.ErrNotFound) {
		return errNoDevice
	} else if err != nil {
		return err
	}
	// The service worker has the words, in the device's language.
	if sent, err := s.push(r.Context(), d, pushed{}, "test", s.Now()); err != nil {
		return err
	} else if !sent {
		return errNotPushed
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// pushed is what a device receives: the service worker (web/public/sw.js) shows it. Without a title it is a test.
type pushed struct {
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
	Path  string `json:"path,omitempty"` // the page it opens; Today without one
	// until is how long a device that is off may still get it; 0 is pushKept.
	until time.Duration
}

// push sends one device a message and says whether its push service took it. A device its service no longer knows is
// forgotten; any other failure is noted on it, for the settings to show. The error is this server's own.
func (s *Server) push(ctx context.Context, d *store.Device, m pushed, topic string, now time.Time) (bool, error) {
	key, err := s.pushKey(ctx)
	if err != nil {
		return false, err
	}
	body, err := json.Marshal(m)
	if err != nil {
		return false, err
	}
	msg, err := key.Write(&push.Browser{Endpoint: d.Endpoint, P256DH: d.P256DH, Auth: d.Auth}, body, topic, cmp.Or(m.until, pushKept), now)
	if err != nil {
		return false, err
	}
	sending, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	a, err := s.Client.Send(sending, http.MethodPost, d.Endpoint, msg.Header, msg.Body, 64<<10)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	problem := ""
	switch {
	case err != nil:
		problem = "unreachable"
	case a.Status == http.StatusNotFound || a.Status == http.StatusGone:
		s.Log.Info("a device no longer takes notifications", "device", d.ID)
		if err := s.Store.RemoveDevice(ctx, d.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return false, err
		}
		return false, nil
	case a.Status >= 300:
		problem = strconv.Itoa(a.Status)
	}
	if problem != "" {
		// Not the error: it names the device's address, which only the device and this server should know.
		s.Log.Warn("notifying a device", "device", d.ID, "problem", problem)
	}
	return problem == "", s.Store.DeviceSent(ctx, d.ID, problem, now)
}
