// Package outbound is the only way OpenTodo People reaches another server. It refuses private, local and special
// addresses (unless the owner allows the local network), limits time and size, and checks every redirect.
package outbound

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ErrRefused says that the address is one this server may not reach.
var ErrRefused = errors.New("this address is not allowed")

// ErrTooLarge says that the answer is longer than the limit.
var ErrTooLarge = errors.New("the answer is too large")

// Client fetches with the rules above. The zero value is not usable: use New.
type Client struct {
	http      *http.Client
	userAgent string
	// allowPrivate lets requests reach the local network and this machine, for a calendar or an OpenTodo at home.
	allowPrivate bool
}

// New makes a client. userAgent names the app to the servers it asks.
func New(userAgent string, allowPrivate bool) *Client {
	c := &Client{userAgent: userAgent, allowPrivate: allowPrivate}
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: c.control}
	transport := &http.Transport{
		Proxy:                 nil, // never the environment's: a proxy hides the address actually reached
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
	}
	c.http = &http.Client{
		Transport:     transport,
		Timeout:       45 * time.Second,
		CheckRedirect: checkRedirect,
	}
	return c
}

func checkRedirect(r *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("too many redirects")
	}
	switch via[0].Method {
	case "", http.MethodGet, http.MethodHead, http.MethodPost:
	default: // Go would ask with GET, or without the body: whoever asked follows it by themselves
		return http.ErrUseLastResponse
	}
	if stay, _ := r.Context().Value(stayKey{}).(bool); stay && !sameSite(via[0].URL, r.URL) {
		return http.ErrUseLastResponse
	}
	return CheckURL(r.URL)
}

// stayKey marks a request that follows a redirect only within the site first asked (sameSite): one that carries a key,
// a token or a text the owner sends to one service never goes on to another. Elsewhere, the redirect itself is the
// answer. Go drops only Authorization, not a header such as x-api-key or the body, and keeps it for subdomains and for http.
type stayKey struct{}

// onItsSite is checkRedirect for a client whose every request stays on its site.
func onItsSite(r *http.Request, via []*http.Request) error {
	return checkRedirect(r.WithContext(context.WithValue(r.Context(), stayKey{}, true)), via)
}

// sameSite says whether to is the site of from: the same host and port, and never from https to http. A site that moved
// from http to https on its usual ports is the same one.
func sameSite(from, to *url.URL) bool {
	if from.Hostname() == "" || !strings.EqualFold(from.Hostname(), to.Hostname()) {
		return false
	}
	if from.Scheme == to.Scheme {
		return portOf(from) == portOf(to)
	}
	return from.Scheme == "http" && to.Scheme == "https" && portOf(from) == "80" && portOf(to) == "443"
}

func portOf(u *url.URL) string {
	switch {
	case u.Port() != "":
		return u.Port()
	case u.Scheme == "https":
		return "443"
	}
	return "80"
}

// control runs after the name is resolved, just before connecting: the address checked is the one used.
func (c *Client) control(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return ErrRefused
	}
	if !c.allowPrivate && !Public(ip) {
		return fmt.Errorf("%w: %s", ErrRefused, ip)
	}
	return nil
}

// Public says whether ip is an ordinary address on the internet.
func Public(ip netip.Addr) bool {
	ip = ip.Unmap()
	switch {
	case !ip.IsValid(), ip.IsLoopback(), ip.IsPrivate(), ip.IsLinkLocalUnicast(), ip.IsLinkLocalMulticast(),
		ip.IsInterfaceLocalMulticast(), ip.IsMulticast(), ip.IsUnspecified():
		return false
	}
	for _, p := range special {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

var special = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // shared address space (carrier NAT)
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64 can reach any IPv4 address
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("::/96"),     // IPv4-compatible, deprecated
	netip.MustParsePrefix("2001::/32"), // Teredo embeds an IPv4 address
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), // 6to4 embeds an IPv4 address
	netip.MustParsePrefix("fc00::/7"),
}

// CheckURL refuses what is not http or https, or carries a user name.
func CheckURL(u *url.URL) error {
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return fmt.Errorf("%w: only http and https addresses", ErrRefused)
	}
	return nil
}

// Check refuses an address this client could not reach: not http or https, a user name, or (unless the local
// network is allowed) a private or local address written as such. A name is checked again when it is resolved.
func (c *Client) Check(u *url.URL) error {
	if err := CheckURL(u); err != nil {
		return err
	}
	if c.allowPrivate {
		return nil
	}
	host := u.Hostname()
	if ip, err := netip.ParseAddr(host); (err == nil && !Public(ip)) || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("%w: %s", ErrRefused, host)
	}
	return nil
}

