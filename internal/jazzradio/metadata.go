// ICY 곡 정보와 iTunes 앨범 정보를 제한된 시간과 캐시로 조회한다.
package jazzradio

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/gofrs/flock"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Playing struct {
	Available   bool   `json:"available"`
	StationID   string `json:"station_id"`
	StationName string `json:"station_name"`
	Artist      string `json:"artist"`
	Title       string `json:"title"`
	Raw         string `json:"raw"`
	Stale       bool   `json:"stale"`
	AlbumArt    string `json:"album_art"`
	AlbumName   string `json:"album_name"`
	ArtSource   string `json:"art_source"`
}

var titlePattern = regexp.MustCompile(`(?s)StreamTitle='(.*?)';`)

func ReadICY(r io.Reader, interval int, station Station) (Playing, error) {
	empty := Playing{StationID: station.ID, StationName: station.Name}
	if interval <= 0 || interval > 1<<20 {
		return empty, errors.New("invalid ICY interval")
	}
	for i := 0; i < 4; i++ {
		if _, err := io.CopyN(io.Discard, r, int64(interval)); err != nil {
			return empty, err
		}
		length := []byte{0}
		if _, err := io.ReadFull(r, length); err != nil {
			return empty, err
		}
		if length[0] == 0 {
			continue
		}
		block := make([]byte, int(length[0])*16)
		if _, err := io.ReadFull(r, block); err != nil {
			return empty, err
		}
		text := strings.TrimRight(string(block), "\x00")
		if !utf8.ValidString(text) {
			runes := make([]rune, len(text))
			for i, b := range []byte(text) {
				runes[i] = rune(b)
			}
			text = string(runes)
		}
		match := titlePattern.FindStringSubmatch(text)
		if len(match) < 2 {
			continue
		}
		raw := strings.TrimSpace(match[1])
		if raw == "" {
			continue
		}
		homepage, _ := url.Parse(station.Homepage)
		if strings.Contains(strings.ReplaceAll(strings.ToLower(raw), "www.", ""), strings.TrimPrefix(homepage.Hostname(), "www.")) {
			continue
		}
		artist, title, split := strings.Cut(raw, " - ")
		if !split {
			title = artist
			artist = ""
		}
		artist = strings.TrimSpace(artist)
		title = strings.TrimSpace(title)
		if normalize(artist) == normalize(station.Name) && (strings.Contains(strings.ToLower(title), "stream") || strings.HasPrefix(title, "http") || strings.HasPrefix(title, "www.")) {
			continue
		}
		return Playing{Available: true, StationID: station.ID, StationName: station.Name, Artist: artist, Title: title, Raw: raw}, nil
	}
	return empty, errors.New("no ICY title")
}

type metadataCache struct {
	Checked time.Time `json:"checked"`
	Success time.Time `json:"success"`
	Data    Playing   `json:"data"`
}

func readCache(path string, target any) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	_ = json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(target)
}
func writeCache(path string, data any) {
	raw, err := json.Marshal(data)
	if err != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".radio-cache-")
	if err != nil {
		return
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(raw); err != nil {
		f.Close()
		return
	}
	if f.Close() != nil {
		return
	}
	_ = os.Rename(name, path)
}
func NowPlaying(ctx context.Context, client *http.Client, station Station, dir string, now time.Time) Playing {
	empty := Playing{StationID: station.ID, StationName: station.Name}
	if dir == "" || os.MkdirAll(dir, 0700) != nil {
		return fetchMetadata(ctx, client, station)
	}
	lock := flock.New(filepath.Join(dir, station.ID+".lock"))
	locked, err := lock.TryLockContext(ctx, 25*time.Millisecond)
	if err != nil || !locked {
		return empty
	}
	defer lock.Unlock()
	path := filepath.Join(dir, station.ID+".json")
	var cached metadataCache
	readCache(path, &cached)
	if age := now.Sub(cached.Checked); age >= 0 && age < 8*time.Second {
		return cached.Data
	}
	data := fetchMetadata(ctx, client, station)
	if data.Available {
		art := cachedArtwork(ctx, client, dir, data.Artist, data.Title, now)
		data.AlbumArt = art.AlbumArt
		data.AlbumName = art.AlbumName
		data.ArtSource = art.ArtSource
		cached.Success = now
	} else if cached.Data.Available && now.Sub(cached.Success) < 120*time.Second && !now.Before(cached.Success) {
		data = cached.Data
		data.Stale = true
	}
	cached.Checked = now
	cached.Data = data
	writeCache(path, cached)
	return data
}
func fetchMetadata(ctx context.Context, client *http.Client, station Station) Playing {
	empty := Playing{StationID: station.ID, StationName: station.Name}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", station.StreamURL, nil)
	if err != nil {
		return empty
	}
	req.Header.Set("Icy-MetaData", "1")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("User-Agent", "ModuDock-JazzRadio/"+Version)
	response, err := client.Do(req)
	if err != nil {
		return empty
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return empty
	}
	interval, _ := strconv.Atoi(response.Header.Get("icy-metaint"))
	data, err := ReadICY(response.Body, interval, station)
	if err != nil {
		return empty
	}
	return data
}

