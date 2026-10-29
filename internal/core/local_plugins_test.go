// 오프라인 설치와 세일 공개 경로의 권한·체크섬 경계를 검증한다.
package core

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func localFixture(t *testing.T, c *client, sale bool) (string, string) {
	t.Helper()
	m, archive := githubFixture(t, c.s)
	if sale {
		m["id"] = "local-mart-sale"
		m["resources"] = []map[string]any{{"id": "sales-public", "methods": []string{"GET"}, "input_schema": map[string]any{"type": "object"}, "timeout_seconds": 5}}
		m["menus"] = []any{}
	}
	dir := t.TempDir()
	manifest := filepath.Join(dir, "modudock.json")
	zip := filepath.Join(dir, "plugin.zip")
	raw, _ := json.Marshal(m)
	if err := os.WriteFile(manifest, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zip, archive, 0600); err != nil {
		t.Fatal(err)
	}
	c.s.pluginHTTP = &http.Client{Transport: transportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("offline install accessed network")
		return nil, nil
	})}
	return manifest, zip
}
func TestLocalPluginInstallUsesHealthDigestAndPreservesSettings(t *testing.T) {
	c := newClient(t)
	m, z := localFixture(t, c, false)
	p, err := c.s.InstallLocal(context.Background(), m, z)
	if err != nil {
		t.Fatal(err)
	}
	c.login("admin")
	status(t, c.request("PUT", "/api/v1/plugins/hello/settings", `{"token":"keep"}`), 200)
	next, err := c.s.InstallLocal(context.Background(), m, z)
	if err != nil || next.ActiveReleaseID == p.ActiveReleaseID {
		t.Fatalf("%+v %v", next, err)
	}
	settings, err := c.s.settings("hello")
	if err != nil || settings["token"] != "keep" {
		t.Fatal("lost settings")
	}
	if err = os.WriteFile(z, []byte("tampered"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = c.s.InstallLocal(context.Background(), m, z); err == nil {
		t.Fatal("accepted corrupt artifact")
	}
	active, _ := c.s.plugin("hello")
	if active.ActiveReleaseID != next.ActiveReleaseID {
		t.Fatal("failed update changed active release")
	}
}
func TestSalePublicCompatibilityRouteIsReadOnlyAndOptedIn(t *testing.T) {
	c := newClient(t)
	m, z := localFixture(t, c, true)
	if _, err := c.s.InstallLocal(t.Context(), m, z); err != nil {
		t.Fatal(err)
	}
	get := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		w := httptest.NewRecorder()
		c.s.Handler().ServeHTTP(w, r)
		return w
	}
	base := "/api/public/plugins/local-mart-sale/resources/sales"
	w := get("GET", base+"/today?date=2026-10-30&store_id=main")
	status(t, w, 200)
	if !strings.Contains(w.Body.String(), `"content_text":"fixture"`) {
		t.Fatal(w.Body.String())
	}
	status(t, get("GET", base+"/batches/sale-1"), 200)
	status(t, get("GET", base+"/today?mode=admin"), 400)
	status(t, get("POST", base+"/today"), 405)
	status(t, get("GET", base+"/batches"), 404)
	status(t, get("GET", "/api/v1/plugins/local-mart-sale/resources/sales-public"), 401)
	if _, err := c.s.db.Exec("UPDATE plugins SET state='disabled' WHERE id='local-mart-sale'"); err != nil {
		t.Fatal(err)
	}
	status(t, get("GET", base+"/today"), 404)
}
func TestSalePublicRouteRequiresPublicResourceDeclaration(t *testing.T) {
	c := newClient(t)
	m, z := localFixture(t, c, false)
	raw, _ := os.ReadFile(m)
	raw = []byte(strings.ReplaceAll(string(raw), `"id":"hello"`, `"id":"local-mart-sale"`))
	os.WriteFile(m, raw, 0600)
	if _, err := c.s.InstallLocal(t.Context(), m, z); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/api/public/plugins/local-mart-sale/resources/sales/today", nil)
	w := httptest.NewRecorder()
	c.s.Handler().ServeHTTP(w, r)
	status(t, w, 404)
}
func TestRunnerAcceptsFullKoreanSaleButBoundsInput(t *testing.T) {
	exe := helperExecutable(t)
	r := pluginRequest{ProtocolVersion: 1, Operation: "resource", Input: map[string]any{"raw_text": strings.Repeat("가", 50000)}, Settings: map[string]any{}}
	if _, err := runPlugin(t.Context(), exe, r, nil, nil); err != nil {
		t.Fatal(err)
	}
	r.Input["raw_text"] = strings.Repeat("x", 512<<10)
	if _, err := runPlugin(t.Context(), exe, r, nil, nil); err == nil {
		t.Fatal("unbounded request")
	}
}
