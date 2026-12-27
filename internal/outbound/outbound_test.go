package outbound

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPublic(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.1.2.3", "192.168.1.1", "172.16.0.1", "169.254.169.254", "::1", "fd00::1",
		"0.0.0.0", "100.64.0.1", "::ffff:127.0.0.1", "64:ff9b::7f00:1", "fe80::1", "224.0.0.1",
		"2001:0:4136:e378:8000:63bf:3fff:fdd2", "::7f00:1"} {
		if Public(netip.MustParseAddr(s)) {
			t.Errorf("%s is public", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "93.184.216.34", "2606:4700:4700::1111"} {
		if !Public(netip.MustParseAddr(s)) {
			t.Errorf("%s is not public", s)
		}
	}
}

func TestRefusesLocalAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("secret")) }))
	defer srv.Close()
	_, err := New("test", false).Get(t.Context(), Request{URL: srv.URL})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("got %v", err)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://x/y", "http://user:pw@example.com/"} {
		if _, err := New("test", false).Get(t.Context(), Request{URL: bad}); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestLimits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/big" {
			_, _ = w.Write([]byte(strings.Repeat("x", 2000)))
			return
		}
		_, _ = w.Write([]byte("hello"))
	}))
	defer srv.Close()
	c := New("test", true)
	a, err := c.Get(t.Context(), Request{URL: srv.URL})
	if err != nil || string(a.Body) != "hello" {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := c.Get(t.Context(), Request{URL: srv.URL + "/big", Limit: 100}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
}

// A redirect is checked like the first address: no other scheme (the dialer checks the address it reaches).
func TestRedirectIsChecked(t *testing.T) {
	c := New("test", true)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "ftp://example.com/x", http.StatusFound)
	}))
	defer first.Close()
	if _, err := c.Get(t.Context(), Request{URL: first.URL}); !errors.Is(err, ErrRefused) {
		t.Fatalf("redirect to ftp: %v", err)
	}
}

func TestRedirectsEnd(t *testing.T) {
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
	}))
	defer loop.Close()
	if _, err := New("test", true).Get(t.Context(), Request{URL: loop.URL + "/"}); err == nil || !strings.Contains(err.Error(), "too many redirects") {
		t.Fatalf("a redirect loop: %v", err)
	}
}

// The provider's client secret and codes go where the provider said, never on to where that sends them.
func TestSignInFollowsNoRedirect(t *testing.T) {
	asked := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked++ }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer srv.Close()
	r, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL, strings.NewReader("client_secret=x"))
	resp, err := ForSignIn("test").Do(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusTemporaryRedirect || asked != 0 {
		t.Fatalf("status %d, asked %d times", resp.StatusCode, asked)
	}
}
