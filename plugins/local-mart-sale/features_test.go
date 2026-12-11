// 품목 저장, 예약 게시, 매장명 고정, 게시 내리기, 발송 불명 해제와 v1 데이터 마이그레이션을 검증한다.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func callWith(t *testing.T, dir, operation, name, method string, input, settings map[string]any) map[string]any {
	t.Helper()
	req := map[string]any{"protocol_version": 1, "operation": operation, "resource": name, "method": method, "task_id": name, "input": input, "settings": settings, "data_dir": dir}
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
func items(v any) []any { list, _ := v.([]any); return list }

func TestItemsSaveReplaceAndPublishToAndroid(t *testing.T) {
	dir := t.TempDir()
	created := data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"sale_date": "2026-12-12", "title": "주말 특가", "raw_text": "원문", "items": []any{
		map[string]any{"name": "사과", "regular_price": 5000, "sale_price": 3900, "unit": "1봉", "note": "국산"},
		map[string]any{"name": "우유", "regular_price": nil, "sale_price": 2500},
	}}))
	if got := items(created["items"]); len(got) != 2 || got[0].(map[string]any)["name"] != "사과" || got[1].(map[string]any)["regular_price"] != nil {
		t.Fatalf("items not stored in order: %v", created["items"])
	}
	edited := data(t, call(t, dir, "resource", "sales", "PUT", map[string]any{"id": created["id"], "version": created["version"], "updated_at": created["updated_at"], "sale_date": "2026-12-12", "title": "주말 특가", "raw_text": "원문 수정", "items": []any{map[string]any{"name": "배", "sale_price": 4000}}}))
	if got := items(edited["items"]); len(got) != 1 || got[0].(map[string]any)["name"] != "배" {
		t.Fatalf("items not replaced: %v", edited["items"])
	}
	kept := data(t, call(t, dir, "resource", "sales", "PUT", map[string]any{"id": edited["id"], "version": edited["version"], "updated_at": edited["updated_at"], "sale_date": "2026-12-12", "title": "주말 특가", "raw_text": "원문 재수정"}))
	if len(items(kept["items"])) != 1 {
		t.Fatal("a save without items must keep existing items")
	}
	publish(t, dir, kept)
	public := data(t, call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": kept["id"]}))
	if got := items(public["items"]); len(got) != 1 || got[0].(map[string]any)["sale_price"] != float64(4000) {
		t.Fatalf("public items %v", public["items"])
	}
	for _, bad := range []any{
		[]any{map[string]any{"name": "", "sale_price": 1}},
		[]any{map[string]any{"name": "가격없음"}},
		[]any{map[string]any{"name": "음수", "sale_price": -1}},
		[]any{map[string]any{"name": "소수", "sale_price": 1.5}},
	} {
		res := call(t, dir, "resource", "sales", "POST", map[string]any{"sale_date": "2026-12-12", "title": "x", "raw_text": "x", "items": bad})
		if res["status"] != float64(400) {
			t.Fatalf("accepted bad items %v: %v", bad, res)
		}
	}
}
func TestScheduledDraftPublishesOnlyWhenDueAndSaveCancelsIt(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "예약 원문")
	at := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Minute)
	scheduled := data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"action": "schedule", "id": b["id"], "version": b["version"], "updated_at": b["updated_at"], "scheduled_at": at.Format(time.RFC3339)}))
	if scheduled["scheduled_at"] != at.Format(scheduleLayout) || scheduled["status"] != "draft" {
		t.Fatalf("not scheduled %v", scheduled)
	}
	if res := call(t, dir, "resource", "sales", "POST", map[string]any{"action": "schedule", "id": b["id"], "version": b["version"], "updated_at": b["updated_at"], "scheduled_at": at.Format(time.RFC3339)}); res["status"] != float64(409) {
		t.Fatal("stale schedule accepted", res)
	}
	if res := call(t, dir, "resource", "sales", "POST", map[string]any{"action": "schedule", "id": b["id"], "version": scheduled["version"], "updated_at": scheduled["updated_at"], "scheduled_at": time.Now().Add(-time.Hour).Format(time.RFC3339)}); res["status"] != float64(400) {
		t.Fatal("past schedule accepted", res)
	}
	db, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if out, err := publishDue(db, map[string]any{}, nil, at.Add(-time.Minute)); err != nil || len(out) != 0 {
		t.Fatalf("published early %v %v", out, err)
	}
	out, err := publishDue(db, map[string]any{"store_name": "한라마트"}, nil, at)
	if list, _ := out["published"].([]map[string]any); err != nil || len(list) != 1 {
		t.Fatalf("due draft not published %v %v", out, err)
	}
	got, _ := findBatch(db, b["id"].(string))
	if got.Status != "published" || got.ScheduledAt != nil || got.StoreName == nil || *got.StoreName != "한라마트" {
		t.Fatalf("%+v", got)
	}
	var push string
	db.QueryRow("SELECT status FROM push_deliveries WHERE batch_id=? AND version=?", got.ID, got.Version).Scan(&push)
	if push != "skipped" {
		t.Fatalf("scheduled publish did not run notification step: %s", push)
	}
	if again, _ := publishDue(db, map[string]any{}, nil, at.Add(time.Hour)); len(again) != 0 {
		t.Fatal("published twice", again)
	}

	other := draft(t, dir, "다른 예약")
	s2 := data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"action": "schedule", "id": other["id"], "version": other["version"], "updated_at": other["updated_at"], "scheduled_at": at.Format(time.RFC3339)}))
	saved := data(t, call(t, dir, "resource", "sales", "PUT", map[string]any{"id": other["id"], "version": s2["version"], "updated_at": s2["updated_at"], "sale_date": "2026-10-30", "title": "변경", "raw_text": "바뀐 원문"}))
	if saved["scheduled_at"] != nil {
		t.Fatal("saving kept an old reservation")
	}
	s3 := data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"action": "schedule", "id": other["id"], "version": saved["version"], "updated_at": saved["updated_at"], "scheduled_at": at.Format(time.RFC3339)}))
	cancelled := data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"action": "unschedule", "id": other["id"], "version": s3["version"], "updated_at": s3["updated_at"]}))
	if cancelled["scheduled_at"] != nil {
		t.Fatal("unschedule failed")
	}
}
func TestStoreNameIsFixedAtPublication(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "원문")
	callWith(t, dir, "task", "publish", "", map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]}, map[string]any{"store_name": "한라마트 본점"})
	got := data(t, callWith(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}, map[string]any{"store_name": "새 이름"}))
	if got["store_name"] != "한라마트 본점" {
		t.Fatalf("store name followed later settings: %v", got["store_name"])
	}
}
func TestWithdrawHidesOnlyPublishedSale(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "원문")
	if res := call(t, dir, "resource", "sales", "POST", map[string]any{"action": "withdraw", "id": b["id"]}); res["status"] != float64(409) {
		t.Fatal("withdrew a draft", res)
	}
	publish(t, dir, b)
	gone := data(t, call(t, dir, "resource", "sales", "POST", map[string]any{"action": "withdraw", "id": b["id"]}))
	if gone["status"] != "expired" || gone["withdrawn_at"] == nil {
		t.Fatal(gone)
	}
	if res := call(t, dir, "resource", "sales-public", "GET", map[string]any{"id": b["id"]}); res["status"] != float64(404) {
		t.Fatal("withdrawn sale still public", res)
	}
}
func TestUnknownDeliveryCanBeResolvedByOperator(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "원문")
	p := publish(t, dir, b)
	db, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	version := p["version"]
	resolve := func(resolution string) map[string]any {
		return call(t, dir, "resource", "sales", "POST", map[string]any{"action": "resolve-delivery", "id": b["id"], "version": version, "resolution": resolution})
	}
	if res := resolve("resend"); res["status"] != float64(409) {
		t.Fatal("resolved a delivery that was not uncertain", res)
	}
	recent := now()
	db.Exec("UPDATE push_deliveries SET status='sending',sent_at=? WHERE batch_id=?", recent, b["id"])
	if res := resolve("resend"); res["status"] != float64(409) {
		t.Fatal("released a send that may still be running", res)
	}
	db.Exec("UPDATE push_deliveries SET status='unknown' WHERE batch_id=?", b["id"])
	data(t, resolve("resend"))
	var status string
	db.QueryRow("SELECT status FROM push_deliveries WHERE batch_id=?", b["id"]).Scan(&status)
	if status != "failed" {
		t.Fatal(status)
	}
	db.Exec("UPDATE push_deliveries SET status='unknown' WHERE batch_id=?", b["id"])
	data(t, resolve("received"))
	db.QueryRow("SELECT status FROM push_deliveries WHERE batch_id=?", b["id"]).Scan(&status)
	if status != "sent" {
		t.Fatal(status)
	}
}
func TestVersionOneDatabaseMigratesInPlaceAndImports(t *testing.T) {
	old := t.TempDir()
	path := filepath.Join(old, "sales.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(schema + "INSERT INTO sale_batches(id,store_id,sale_date,title,raw_text,status,version,created_at,updated_at,published_at) VALUES('legacy','main','2026-10-30','이전 글','이전 원문','published',3,'2026-10-29T00:00:00Z','2026-10-29T00:00:00Z','2026-10-29T00:00:00Z');INSERT INTO sale_items(id,batch_id,name,sale_price,display_order) VALUES('i1','legacy','사과',1000,0);"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	target := filepath.Join(t.TempDir(), "import")
	if err = importDatabase(path, target); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{old, target} {
		got := data(t, callWith(t, dir, "resource", "sales-public", "GET", map[string]any{"id": "legacy"}, map[string]any{"store_name": "설정 이름"}))
		if got["store_name"] != "설정 이름" || len(items(got["items"])) != 1 || got["version"] != float64(3) {
			t.Fatalf("%s: %v", dir, got)
		}
	}
	db, _ = openStore(old)
	defer db.Close()
	var version int
	db.QueryRow("SELECT max(version) FROM schema_version").Scan(&version)
	if version != 2 {
		t.Fatal("not migrated", version)
	}
	if err = migrate(db); err != nil {
		t.Fatal("migration is not repeatable", err)
	}
	if !strings.Contains(schema, "sale_items") {
		t.Fatal("schema fixture")
	}
}