// Send sends a request to address with the same rules as Get: header (such as a bearer token the person gave for
// that address) and body, if any, which a redirect takes nowhere but to the same site. It reads at most limit bytes of
// the answer (0 means 8 MB), whatever the status.
func (c *Client) Send(ctx context.Context, method, address string, header http.Header, body []byte, limit int64) (*Answer, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("not an address: %w", err)
	}
	if err := CheckURL(u); err != nil {
		return nil, err
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.WithValue(ctx, stayKey{}, true), method, u.String(), rd)
	if err != nil {
		return nil, err
	}
	for k, v := range header {
		req.Header[k] = v
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if limit <= 0 {
		limit = 8 << 20
	}
	a := &Answer{Status: resp.StatusCode, URL: resp.Request.URL, Location: resp.Header.Get("Location"), ContentType: resp.Header.Get("Content-Type")}
	a.Body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(a.Body)) > limit {
		return nil, ErrTooLarge
	}
	return a, nil
}

// Request is what to fetch.
type Request struct {
	URL, Accept string
	// Limit is the most bytes read; 0 means 8 MB.
	Limit int64
}

// Answer is what came back.
type Answer struct {
	// Location is where a redirect that was not followed points to.
	Location    string
	Status      int
	URL         *url.URL // after redirects
	ContentType string
	Body        []byte
}

// Get fetches r.URL. An answer whose compression is broken is asked for once more, without any.
func (c *Client) Get(ctx context.Context, r Request) (*Answer, error) {
	a, err := c.get(ctx, r, "gzip")
	if errors.Is(err, ErrCompression) {
		if plain, again := c.get(ctx, r, "identity"); again == nil {
			return plain, nil
		}
	}
	return a, err
}

func (c *Client) get(ctx context.Context, r Request, encoding string) (*Answer, error) {
	u, err := url.Parse(r.URL)
	if err != nil {
		return nil, fmt.Errorf("not an address: %w", err)
	}
	if err := CheckURL(u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	if r.Accept != "" {
		req.Header.Set("Accept", r.Accept)
	}
	req.Header.Set("Accept-Encoding", encoding)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	limit := r.Limit
	if limit <= 0 {
		limit = 8 << 20
	}
	a := &Answer{Status: resp.StatusCode, URL: resp.Request.URL, ContentType: resp.Header.Get("Content-Type")}
	if resp.ContentLength > limit {
		return nil, ErrTooLarge
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, ErrTooLarge
	}
	a.Body, err = unzipped(resp, raw, limit)
	if err != nil && resp.StatusCode >= 400 {
		return a, nil // the status says what is wrong
	}
	if err != nil {
		return nil, err
	}
	if int64(len(a.Body)) > limit {
		return nil, ErrTooLarge
	}
	return a, nil
}

// ForModel is the client for the AI provider the owner configured. The owner chose the address, so it may be on
// the local network (Ollama at home); answers can take as long as the person waits (at most an hour: internal/server/aiwait.go), which each request's
// context says; this limit is a last resort. The key and the text stay on that site (onItsSite).
func ForModel(userAgent string) *http.Client {
	const wait = 65 * time.Minute
	c := New(userAgent, true)
	h := *c.http
	h.Timeout = wait
	h.CheckRedirect = onItsSite
	t := h.Transport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = wait
	h.Transport = agent{t, userAgent}
	return &h
}

// ForSignIn is the client for the OpenID Connect provider the owner named, which may be on their own network. It follows
// no redirect: a client secret goes where the provider said, or nowhere.
func ForSignIn(userAgent string) *http.Client {
	h := *New(userAgent, true).http
	h.Timeout = 10 * time.Second
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	h.Transport = agent{h.Transport, userAgent}
	return &h
}

// ForCollector is the client for the trace collector the owner named, which is usually on the same machine.
func ForCollector(userAgent string) *http.Client {
	h := *New(userAgent, true).http
	h.CheckRedirect = onItsSite
	h.Transport = agent{h.Transport, userAgent}
	return &h
}

type agent struct {
	next      http.RoundTripper
	userAgent string
}

func (a agent) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("User-Agent", a.userAgent)
	return a.next.RoundTrip(r)
}