type artwork struct {
	AlbumArt  string `json:"album_art"`
	AlbumName string `json:"album_name"`
	ArtSource string `json:"art_source"`
}
type artEntry struct {
	Expires time.Time `json:"expires"`
	Data    artwork   `json:"data"`
}

func cachedArtwork(ctx context.Context, client *http.Client, dir, artist, title string, now time.Time) artwork {
	if artist == "" || title == "" {
		return artwork{}
	}
	path := filepath.Join(dir, "artwork.json")
	key := normalize(artist) + "|" + normalize(title)
	lock := flock.New(filepath.Join(dir, "artwork.lock"))
	ok, err := lock.TryLockContext(ctx, 25*time.Millisecond)
	if err != nil || !ok {
		return artwork{}
	}
	cache := map[string]artEntry{}
	readCache(path, &cache)
	_ = lock.Unlock()
	if entry, ok := cache[key]; ok && entry.Expires.After(now) {
		return entry.Data
	}
	data, _ := lookupArtwork(ctx, client, artist, title)
	ok, err = lock.TryLockContext(ctx, 25*time.Millisecond)
	if err != nil || !ok {
		return data
	}
	defer lock.Unlock()
	readCache(path, &cache)
	if cache == nil {
		cache = map[string]artEntry{}
	}
	ttl := time.Hour
	if data.AlbumArt == "" {
		ttl = 10 * time.Minute
	}
	for key, entry := range cache {
		if !entry.Expires.After(now) {
			delete(cache, key)
		}
	}
	if len(cache) >= 512 {
		var oldest string
		var expiry time.Time
		for k, v := range cache {
			if oldest == "" || v.Expires.Before(expiry) {
				oldest = k
				expiry = v.Expires
			}
		}
		delete(cache, oldest)
	}
	cache[key] = artEntry{now.Add(ttl), data}
	writeCache(path, cache)
	return data
}
func normalize(s string) string {
	s = cases.Fold().String(norm.NFKD.String(s))
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func similarity(a, b string) float64 {
	// 가장 긴 공통 부분을 재귀적으로 비교해 원본 SequenceMatcher의 음악 제목 점수를 유지한다.
	ar, br := []rune(a), []rune(b)
	if len(ar)+len(br) == 0 {
		return 1
	}
	var matches func([]rune, []rune) int
	matches = func(a, b []rune) int {
		best, ai, bi := 0, 0, 0
		previous := make([]int, len(b)+1)
		for i := range a {
			row := make([]int, len(b)+1)
			for j := range b {
				if a[i] == b[j] {
					row[j+1] = previous[j] + 1
				}
				if row[j+1] > best {
					best = row[j+1]
					ai, bi = i-best+1, j-best+1
				}
			}
			previous = row
		}
		if best == 0 {
			return 0
		}
		return best + matches(a[:ai], b[:bi]) + matches(a[ai+best:], b[bi+best:])
	}
	return float64(2*matches(ar, br)) / float64(len(ar)+len(br))
}

var artSize = regexp.MustCompile(`/\d+x\d+bb\.`)

func lookupArtwork(ctx context.Context, client *http.Client, artist, title string) (artwork, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	query := url.Values{"term": {artist + " " + title}, "media": {"music"}, "entity": {"song"}, "limit": {"8"}, "country": {"US"}}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://itunes.apple.com/search?"+query.Encode(), nil)
	response, err := client.Do(req)
	if err != nil {
		return artwork{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return artwork{}, errors.New("artwork unavailable")
	}
	var payload struct {
		Results []struct {
			Artist string `json:"artistName"`
			Title  string `json:"trackName"`
			Image  string `json:"artworkUrl100"`
			Album  string `json:"collectionName"`
		} `json:"results"`
	}
	if err = json.NewDecoder(io.LimitReader(response.Body, 256<<10)).Decode(&payload); err != nil {
		return artwork{}, err
	}
	wantedArtist, wantedTitle := normalize(artist), normalize(title)
	bestScore := 54.999
	var best artwork
	for _, item := range payload.Results {
		if len(item.Artist) > 1024 || len(item.Title) > 1024 || len(artist) > 1024 || len(title) > 1024 {
			continue
		}
		a, t := normalize(item.Artist), normalize(item.Title)
		if wantedTitle == "" || t == "" || item.Image == "" {
			continue
		}
		score := similarity(wantedTitle, t) * 40
		if wantedTitle == t {
			score = 70
		} else if strings.Contains(wantedTitle, t) || strings.Contains(t, wantedTitle) {
			score = 50
		}
		if wantedArtist == "" {
			score += 20
		} else if wantedArtist == a {
			score += 30
		} else if a != "" && (strings.Contains(a, wantedArtist) || strings.Contains(wantedArtist, a)) {
			score += 24
		} else {
			score += similarity(wantedArtist, a) * 20
		}
		u, e := url.Parse(item.Image)
		if e != nil || u.Scheme != "https" || u.User != nil || !strings.HasSuffix(u.Hostname(), ".mzstatic.com") {
			continue
		}
		if score > bestScore {
			bestScore = score
			best = artwork{artSize.ReplaceAllString(item.Image, "/300x300bb."), item.Album, "iTunes"}
		}
	}
	return best, nil
}
