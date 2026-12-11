// 기존 세일 SQLite 형식을 보존하며 초안·품목·예약·게시·공개 조회와 데이터 가져오기를 처리한다.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const schema = `
CREATE TABLE IF NOT EXISTS schema_version(version INTEGER PRIMARY KEY);
INSERT OR IGNORE INTO schema_version VALUES(1);
CREATE TABLE IF NOT EXISTS sale_batches(id TEXT PRIMARY KEY,store_id TEXT NOT NULL,sale_date TEXT NOT NULL,title TEXT NOT NULL,raw_text TEXT NOT NULL DEFAULT '',status TEXT NOT NULL CHECK(status IN ('draft','published','expired')),version INTEGER NOT NULL DEFAULT 0,created_by TEXT,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,published_at TEXT);
CREATE INDEX IF NOT EXISTS ix_sale_batches_date ON sale_batches(store_id,sale_date,status);
CREATE TABLE IF NOT EXISTS sale_items(id TEXT PRIMARY KEY,batch_id TEXT NOT NULL REFERENCES sale_batches(id) ON DELETE CASCADE,name TEXT NOT NULL,regular_price INTEGER,sale_price INTEGER NOT NULL,unit TEXT NOT NULL DEFAULT '',note TEXT NOT NULL DEFAULT '',display_order INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS ix_sale_items_batch ON sale_items(batch_id,display_order);
CREATE TABLE IF NOT EXISTS push_deliveries(id TEXT PRIMARY KEY,batch_id TEXT NOT NULL REFERENCES sale_batches(id) ON DELETE CASCADE,version INTEGER NOT NULL,topic TEXT NOT NULL,status TEXT NOT NULL,fcm_message_id TEXT,error TEXT,sent_at TEXT NOT NULL,UNIQUE(batch_id,version));`

// Version 2 keeps every version 1 row and only adds nullable columns.
const migrationV2 = `
ALTER TABLE sale_batches ADD COLUMN scheduled_at TEXT;
ALTER TABLE sale_batches ADD COLUMN store_name TEXT;
ALTER TABLE sale_batches ADD COLUMN withdrawn_at TEXT;
CREATE INDEX IF NOT EXISTS ix_sale_batches_due ON sale_batches(status,scheduled_at);
INSERT INTO schema_version VALUES(2);`

const maxItems = 200

type batch struct {
	ID          string  `json:"id"`
	StoreID     string  `json:"store_id"`
	SaleDate    string  `json:"sale_date"`
	Title       string  `json:"title"`
	RawText     string  `json:"raw_text"`
	Status      string  `json:"status"`
	Version     int     `json:"version"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	PublishedAt *string `json:"published_at"`
	ScheduledAt *string `json:"scheduled_at"`
	StoreName   *string `json:"store_name"`
	WithdrawnAt *string `json:"withdrawn_at"`
}

const batchColumns = "id,store_id,sale_date,title,raw_text,status,version,created_at,updated_at,published_at,scheduled_at,store_name,withdrawn_at"

// legacyBatchColumns is what an imported version 1 database must provide.
const legacyBatchColumns = "id,store_id,sale_date,title,raw_text,status,version,created_at,updated_at,published_at"

type scanner interface{ Scan(...any) error }

