package linkpreview

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPublic(t *testing.T) {
	for address, want := range map[string]bool{
		"93.184.216.34:443": true, "1.1.1.1:80": true, "[2606:4700:4700::1111]:443": true, "[::ffff:1.1.1.1]:443": true,
		"1.1.1.1:22": false, "1.1.1.1:5432": false, "127.0.0.1:80": false, "10.0.0.5:80": false, "172.17.0.1:80": false, "192.168.1.1:443": false,
		"169.254.169.254:80": false, "100.64.0.1:80": false, "0.0.0.0:80": false, "224.0.0.1:80": false, "255.255.255.255:80": false, "198.18.0.1:80": false,
		"[::1]:80": false, "[::]:80": false, "[fe80::1]:80": false, "[fd00::1]:80": false, "[::ffff:127.0.0.1]:80": false, "[::ffff:10.0.0.1]:80": false,
		"[64:ff9b::7f00:1]:80": false, "[2002:7f00:1::]:80": false, "[2001:db8::1]:80": false,
	} {
		if got := public(netip.MustParseAddrPort(address)); got != want {
			t.Errorf("%s: got %v", address, got)
		}
	}
}

func TestRead(t *testing.T) {
	visits := map[string]int{}
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits[r.URL.Path]++
		if r.Header.Get("Cookie") != "" || r.Header.Get("Referer") != "" || r.Header.Get("Authorization") != "" {
			t.Error("sent something about the reader")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/page":
			fmt.Fprint(w, "<title>Plain</title><meta property='og:title' content='Fish &amp; ‮chips\n today'><meta name=description content='<b>About</b> it'><body><title>Not this</title>")
		case "/pictured", "/inside-picture", "/huge-picture", "/fake-picture":
			source := map[string]string{"/pictured": "/wide.png", "/inside-picture": "http://127.0.0.2:1/x.png", "/huge-picture": "/huge.png", "/fake-picture": "/page"}[r.URL.Path]
			fmt.Fprintf(w, "<title>Pictured</title><meta property='og:image' content='%s'>", source)
		case "/wide.png", "/huge.png":
			w.Header().Set("Content-Type", "image/png")
			picture := image.NewNRGBA(image.Rect(0, 0, 1200, 630))
			picture.Set(0, 0, color.NRGBA{255, 0, 0, 255})
			var out bytes.Buffer
			png.Encode(&out, picture)
			data := out.Bytes()
			if r.URL.Path == "/huge.png" {
				binary.BigEndian.PutUint32(data[16:], 60000) // The width in the PNG header, with a matching checksum.
				binary.BigEndian.PutUint32(data[20:], 60000)
				binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
			}
			w.Write(data)
		case "/old":
			w.Header().Set("Content-Type", "text/html; charset=iso-8859-1")
			w.Write([]byte("<title>Caf\xe9</title>"))
		case "/file":
			w.Header().Set("Content-Type", "application/pdf")
		case "/missing":
			w.WriteHeader(404)
			fmt.Fprint(w, "<title>Not found</title>")
		case "/endless":
			fmt.Fprint(w, "<!--", strings.Repeat("x", maxBody), "--><title>Too late</title>")
		case "/moved":
			http.Redirect(w, r, "/page", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/to-token":
			http.Redirect(w, r, "/page?access_token=x", http.StatusFound)
		case "/inside":
			http.Redirect(w, r, "http://127.0.0.2:1/", http.StatusFound)
		}
	}))
	defer server.Close()
	here := netip.MustParseAddrPort(server.Listener.Addr().String())
	client := newClient(func(target netip.AddrPort) bool { return target == here })
	for path, want := range map[string]string{"/page": "Fish & chips today", "/page#part": "Fish & chips today", "/moved": "Fish & chips today", "/old": "Café", "/file": "", "/missing": "", "/endless": "", "/loop": ""} {
		page, err := client.Read(t.Context(), server.URL+path)
		if page.Title != want || (err == nil) != (want != "") {
			t.Errorf("%s: got %+v, %v", path, page, err)
		}
	}
	if page, _ := client.Read(t.Context(), server.URL+"/page"); page.Description != "<b>About</b> it" || visits["/page"] != 2 {
		t.Errorf("got %+v after %d visits", page, visits["/page"]) // Once directly and once through /moved.
	}
	for path, want := range map[string]bool{"/pictured": true, "/inside-picture": false, "/huge-picture": false, "/fake-picture": false} {
		page, err := client.Read(t.Context(), server.URL+path)
		if err != nil || page.Title != "Pictured" || (page.Image != "") != want {
			t.Errorf("%s: %v, %.60s", path, err, page.Image)
		}
		if want {
			data, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(page.Image, "data:image/jpeg;base64,"))
			small, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil || small.Bounds().Dx() != 600 || small.Bounds().Dy() != 315 {
				t.Fatalf("picture not redrawn: %v", err)
			}
			if r, _, _, _ := small.At(300, 150).RGBA(); r < 0xf000 {
				t.Error("transparent parts should be white")
			}
		}
	}
	visits["/page"] = 0
	for _, address := range []string{server.URL + "/to-token", server.URL + "/inside", server.URL + "/page?token=abc", server.URL + "/unsubscribe/42", server.URL + "/auth/verify",
		strings.Replace(server.URL, "http://", "http://user:pass@", 1) + "/page", "http://2130706433/", "http://nowhere.invalid/", "ftp://example.com/", "javascript:alert(1)", "file:///etc/passwd", "//example.com", "", "http://", server.URL + "/" + strings.Repeat("a", maxURL)} {
		if _, err := client.Read(t.Context(), address); !errors.Is(err, ErrNotOpened) {
			t.Errorf("%.80s: got %v", address, err)
		}
	}
	if visits["/page"] != 0 {
		t.Error("opened a link it should leave alone")
	}
	if _, err := New().Read(t.Context(), server.URL+"/page"); !errors.Is(err, ErrNotOpened) || visits["/page"] != 0 {
		t.Errorf("reached this machine: %v", err)
	}
}
