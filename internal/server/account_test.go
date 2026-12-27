package server

import "testing"

func TestPassword(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})

	// A new password needs the old one, and works at once and ends the other sign-ins.
	b.must(401, "POST", "/api/v1/password", map[string]string{"old": "wrong one!", "new": "another long one"})
	elsewhere := &browser{t: t, s: s}
	elsewhere.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	b.must(204, "POST", "/api/v1/password", map[string]string{"old": "a long password", "new": "another long one"})
	elsewhere.must(401, "GET", "/api/v1/people", nil)
	elsewhere.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "another long one"})
}
