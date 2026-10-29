// 방송국, 네트워크 경계와 ICY·앨범 캐시 동작을 검증한다.
package jazzradio

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func icy(title string) []byte {
	m := []byte("StreamTitle='" + title + "';")
	n := (len(m) + 15) / 16
	return append(append([]byte("abcd"), byte(n)), append(m, make([]byte, n*16-len(m))...)...)
}
func TestFixedStationsAndNetworkBoundary(t *testing.T) {
	if len(Stations()) != 3 {
		t.Fatal("three original stations required")
	}
	for _, id := range []string{"relaxingjazz", "radio-swiss-jazz", "jazz24"} {
		s, ok := StationByID(id)
		if !ok || s.RelayURL != "/api/v1/jazzradio/data?type=general&stream=1&station="+id {
			t.Fatal(s)
		}
	}
	if _, ok := StationByID("https://127.0.0.1/"); ok {
		t.Fatal("URL accepted as station")
	}
	for _, raw := range []string{"http://443-1.autopo.st/", "https://443-1.autopo.st:444/", "https://user@443-1.autopo.st/", "https://127.0.0.1/", "https://evil.srg-ssr.ch/", "https://livestreaming-node-4.srg-ssr.ch.evil.test/"} {
		u, _ := url.Parse(raw)
		if ValidateURL(u) == nil {
			t.Fatal("unsafe URL", raw)
		}
	}
	for _, raw := range []string{"https://443-1.autopo.st/171/stream/3/", "https://livestreaming-node-4.srg-ssr.ch/srgssr/rsj/mp3/128", "https://itunes.apple.com/search?term=test"} {
		u, _ := url.Parse(raw)
		if err := ValidateURL(u); err != nil {
			t.Fatal(err)
		}
	}
	for _, ip := range []string{"127.0.0.1", "10.1.1.1", "100.64.0.1", "169.254.169.254", "192.168.1.2", "198.18.0.1", "0.0.0.0", "224.0.0.1", "::1", "fc00::1", "fe80::1", "::ffff:127.0.0.1", "2001:db8::1"} {
		if publicIP(netip.MustParseAddr(ip)) {
			t.Fatal("unsafe IP", ip)
		}
	}
	if !publicIP(netip.MustParseAddr("1.1.1.1")) {
		t.Fatal("public IP rejected")
	}
	client := NewClient(0)
	bad, _ := http.NewRequest("GET", "https://127.0.0.1/", nil)
	if err := client.CheckRedirect(bad, []*http.Request{bad}); err == nil {
		t.Fatal("redirect escaped allowlist")
	}
}
func TestICYParsingSkipsPlaceholdersAndHandlesBounds(t *testing.T) {
	s, _ := StationByID("relaxingjazz")
	raw := append(icy("RelaxingJazz - www.relaxingjazz.com"), icy("Miles Davis - So What")...)
	got, err := ReadICY(bytes.NewReader(raw), 4, s)
	if err != nil || got.Artist != "Miles Davis" || got.Title != "So What" || !got.Available {
		t.Fatalf("%+v %v", got, err)
	}
	for _, interval := range []int{0, -1, 1048577} {
		if _, err := ReadICY(strings.NewReader(""), interval, s); err == nil {
			t.Fatal("invalid interval")
		}
	}
	if _, err := ReadICY(bytes.NewReader(icy("Artist - Song")[:9]), 4, s); err == nil {
		t.Fatal("truncated block accepted")
	}
	if _, err := ReadICY(bytes.NewReader(append([]byte("abcd"), 0)), 4, s); err == nil {
		t.Fatal("absent metadata accepted")
	}
}
func TestMetadataCacheStaleExpiryAndArtworkFailure(t *testing.T) {
	dir := t.TempDir()
	s, _ := StationByID("jazz24")
	now := time.Unix(1000, 0)
	fail := false
	requests := 0
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "itunes.apple.com" {
			return nil, fmt.Errorf("artwork offline")
		}
		requests++
		if fail {
			return nil, fmt.Errorf("station offline")
		}
		if r.Header.Get("Icy-MetaData") != "1" {
			t.Error("ICY request missing")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Icy-Metaint": []string{"4"}}, Body: io.NopCloser(bytes.NewReader(icy("Miles Davis - So What")))}, nil
	})}
	a := NowPlaying(context.Background(), client, s, dir, now)
	b := NowPlaying(context.Background(), client, s, dir, now.Add(time.Second))
	if !a.Available || a.AlbumArt != "" || b.Title != "So What" || requests != 1 {
		t.Fatalf("cache/art failure %+v %+v %d", a, b, requests)
	}
	fail = true
	stale := NowPlaying(context.Background(), client, s, dir, now.Add(10*time.Second))
	if !stale.Stale || !stale.Available {
		t.Fatal(stale)
	}
	expired := NowPlaying(context.Background(), client, s, dir, now.Add(121*time.Second))
	if expired.Available || expired.Stale {
		t.Fatal(expired)
	}
}
func TestArtworkSelectionRejectsWrongSongAndUpgradesImage(t *testing.T) {
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("term") != "Miles Davis So What" {
			t.Fatal(r.URL)
		}
		data := map[string]any{"results": []map[string]string{{"artistName": "Other", "trackName": "Other", "artworkUrl100": "https://is1-ssl.mzstatic.com/a/100x100bb.jpg"}, {"artistName": "Miles Davis", "trackName": "So What", "artworkUrl100": "https://is1-ssl.mzstatic.com/b/100x100bb.jpg", "collectionName": "Kind of Blue"}}}
		b, _ := json.Marshal(data)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b))}, nil
	})}
	a, err := lookupArtwork(context.Background(), client, "Miles Davis", "So What")
	if err != nil || a.AlbumArt != "https://is1-ssl.mzstatic.com/b/300x300bb.jpg" || a.AlbumName != "Kind of Blue" {
		t.Fatalf("%+v %v", a, err)
	}
}

func TestMusicNormalizationPreservesAccentInsensitiveMatching(t *testing.T) {
	if normalize("Beyoncé — DÉJÀ VU") != "beyoncedejavu" || normalize("Straße") != "strasse" {
		t.Fatal("music normalization lost Unicode compatibility")
	}
}

func TestSlowArtworkDoesNotBlockAnotherStation(t *testing.T) {
	dir := t.TempDir()
	entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer close(release)
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "itunes.apple.com" {
			if strings.HasPrefix(r.URL.Query().Get("term"), "Slow") {
				close(entered)
				<-release
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"results":[]}`))}, nil
		}
		artist := "Fast"
		if r.URL.Host == "443-1.autopo.st" {
			artist = "Slow"
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Icy-Metaint": []string{"4"}}, Body: io.NopCloser(bytes.NewReader(icy(artist + " - Song")))}, nil
	})}
	slow, _ := StationByID("relaxingjazz")
	fast, _ := StationByID("jazz24")
	go NowPlaying(context.Background(), client, slow, dir, time.Now())
	<-entered
	go func() { defer close(finished); NowPlaying(context.Background(), client, fast, dir, time.Now()) }()
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("another station waited for slow artwork")
	}
}
