// 실제 SQLite와 프로토콜로 세일 게시 및 기존 데이터 호환을 검증한다.
package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func call(t *testing.T, dir, operation, resource, method string, input map[string]any) map[string]any {
	t.Helper()
	req := map[string]any{"protocol_version": 1, "operation": operation, "resource": resource, "method": method, "task_id": resource, "input": input, "settings": map[string]any{}, "data_dir": dir, "run_id": "run-" + resource}
	raw, _ := json.Marshal(req)
	var out bytes.Buffer
	if err := run(bytes.NewReader(raw), &out, nil); err != nil {
		t.Fatal(err)
	}
	var event struct {
		Result map[string]any `json:"result"`
	}
	if err := json.Unmarshal(out.Bytes(), &event); err != nil {
		t.Fatal(err)
	}
	return event.Result
}
func data(t *testing.T, result map[string]any) map[string]any {
	t.Helper()
	if result["status"] != float64(200) {
		t.Fatalf("unexpected response %v", result)
	}
	return result["data"].(map[string]any)
}
func draft(t *testing.T, dir, text string) map[string]any {
	t.Helper()
	return data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"sale_date": "2026-10-30", "title": "내일 할인", "raw_text": text}))
}
func publish(t *testing.T, dir string, b map[string]any) map[string]any {
	t.Helper()
	return call(t, dir, "task", "publish", "", map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]})
}

func TestHealthHasNoDatabaseSideEffects(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "absent")
	got := call(t, dir, "health", "", "", map[string]any{})
	if got["healthy"] != true {
		t.Fatal(got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("health wrote plugin data")
	}
}
func TestPublishKeepsAndroidContractAndExcludesDrafts(t *testing.T) {
	dir := t.TempDir()
	text := "★특급세일★\n○야채\n- 파프리카 3개  3,980"
	b := draft(t, dir, text)
	if got := call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}); got["status"] != float64(404) {
		t.Fatal(got)
	}
	got := publish(t, dir, b)
	if got["push_status"] != "skipped" {
		t.Fatal(got)
	}
	public := data(t, call(t, dir, "resource", "sales-public", "GET", map[string]any{"date": "2026-10-30", "store_id": "main"}))
	if public["content_text"] != text || public["version"] != float64(1) || public["sale_date"] != "2026-10-30" || public["store_name"] != "우리동네마트" {
		t.Fatal(public)
	}
	for _, key := range []string{"raw_text", "created_by", "push_delivery", "fcm_service_account_file"} {
		if _, ok := public[key]; ok {
			t.Fatalf("leaked %s", key)
		}
	}
	if got := call(t, dir, "resource", "sales-public", "GET", map[string]any{"date": "2026-10-29"}); got["status"] != float64(404) {
		t.Fatal("future sale leaked into today")
	}
}
func TestEditRepublishAndExpirePreviousSameDate(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "사과 1,000")
	publish(t, dir, b)
	b = data(t, call(t, dir, "resource", "sales", "GET", map[string]any{"id": b["id"]}))
	saved := data(t, call(t, dir, "resource", "sales", "PUT", map[string]any{"id": b["id"], "version": b["version"], "updated_at": b["updated_at"], "sale_date": "2026-10-30", "title": "추가 할인", "raw_text": "사과 1,000\n배 2,000"}))
	if saved["status"] != "draft" || saved["version"] != float64(1) {
		t.Fatal(saved)
	}
	publish(t, dir, saved)
	p := data(t, call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}))
	if p["version"] != float64(2) {
		t.Fatal(p)
	}
	next := draft(t, dir, "새 행사")
	publish(t, dir, next)
	if got := call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}); got["status"] != float64(404) {
		t.Fatal(got)
	}
	if got := call(t, dir, "resource", "sales", "DELETE", map[string]any{"id": next["id"]}); got["status"] != float64(409) {
		t.Fatal("deleted published sale")
	}
}
func TestStalePublishAndInputValidation(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "유효한 내용")
	draftInput := map[string]any{"id": b["id"], "version": b["version"], "updated_at": b["updated_at"], "sale_date": "2026-10-30", "title": "수정", "raw_text": "바뀐 내용"}
	data(t, call(t, dir, "resource", "sales", "PUT", draftInput))
	req := request{ProtocolVersion: 1, Operation: "task", TaskID: "publish", Input: map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]}, Settings: map[string]any{}, DataDir: dir, RunID: "stale"}
	if _, err := handle(req, nil); err == nil {
		t.Fatal("stale publish accepted")
	}
	for _, input := range []map[string]any{{"sale_date": "bad", "title": "x", "raw_text": "x"}, {"sale_date": "2026-02-30", "title": "x", "raw_text": "x"}, {"sale_date": "2026-10-30", "title": "x", "raw_text": " "}, {"sale_date": "2026-10-30", "title": "x", "raw_text": strings.Repeat("가", 50001)}} {
		if got := call(t, dir, "resource", "sales", "POST", input); got["status"] != float64(400) {
			t.Fatal(got)
		}
	}
	b = draft(t, dir, strings.Repeat("가", 50000))
	publish(t, dir, b)
	if got := data(t, call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]})); got["content_text"] != strings.Repeat("가", 50000) {
		t.Fatal("text truncated")
	}
	list := data(t, call(t, dir, "resource", "sales", "GET", map[string]any{}))
	for _, row := range list["items"].([]any) {
		if _, ok := row.(map[string]any)["raw_text"]; ok {
			t.Fatal("list includes full body")
		}
	}
}
func TestStaleSaveCannotOverwriteNewerDraftOrPublication(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "원본")
	input := map[string]any{"id": b["id"], "version": b["version"], "updated_at": b["updated_at"], "sale_date": b["sale_date"], "title": b["title"], "raw_text": "최신 내용"}
	fresh := data(t, call(t, dir, "resource", "sales", "PUT", input))
	input["raw_text"] = "오래된 탭"
	if got := call(t, dir, "resource", "sales", "PUT", input); got["status"] != float64(409) {
		t.Fatalf("stale draft overwrite accepted: %v", got)
	}
	publish(t, dir, fresh)
	input["updated_at"] = fresh["updated_at"]
	if got := call(t, dir, "resource", "sales", "PUT", input); got["status"] != float64(409) {
		t.Fatalf("stale publication overwrite accepted: %v", got)
	}
	got := data(t, call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}))
	if got["content_text"] != "최신 내용" {
		t.Fatal(got)
	}
}

