// 예약 시각이 지난 초안을 게시하고 알림을 보낸다. 코어가 1분마다 빈 입력으로 호출한다.
package main

import (
	"database/sql"
	"net/http"
	"time"
)

// publishDue returns an empty result when nothing was due so the core keeps no history for idle ticks.
func publishDue(db *sql.DB, settings map[string]any, client *http.Client, at time.Time) (map[string]any, error) {
	rows, err := db.Query("SELECT id,version,updated_at FROM sale_batches WHERE status='draft' AND scheduled_at IS NOT NULL AND scheduled_at<=? ORDER BY scheduled_at,created_at LIMIT 10", at.UTC().Format(scheduleLayout))
	if err != nil {
		return nil, err
	}
	type due struct {
		id, updated string
		version     int
	}
	list := []due{}
	for rows.Next() {
		var d due
		if err = rows.Scan(&d.id, &d.version, &d.updated); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, d)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return map[string]any{}, nil
	}
	started := time.Now()
	published := []map[string]any{}
	for _, d := range list {
		// Each FCM send may take up to 30 seconds; leave the rest for the next tick within the 50 second limit.
		if time.Since(started) > 15*time.Second {
			break
		}
		b, err := publishBatch(db, map[string]any{"sale_batch_id": d.id, "version": float64(d.version), "updated_at": d.updated}, setting(settings, "store_name", "우리동네마트"))
		if err != nil {
			// Edited or published elsewhere since the query; the save already cleared or will retry.
			continue
		}
		entry := map[string]any{"sale_batch_id": b.ID, "version": b.Version}
		status, err := notify(db, settings, b, client)
		entry["push_status"] = status
		if err != nil {
			entry["push_error"] = err.Error()
		}
		published = append(published, entry)
	}
	if len(published) == 0 {
		return map[string]any{}, nil
	}
	return map[string]any{"published": published}, nil
}