func scanBatch(row scanner) (batch, error) {
	var b batch
	err := row.Scan(&b.ID, &b.StoreID, &b.SaleDate, &b.Title, &b.RawText, &b.Status, &b.Version, &b.CreatedAt, &b.UpdatedAt, &b.PublishedAt, &b.ScheduledAt, &b.StoreName, &b.WithdrawnAt)
	return b, err
}
func findBatch(db *sql.DB, id string) (batch, error) {
	return scanBatch(db.QueryRow("SELECT "+batchColumns+" FROM sale_batches WHERE id=?", id))
}
func uuid() string {
	var b [16]byte
	_, err := rand.Read(b[:])
	if err != nil {
		panic(err)
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	s := hex.EncodeToString(b[:])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// scheduleLayout is a fixed-width UTC form so stored times compare correctly as text.
const scheduleLayout = "2006-01-02T15:04:05Z"

func openStore(dir string) (*sql.DB, error) {
	if dir == "" {
		return nil, errors.New("data_dir required")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "sales.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA busy_timeout=5000; PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;" + schema); err != nil {
		db.Close()
		return nil, err
	}
	if err = migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	if err = os.Chmod(path, 0600); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// migrate upgrades under an immediate lock so two plugin processes never alter the table twice.
func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("SELECT max(version) FROM schema_version").Scan(&version); err != nil {
		return err
	}
	if version >= 2 {
		return nil
	}
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	if err = conn.QueryRowContext(ctx, "SELECT max(version) FROM schema_version").Scan(&version); err == nil && version < 2 {
		_, err = conn.ExecContext(ctx, migrationV2)
	}
	if err != nil {
		conn.ExecContext(ctx, "ROLLBACK")
		return err
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}
func reply(status int, v any) map[string]any { return map[string]any{"status": status, "data": v} }
func problem(status int, message string) map[string]any {
	return reply(status, map[string]any{"detail": message})
}
func validDate(v string) bool {
	d, err := time.Parse("2006-01-02", v)
	return err == nil && d.Format("2006-01-02") == v
}
func storeName(b batch, settings map[string]any) string {
	if b.StoreName != nil && *b.StoreName != "" {
		return *b.StoreName
	}
	return setting(settings, "store_name", "우리동네마트")
}
func resource(db *sql.DB, r request) map[string]any {
	if r.Resource == "sales-public" {
		if r.Method != "GET" {
			return problem(405, "조회만 허용됩니다.")
		}
		var b batch
		var err error
		if id := text(r.Input, "id"); id != "" {
			b, err = findBatch(db, id)
		} else {
			date := text(r.Input, "date")
			if date == "" {
				date = time.Now().In(time.FixedZone("KST", 9*3600)).Format("2006-01-02")
			}
			if !validDate(date) {
				return problem(400, "날짜 형식을 확인해 주세요.")
			}
			store := setting(r.Input, "store_id", setting(r.Settings, "store_id", "main"))
			b, err = scanBatch(db.QueryRow("SELECT "+batchColumns+" FROM sale_batches WHERE store_id=? AND sale_date=? AND status='published' ORDER BY published_at DESC LIMIT 1", store, date))
		}
		if errors.Is(err, sql.ErrNoRows) || err == nil && b.Status != "published" {
			return problem(404, "게시된 할인 행사가 없습니다.")
		}
		if err != nil {
			return problem(500, "세일 조회에 실패했습니다.")
		}
		items, err := itemRows(db, b.ID)
		if err != nil {
			return problem(500, "품목 조회에 실패했습니다.")
		}
		return reply(200, map[string]any{"id": b.ID, "store_id": b.StoreID, "store_name": storeName(b, r.Settings), "sale_date": b.SaleDate, "title": b.Title, "content_text": b.RawText, "version": b.Version, "published_at": b.PublishedAt, "items": items})
	}
	if r.Resource != "sales" {
		return problem(404, "리소스가 없습니다.")
	}
	switch r.Method {
	case "GET":
		if id := text(r.Input, "id"); id != "" {
			b, err := findBatch(db, id)
			if errors.Is(err, sql.ErrNoRows) {
				return problem(404, "행사가 없습니다.")
			}
			if err != nil {
				return problem(500, "조회에 실패했습니다.")
			}
			return batchView(db, b)
		}
		return listBatches(db, r)
	case "POST":
		if action := text(r.Input, "action"); action != "" {
			return batchAction(db, r, action)
		}
		return saveBatch(db, r)
	case "PUT":
		return saveBatch(db, r)
	case "DELETE":
		result, err := db.Exec("DELETE FROM sale_batches WHERE id=? AND status='draft'", text(r.Input, "id"))
		if err != nil {
			return problem(500, "삭제에 실패했습니다.")
		}
		n, _ := result.RowsAffected()
		if n != 1 {
			return problem(409, "초안만 삭제할 수 있습니다.")
		}
		return reply(200, map[string]bool{"deleted": true})
	default:
		return problem(405, "지원하지 않는 요청입니다.")
	}
}
func batchView(db *sql.DB, b batch) map[string]any {
	items, err := itemRows(db, b.ID)
	if err != nil {
		return problem(500, "품목 조회에 실패했습니다.")
	}
	return reply(200, map[string]any{"id": b.ID, "store_id": b.StoreID, "sale_date": b.SaleDate, "title": b.Title, "raw_text": b.RawText, "status": b.Status, "version": b.Version, "created_at": b.CreatedAt, "updated_at": b.UpdatedAt, "published_at": b.PublishedAt, "scheduled_at": b.ScheduledAt, "store_name": b.StoreName, "withdrawn_at": b.WithdrawnAt, "items": items})
}

type saleItem struct {
	Name         string
	RegularPrice *int
	SalePrice    int
	Unit, Note   string
}

// price accepts a whole number of won from JSON; absent is allowed only when optional.
func price(v any, optional bool) (*int, bool) {
	if v == nil {
		return nil, optional
	}
	f, ok := v.(float64)
	if !ok || f < 0 || f > 1_000_000_000 || f != float64(int(f)) {
		return nil, false
	}
	n := int(f)
	return &n, true
}
func parseItems(raw any) ([]saleItem, string) {
	list, ok := raw.([]any)
	if !ok || len(list) > maxItems {
		return nil, fmt.Sprintf("품목은 %d개 이하 목록이어야 합니다.", maxItems)
	}
	items := make([]saleItem, 0, len(list))
	for i, v := range list {
		m, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Sprintf("%d번째 품목 형식이 올바르지 않습니다.", i+1)
		}
		name := strings.TrimSpace(text(m, "name"))
		unit := strings.TrimSpace(text(m, "unit"))
		note := strings.TrimSpace(text(m, "note"))
		if name == "" || utf8.RuneCountInString(name) > 120 || utf8.RuneCountInString(unit) > 80 || utf8.RuneCountInString(note) > 300 {
			return nil, fmt.Sprintf("%d번째 품목의 이름·단위·설명을 확인해 주세요.", i+1)
		}
		regular, ok := price(m["regular_price"], true)
		if !ok {
			return nil, fmt.Sprintf("%d번째 품목의 정상가는 0 이상의 원 단위 숫자여야 합니다.", i+1)
		}
		sale, ok := price(m["sale_price"], false)
		if !ok {
			return nil, fmt.Sprintf("%d번째 품목의 할인가를 원 단위 숫자로 입력해 주세요.", i+1)
		}
		items = append(items, saleItem{Name: name, RegularPrice: regular, SalePrice: *sale, Unit: unit, Note: note})
	}
	return items, ""
}
func saveBatch(db *sql.DB, r request) map[string]any {
	store := setting(r.Input, "store_id", setting(r.Settings, "store_id", "main"))
	date := text(r.Input, "sale_date")
	title := strings.TrimSpace(text(r.Input, "title"))
	raw := strings.ReplaceAll(strings.ReplaceAll(text(r.Input, "raw_text"), "\r\n", "\n"), "\r", "\n")
	if strings.TrimSpace(store) == "" || utf8.RuneCountInString(store) > 80 || !validDate(date) || title == "" || utf8.RuneCountInString(title) > 160 || strings.TrimSpace(raw) == "" || utf8.RuneCountInString(raw) > 50000 {
		return problem(400, "날짜·제목·세일 원문을 확인해 주세요. 원문은 50,000자 이하입니다.")
	}
	var items []saleItem
	rawItems, replaceItems := r.Input["items"]
	if replaceItems {
		var issue string
		if items, issue = parseItems(rawItems); issue != "" {
			return problem(400, issue)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return problem(500, "저장에 실패했습니다.")
	}
	defer tx.Rollback()
	id := text(r.Input, "id")
	stamp := now()
	if r.Method == "POST" {
		id = uuid()
		if _, err = tx.Exec("INSERT INTO sale_batches(id,store_id,sale_date,title,raw_text,status,version,created_at,updated_at) VALUES(?,?,?,?,?,'draft',0,?,?)", id, store, date, title, raw, stamp, stamp); err != nil {
			return problem(500, "저장에 실패했습니다.")
		}
	} else {
		// Saving always clears a reservation so a changed draft is never published unseen.
		res, err := tx.Exec("UPDATE sale_batches SET store_id=?,sale_date=?,title=?,raw_text=?,status='draft',scheduled_at=NULL,updated_at=? WHERE id=? AND status!='expired' AND version=? AND updated_at=?", store, date, title, raw, stamp, id, r.Input["version"], text(r.Input, "updated_at"))
		if err != nil {
			return problem(500, "저장에 실패했습니다.")
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return problem(409, "다른 곳에서 수정·게시되었거나 종료된 행사입니다. 게시 이력에서 다시 열어 주세요.")
		}
	}
	if replaceItems {
		if _, err = tx.Exec("DELETE FROM sale_items WHERE batch_id=?", id); err != nil {
			return problem(500, "품목 저장에 실패했습니다.")
		}
		for i, item := range items {
			if _, err = tx.Exec("INSERT INTO sale_items(id,batch_id,name,regular_price,sale_price,unit,note,display_order) VALUES(?,?,?,?,?,?,?,?)", uuid(), id, item.Name, item.RegularPrice, item.SalePrice, item.Unit, item.Note, i); err != nil {
				return problem(500, "품목 저장에 실패했습니다.")
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return problem(500, "저장에 실패했습니다.")
	}
	b, err := findBatch(db, id)
	if err != nil {
		return problem(500, "저장 결과 조회에 실패했습니다.")
	}
	return batchView(db, b)
}

// batchAction handles reservation, withdrawal and delivery resolution without touching content.
func batchAction(db *sql.DB, r request, action string) map[string]any {
	id := text(r.Input, "id")
	stamp := now()
	changed := func(res sql.Result, err error, conflict string) map[string]any {
		if err != nil {
			return problem(500, "처리에 실패했습니다.")
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return problem(409, conflict)
		}
		b, err := findBatch(db, id)
		if err != nil {
			return problem(500, "처리 결과 조회에 실패했습니다.")
		}
		return batchView(db, b)
	}
	switch action {
	case "schedule":
		at, err := time.Parse(time.RFC3339, text(r.Input, "scheduled_at"))
		if err != nil {
			return problem(400, "예약 시각 형식을 확인해 주세요.")
		}
		at = at.UTC().Truncate(time.Minute)
		if !at.After(time.Now().UTC()) || at.After(time.Now().UTC().AddDate(0, 0, 60)) {
			return problem(400, "예약 시각은 지금 이후 60일 이내여야 합니다.")
		}
		res, err := db.Exec("UPDATE sale_batches SET scheduled_at=?,updated_at=? WHERE id=? AND status='draft' AND trim(raw_text)!='' AND version=? AND updated_at=?", at.Format(scheduleLayout), stamp, id, r.Input["version"], text(r.Input, "updated_at"))
		return changed(res, err, "초안이 변경되었거나 이미 게시되었습니다. 다시 열어 확인해 주세요.")
	case "unschedule":
		res, err := db.Exec("UPDATE sale_batches SET scheduled_at=NULL,updated_at=? WHERE id=? AND status='draft' AND scheduled_at IS NOT NULL AND version=? AND updated_at=?", stamp, id, r.Input["version"], text(r.Input, "updated_at"))
		return changed(res, err, "예약이 이미 실행되었거나 초안이 변경되었습니다.")
	case "withdraw":
		res, err := db.Exec("UPDATE sale_batches SET status='expired',withdrawn_at=?,updated_at=? WHERE id=? AND status='published'", stamp, stamp, id)
		return changed(res, err, "게시 중인 글만 내릴 수 있습니다.")
	case "resolve-delivery":
		next := map[string]string{"received": "sent", "resend": "failed"}[text(r.Input, "resolution")]
		if next == "" {
			return problem(400, "처리 방법을 선택해 주세요.")
		}
		// A send still inside its 60 second task window may yet finish, so only stale ones can be released.
		stale := time.Now().UTC().Add(-2 * time.Minute).Format(time.RFC3339Nano)
		res, err := db.Exec("UPDATE push_deliveries SET status=?,error=? WHERE batch_id=? AND version=? AND (status='unknown' OR (status='sending' AND sent_at<?))", next, map[string]string{"sent": "관리자가 앱 수신을 확인했습니다.", "failed": "관리자가 재발송을 허용했습니다."}[next], id, r.Input["version"], stale)
		return changed(res, err, "확인이 필요한 발송 기록이 없습니다. 발송 직후라면 2분 뒤 다시 시도해 주세요.")
	default:
		return problem(400, "지원하지 않는 작업입니다.")
	}
}
func listBatches(db *sql.DB, r request) map[string]any {
	offset := 0
	var err error
	if s := text(r.Input, "offset"); s != "" {
		offset, err = strconv.Atoi(s)
		if err != nil || offset < 0 || offset > 1000000 {
			return problem(400, "잘못된 페이지입니다.")
		}
	}
	store := setting(r.Input, "store_id", setting(r.Settings, "store_id", "main"))
	var total int
	if err = db.QueryRow("SELECT count(*) FROM sale_batches WHERE store_id=?", store).Scan(&total); err != nil {
		return problem(500, "조회에 실패했습니다.")
	}
	rows, err := db.Query(`SELECT b.id,b.store_id,b.sale_date,b.title,b.status,b.version,b.updated_at,b.published_at,b.scheduled_at,b.withdrawn_at,coalesce(p.status,''),coalesce(p.error,''),(SELECT count(*) FROM sale_items i WHERE i.batch_id=b.id) FROM sale_batches b LEFT JOIN push_deliveries p ON p.batch_id=b.id AND p.version=b.version WHERE b.store_id=? ORDER BY b.sale_date DESC,b.created_at DESC LIMIT 50 OFFSET ?`, store, offset)
	if err != nil {
		return problem(500, "조회에 실패했습니다.")
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, store, date, title, status, updated, push, issue string
		var version, count int
		var published, scheduled, withdrawn *string
		if err = rows.Scan(&id, &store, &date, &title, &status, &version, &updated, &published, &scheduled, &withdrawn, &push, &issue, &count); err != nil {
			return problem(500, "조회에 실패했습니다.")
		}
		items = append(items, map[string]any{"id": id, "store_id": store, "sale_date": date, "title": title, "status": status, "version": version, "updated_at": updated, "published_at": published, "scheduled_at": scheduled, "withdrawn_at": withdrawn, "push_status": push, "push_error": issue, "item_count": count})
	}
	if rows.Err() != nil {
		return problem(500, "조회에 실패했습니다.")
	}
	return reply(200, map[string]any{"items": items, "total": total})
}
func itemRows(db *sql.DB, id string) ([]map[string]any, error) {
	rows, err := db.Query("SELECT id,name,regular_price,sale_price,unit,note,display_order FROM sale_items WHERE batch_id=? ORDER BY display_order", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, name, unit, note string
		var regular *int
		var price, order int
		if err = rows.Scan(&id, &name, &regular, &price, &unit, &note, &order); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{"id": id, "name": name, "regular_price": regular, "sale_price": price, "unit": unit, "note": note, "display_order": order})
	}
	return items, rows.Err()
}

// publishBatch records the store name at publication so later renames do not rewrite history.
func publishBatch(db *sql.DB, input map[string]any, name string) (batch, error) {
	tx, err := db.Begin()
	if err != nil {
		return batch{}, err
	}
	defer tx.Rollback()
	b, err := scanBatch(tx.QueryRow("SELECT "+batchColumns+" FROM sale_batches WHERE id=?", text(input, "sale_batch_id")))
	if err != nil {
		return b, errors.New("게시할 초안이 없습니다.")
	}
	if b.Status != "draft" || b.Version != number(input, "version") || b.UpdatedAt != text(input, "updated_at") {
		return b, errors.New("초안이 변경되었거나 이미 게시되었습니다. 새로고침 후 다시 확인해 주세요.")
	}
	if strings.TrimSpace(b.RawText) == "" {
		return b, errors.New("게시할 세일 원문이 없습니다.")
	}
	stamp := now()
	if _, err = tx.Exec("UPDATE sale_batches SET status='expired',updated_at=? WHERE store_id=? AND sale_date=? AND status='published' AND id<>?", stamp, b.StoreID, b.SaleDate, b.ID); err != nil {
		return b, err
	}
	b.Version++
	b.Status = "published"
	b.PublishedAt = &stamp
	b.UpdatedAt = stamp
	b.ScheduledAt = nil
	b.StoreName = &name
	if _, err = tx.Exec("UPDATE sale_batches SET status='published',version=?,published_at=?,updated_at=?,scheduled_at=NULL,store_name=? WHERE id=?", b.Version, stamp, stamp, name, b.ID); err != nil {
		return b, err
	}
	if _, err = tx.Exec("INSERT INTO push_deliveries(id,batch_id,version,topic,status,error,sent_at) VALUES(?,?,?,'','pending','',?)", uuid(), b.ID, b.Version, stamp); err != nil {
		return b, err
	}
	return b, tx.Commit()
}
func importDatabase(source, dir string) error {
	if source == "" || dir == "" {
		return errors.New("source and data-dir are required")
	}
	info, err := os.Stat(source)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("source must be an existing SQLite file")
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	target := filepath.Join(dir, "sales.db")
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if _, err = os.Lstat(target + suffix); !os.IsNotExist(err) {
			return errors.New("destination sales.db already exists; refusing overwrite")
		}
	}
	abs, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	uriPath := filepath.ToSlash(abs)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	u := url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=ro"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		return err
	}
	for _, q := range []string{"SELECT " + legacyBatchColumns + " FROM sale_batches LIMIT 0", "SELECT id,batch_id,version,topic,status,fcm_message_id,error,sent_at FROM push_deliveries LIMIT 0", "SELECT id,batch_id,name,regular_price,sale_price,unit,note,display_order FROM sale_items LIMIT 0"} {
		rows, e := db.Query(q)
		if e != nil {
			return errors.New("source is not a compatible local-mart-sale database")
		}
		rows.Close()
	}
	// SQLite snapshot includes committed WAL data; never copy a live database file directly.
	tmp := filepath.Join(dir, ".import-"+uuid()+".db")
	defer os.Remove(tmp)
	if _, err = db.Exec("VACUUM INTO ?", tmp); err != nil {
		return fmt.Errorf("cannot snapshot source database: %w", err)
	}
	if err = os.Chmod(tmp, 0600); err != nil {
		return err
	}
	// A hard link fails if another process created the destination in the meantime.
	if err = os.Link(tmp, target); err != nil {
		return fmt.Errorf("cannot publish snapshot without overwriting: %w", err)
	}
	return nil
}