func TestImportPreservesSourceAndRefusesOverwrite(t *testing.T) {
	old := t.TempDir()
	b := draft(t, old, "기존 게시물")
	publish(t, old, b)
	target := filepath.Join(t.TempDir(), "import")
	if err := importDatabase(filepath.Join(old, "sales.db"), target); err != nil {
		t.Fatal(err)
	}
	got := data(t, call(t, target, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}))
	if got["content_text"] != "기존 게시물" {
		t.Fatal(got)
	}
	if err := importDatabase(filepath.Join(old, "sales.db"), target); err == nil {
		t.Fatal("overwrote existing database")
	}
	if err := importDatabase(filepath.Join(old, "missing.db"), t.TempDir()); err == nil {
		t.Fatal("accepted missing source")
	}
}

func TestPublishedButNotYetSentHasRecoverablePendingState(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "세일")
	db, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := publishBatch(db, map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]}, "우리동네마트")
	if err != nil {
		t.Fatal(err)
	}
	var state string
	if err = db.QueryRow("SELECT status FROM push_deliveries WHERE batch_id=? AND version=?", p.ID, p.Version).Scan(&state); err != nil || state != "pending" {
		t.Fatalf("unrecoverable publication %s %v", state, err)
	}
	if state, err = notify(db, map[string]any{}, p, nil); err != nil || state != "skipped" {
		t.Fatalf("%s %v", state, err)
	}
}
