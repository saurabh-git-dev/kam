// Package linkpreview reads the title and description of public web pages that people link to.
//
// The address comes from text anyone may write, so it is never trusted. Only ordinary web ports on public addresses
// are reachable, and that is checked when connecting: a redirect or a changing DNS answer cannot get around it.
package linkpreview

import (
	"context"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"kam/internal/platform/product"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const (
	maxURL     = 2000
	maxBody    = 512 << 10
	maxEntries = 300
	fetchTime  = 5 * time.Second
	userAgent  = "Mozilla/5.0 (compatible; " + product.Name + "LinkPreview/1.0)"
	keep       = time.Hour
	keepFailed = 5 * time.Minute
)

// ErrNotOpened means kam chose not to open the link. Any other error means the page could not be read.
var ErrNotOpened = errors.New("link not opened")

type Page struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Site        string `json:"site"`
	Image       string `json:"image"`
}

type entry struct {
	page  Page
	err   error
	until time.Time
}

type Client struct {
	http    *http.Client
	slots   chan struct{}
	mu      sync.Mutex
	entries map[string]entry
}

func New() *Client { return newClient(public) }

func newClient(allowed func(netip.AddrPort) bool) *Client {
	dialer := &net.Dialer{Timeout: 3 * time.Second, ControlContext: func(_ context.Context, _, address string, _ syscall.RawConn) error {
		target, err := netip.ParseAddrPort(address)
		if err != nil || !allowed(target) {
			return ErrNotOpened
		}
		return nil
	}}
	return &Client{
		slots:   make(chan struct{}, 8),
		entries: map[string]entry{},
		http: &http.Client{
			Timeout: fetchTime,
			// No proxy from the environment: it would connect on our behalf and skip the address check.
			Transport: &http.Transport{DialContext: dialer.DialContext, DisableKeepAlives: true, TLSHandshakeTimeout: 3 * time.Second, MaxResponseHeaderBytes: 64 << 10},
			CheckRedirect: func(next *http.Request, via []*http.Request) error {
				if len(via) > 4 || !openable(next.URL) {
					return ErrNotOpened
				}
				next.Header.Del("Referer")
				return nil
			},
		},
	}
}

// Ranges that are not private by Go's definition but still do not belong to the public internet, or that carry
// another address inside them.
var reserved = func() (out []netip.Prefix) {
	for _, value := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15",
		"198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20"} {
		out = append(out, netip.MustParsePrefix(value))
	}
	return out
}()
var globalV6 = netip.MustParsePrefix("2000::/3")

// Public reports whether an address belongs to the public internet and to the web.
func Public(target netip.AddrPort) bool { return public(target) }

func public(target netip.AddrPort) bool {
	address := target.Addr().Unmap()
	if target.Port() != 80 && target.Port() != 443 || !address.IsGlobalUnicast() || address.IsPrivate() || address.Is6() && !globalV6.Contains(address) {
		return false
	}
	for _, prefix := range reserved {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}

// Opening a link can use it up or reveal it. Sign-in, invitation and signed download links are left alone.
var secretName = regexp.MustCompile(`(?i)token|secret|passw|signature|credential|session|^(?:sig|key|api_?key|code|otp|auth|ticket|invite)$`)
var actionPath = regexp.MustCompile(`(?i)(?:^|[/_.-])(?:unsubscribe|log-?out|sign-?out|verify|confirm|invite|invitations?|reset|magic|hooks?|webhooks?)(?:[/_.-]|$)`)

func openable(link *url.URL) bool {
	if link.Scheme != "http" && link.Scheme != "https" || link.Hostname() == "" || link.User != nil || actionPath.MatchString(link.EscapedPath()) {
		return false
	}
	for name := range link.Query() {
		if secretName.MatchString(name) {
			return false
		}
	}
	return true
}

// Read returns what a public page says about itself. Answers are kept for a while, so hovering again costs nothing.
func (c *Client) Read(ctx context.Context, address string) (Page, error) {
	link, err := url.Parse(address)
	if err != nil || len(address) > maxURL || !openable(link) {
		return Page{}, ErrNotOpened
	}
	link.Fragment = ""
	address = link.String()
	now := time.Now()
	c.mu.Lock()
	known, ok := c.entries[address]
	c.mu.Unlock()
	if ok && now.Before(known.until) {
		return known.page, known.err
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return Page{}, ctx.Err()
	}
	page, err := c.fetch(ctx, address)
	if ctx.Err() != nil {
		return page, err // The person moved on. That says nothing about the page.
	}
	until := now.Add(keep)
	if err != nil {
		until = now.Add(keepFailed)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= maxEntries {
		clear(c.entries)
	}
	c.entries[address] = entry{page, err, until}
	return page, err
}

func (c *Client) fetch(ctx context.Context, address string) (Page, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Page{}, ErrNotOpened
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml")
	response, err := c.http.Do(request)
	if err != nil {
		// An unknown name gets the same answer as a private one, so previews cannot be used to find internal names.
		if _, unknown := errors.AsType[*net.DNSError](err); unknown || errors.Is(err, ErrNotOpened) {
			return Page{}, ErrNotOpened
		}
		return Page{}, err
	}
	defer response.Body.Close()
	kind := response.Header.Get("Content-Type")
	media, _, _ := mime.ParseMediaType(kind)
	if response.StatusCode != http.StatusOK || media != "text/html" && media != "application/xhtml+xml" {
		return Page{}, errors.New("not a readable page")
	}
	body, err := charset.NewReader(io.LimitReader(response.Body, maxBody), kind)
	if err != nil {
		return Page{}, err
	}
	page, picture := parse(body)
	if page.Title == "" {
		return Page{}, errors.New("page has no title")
	}
	// A page is still worth describing without its picture.
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	page.Image, _ = c.picture(ctx, response.Request.URL, picture)
	return page, nil
}

// parse also returns the address of the picture the page offers.
func parse(body io.Reader) (Page, string) {
	found := map[string]string{}
	set := func(name, value string, limit int) {
		if found[name] == "" {
			found[name] = tidy(value, limit)
		}
	}
	tokens := html.NewTokenizer(body)
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return finish(found)
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := tokens.Token()
			switch tag.Data {
			case "body":
				return finish(found)
			case "title":
				if tokens.Next() == html.TextToken {
					set("title", tokens.Token().Data, 200)
				}
			case "meta":
				name, content := "", ""
				for _, attribute := range tag.Attr {
					switch attribute.Key {
					case "name", "property":
						name = strings.ToLower(attribute.Val)
					case "content":
						content = attribute.Val
					}
				}
				switch name {
				case "og:title", "og:description", "description", "og:site_name":
					set(name, content, 300)
				case "og:image", "twitter:image":
					set(name, content, maxURL)
				}
			}
		}
	}
}

func finish(found map[string]string) (Page, string) {
	first := func(names ...string) string {
		for _, name := range names {
			if found[name] != "" {
				return found[name]
			}
		}
		return ""
	}
	return Page{Title: first("og:title", "title"), Description: first("og:description", "description"), Site: first("og:site_name")}, first("og:image", "twitter:image")
}

// tidy makes one line and drops invisible characters, which could reorder or hide what is shown.
func tidy(text string, limit int) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > limit {
		return strings.TrimSpace(string(runes[:limit])) + "…"
	}
	return text
}
