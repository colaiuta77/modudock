// 인증된 라디오 경로의 권한, 스트림 취소와 연결 제한을 검증한다.
package core

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func installRadio(t *testing.T, c *client) {
	t.Helper()
	m, z := localFixture(t, c, false)
	raw, err := os.ReadFile(m)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	json.Unmarshal(raw, &manifest)
	manifest["id"] = "jazzradio"
	manifest["menus"] = []any{}
	manifest["resources"] = []map[string]any{{"id": "radio", "methods": []string{"GET"}, "timeout_seconds": 10, "input_schema": map[string]any{"type": "object"}}}
	raw, _ = json.Marshal(manifest)
	os.WriteFile(m, raw, 0600)
	if _, err = c.s.InstallLocal(context.Background(), m, z); err != nil {
		t.Fatal(err)
	}
	c.s.options.WebFS = fstest.MapFS{"jazzradio/vendor/mpg123-decoder.min.js": {Data: []byte("decoder")}, "jazzradio/pcm_probe.html": {Data: []byte("probe")}, "jazzradio/index.html": {Data: []byte("player")}}
}
func TestRadioAuthenticationQueriesAndAssets(t *testing.T) {
	c := newClient(t)
	base := "/api/v1/jazzradio/data"
	for _, path := range []string{base, base + "?decoder=1", base + "?pcm_test=1", "/jazzradio/index.html"} {
		status(t, c.request("GET", path, ""), 401)
	}
	c.login("admin")
	status(t, c.request("GET", base, ""), 404)
	installRadio(t, c)
	for _, q := range []string{"?url=http://127.0.0.1", "?stream=1&station=bad", "?station=jazz24&station=jazz24", "?decoder=1&station=jazz24", "?stream=0", "?decoder=1&pcm_test=1"} {
		status(t, c.request("GET", base+q, ""), 400)
	}
	for _, test := range []struct{ path, want string }{{base + "?decoder=1", "decoder"}, {base + "?pcm_test=1", "probe"}, {"/jazzradio/index.html", "player"}} {
		w := c.request("GET", test.path, "")
		status(t, w, 200)
		if w.Body.String() != test.want {
			t.Fatal(w.Body.String())
		}
	}
	w := c.request("GET", base, "")
	status(t, w, 200)
	if !strings.Contains(w.Body.String(), `"message":"hello"`) {
		t.Fatal(w.Body.String())
	}
	status(t, c.request("PUT", "/api/v1/plugins/jazzradio/state", `{"enabled":false}`), 200)
	for _, p := range []string{base, base + "?stream=1&station=jazz24", base + "?decoder=1", "/jazzradio/index.html"} {
		status(t, c.request("GET", p, ""), 404)
	}
}
func TestRadioRelayCopiesOnlyAudioAndReleasesSlot(t *testing.T) {
	c := newClient(t)
	c.login("admin")
	installRadio(t, c)
	base := "/api/v1/jazzradio/data?stream=1&station=jazz24"
	contentType := "text/html"
	calls := 0
	c.s.radioHTTP = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != "https://knkx-live-a.edge.audiocdn.com/6285_128k" || r.Header.Get("Icy-MetaData") != "0" || r.Header.Get("Cookie") != "" {
			t.Fatal(r)
		}
		response := responseFixture(r, 200, []byte("MP3"))
		response.Header.Set("Content-Type", contentType)
		return response, nil
	})}
	status(t, c.request("GET", base, ""), 502)
	contentType = "audio/mpeg"
	w := c.request("GET", base, "")
	status(t, w, 200)
	if w.Body.String() != "MP3" || len(c.s.radioSlots) != 0 {
		t.Fatal(w.Body.String())
	}
	for i := 0; i < cap(c.s.radioSlots); i++ {
		c.s.radioSlots <- struct{}{}
	}
	status(t, c.request("GET", base, ""), 429)
	if calls != 2 {
		t.Fatal("busy request reached network")
	}
	for len(c.s.radioSlots) > 0 {
		<-c.s.radioSlots
	}
}
func TestRadioRelayCancelledOnLogoutDisableAndDisconnect(t *testing.T) {
	for _, action := range []string{"logout", "disable", "disconnect"} {
		t.Run(action, func(t *testing.T) {
			c := newClient(t)
			c.login("admin")
			installRadio(t, c)
			closed := make(chan struct{})
			entered := make(chan struct{})
			c.s.radioHTTP = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				reader, writer := io.Pipe()
				go func() {
					defer close(closed)
					defer writer.Close()
					writer.Write([]byte("MP3"))
					close(entered)
					<-r.Context().Done()
				}()
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"audio/mpeg"}}, Body: reader}, nil
			})}
			srv := httptest.NewServer(c.s.Handler())
			defer srv.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/v1/jazzradio/data?stream=1&station=jazz24", nil)
			req.AddCookie(c.cookie)
			response, err := srv.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			<-entered
			switch action {
			case "logout":
				status(t, c.request("POST", "/api/v1/auth/logout", `{}`), 204)
			case "disable":
				status(t, c.request("PUT", "/api/v1/plugins/jazzradio/state", `{"enabled":false}`), 200)
			default:
				cancel()
			}
			select {
			case <-closed:
			case <-time.After(3 * time.Second):
				t.Fatal("upstream remained connected")
			}
		})
	}
}
func TestRadioAssetsCannotTraverse(t *testing.T) {
	c := newClient(t)
	c.login("admin")
	installRadio(t, c)
	status(t, c.request("GET", "/jazzradio/missing.js", ""), 404)
	if _, err := os.Stat(filepath.Join(c.s.dataDir, "unexpected")); err == nil {
		t.Fatal("unexpected write")
	}
}

func TestRadioUsesExistingPluginReadTokenScope(t *testing.T) {
	c := newClient(t)
	c.login("admin")
	installRadio(t, c)
	reader := &client{t: t, s: c.s, bearer: token(t, c, "plugins:read")}
	status(t, reader.request("GET", "/api/v1/jazzradio/data?decoder=1", ""), 200)
	limited := &client{t: t, s: c.s, bearer: token(t, c, "status:read")}
	status(t, limited.request("GET", "/api/v1/jazzradio/data?decoder=1", ""), 403)
}

func TestRadioEncodedAssetsCannotBypassGuards(t *testing.T) {
	files := fstest.MapFS{"index.html": {Data: []byte("console")}, "jazzradio/style.css": {Data: []byte("radio style")}, "jazzradio/vendor/mpg123-decoder.min.js": {Data: []byte("decoder")}}
	s, err := Open(t.TempDir(), Options{Version: "test", WebFS: files})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.CreateAdmin("admin", password); err != nil {
		t.Fatal(err)
	}
	c := &client{t: t, s: s}
	installRadio(t, c)
	s.options.WebFS = files
	for _, state := range []string{"logged_out", "active", "disabled"} {
		if state == "active" {
			c.login("admin")
		}
		if state == "disabled" {
			status(t, c.request("PUT", "/api/v1/plugins/jazzradio/state", `{"enabled":false}`), 200)
		}
		want := map[string]int{"logged_out": 401, "active": 200, "disabled": 404}[state]
		for _, method := range []string{"GET", "HEAD"} {
			status(t, c.request(method, "/jazzradio/style.css", ""), want)
			for _, target := range []string{"/jazzradio%2fstyle.css", "/%6aazzradio%2Fstyle.css", "/jazzradio%2Fvendor%2fmpg123-decoder.min.js", "/other%2f..%2fjazzradio%2fstyle.css"} {
				t.Run(state+method+target, func(t *testing.T) {
					status(t, c.request(method, target, ""), 404)
				})
			}
		}
	}
}
