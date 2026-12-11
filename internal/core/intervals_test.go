// 주기 작업 등록, 중복 방지, 빈 결과 정리와 플러그인별 동시 실행 상한을 검증한다.
package core

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func seedNamedPlugin(t *testing.T, s *Server, id string, tasks []map[string]any) {
	t.Helper()
	var m map[string]any
	json.Unmarshal(manifestFixture(), &m)
	m["id"] = id
	m["tasks"] = tasks
	data, _ := json.Marshal(m)
	if _, e := parseManifest(data); e != nil {
		t.Fatal(e)
	}
	release := randomID()
	if _, e := s.db.Exec("INSERT INTO releases(id,plugin_id,version,commit_sha,data_schema_version,created_at,manifest,executable) VALUES(?,?,'1.0.0',?,1,?,?,?)", release, id, strings.Repeat("a", 40), nowString(), string(data), helperExecutable(t)); e != nil {
		t.Fatal(e)
	}
	if _, e := s.db.Exec("INSERT INTO plugins(id,state,repository_url,active_release_id,settings) VALUES(?,'active','https://github.com/example/'||?,?,'{}')", id, id, release); e != nil {
		t.Fatal(e)
	}
}
func tickTask(id string, interval int) map[string]any {
	return map[string]any{"id": id, "title": id, "timeout_seconds": 5, "interval_seconds": interval, "input_schema": map[string]any{"type": "object"}}
}
func TestManifestIntervalBounds(t *testing.T) {
	var m map[string]any
	json.Unmarshal(manifestFixture(), &m)
	for _, interval := range []int{30, 5, 90000} {
		m["tasks"] = []map[string]any{tickTask("tick", interval)}
		data, _ := json.Marshal(m)
		if _, e := parseManifest(data); e == nil {
			t.Fatalf("accepted interval %d", interval)
		}
	}
}
func TestIntervalTasksQueueOnceAndDropIdleTicks(t *testing.T) {
	c := newClient(t)
	seedNamedPlugin(t, c.s, "ticker", []map[string]any{tickTask("idle-tick", 60), tickTask("busy-tick", 60)})
	now := time.Now().UTC()
	if e := c.s.processIntervalTasks(now); e != nil {
		t.Fatal(e)
	}
	if e := c.s.processIntervalTasks(now.Add(10 * time.Second)); e != nil {
		t.Fatal(e)
	}
	var queued int
	c.s.db.QueryRow("SELECT count(*) FROM runs WHERE state='queued' AND user_id=? AND schedule_id LIKE 'interval:%'", intervalUser).Scan(&queued)
	if queued != 2 {
		t.Fatalf("expected one queued run per interval task, got %d", queued)
	}
	for range 2 {
		run, e := c.s.claimRun()
		if e != nil {
			t.Fatal(e)
		}
		c.s.executeRun(context.Background(), run)
	}
	var idle, busy int
	c.s.db.QueryRow("SELECT count(*) FROM runs WHERE task_id='idle-tick'").Scan(&idle)
	c.s.db.QueryRow("SELECT count(*) FROM runs WHERE task_id='busy-tick' AND state='succeeded'").Scan(&busy)
	if idle != 0 || busy != 1 {
		t.Fatalf("idle=%d busy=%d", idle, busy)
	}
	if e := c.s.processIntervalTasks(now.Add(61 * time.Second)); e != nil {
		t.Fatal(e)
	}
	c.s.db.QueryRow("SELECT count(*) FROM runs WHERE state='queued'").Scan(&queued)
	if queued != 2 {
		t.Fatalf("next period queued %d", queued)
	}
}
func TestOnePluginCannotTakeEveryWorker(t *testing.T) {
	c := newClient(t)
	c.login("admin")
	seedPlugin(t, c.s, helperExecutable(t))
	seedNamedPlugin(t, c.s, "other", []map[string]any{{"id": "greet", "title": "Greet", "timeout_seconds": 60, "input_schema": map[string]any{"type": "object"}}})
	for range 4 {
		status(t, c.request("POST", "/api/v1/plugins/hello/tasks/greet/runs", `{"input":{"mode":"hang"}}`), 201)
	}
	status(t, c.request("POST", "/api/v1/plugins/other/tasks/greet/runs", `{"input":{"mode":"hang"}}`), 201)
	if e := c.s.StartBackground(); e != nil {
		t.Fatal(e)
	}
	deadline := time.Now().Add(3 * time.Second)
	var hello, other int
	for time.Now().Before(deadline) {
		c.s.db.QueryRow("SELECT count(*) FROM runs WHERE state='running' AND plugin_id='hello'").Scan(&hello)
		c.s.db.QueryRow("SELECT count(*) FROM runs WHERE state='running' AND plugin_id='other'").Scan(&other)
		if other == 1 && hello == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hello != 2 || other != 1 {
		t.Fatalf("hello=%d other=%d", hello, other)
	}
	status(t, c.request("PUT", "/api/v1/plugins/hello/state", `{"enabled":false}`), 200)
	status(t, c.request("PUT", "/api/v1/plugins/other/state", `{"enabled":false}`), 200)
	rows, _ := c.s.db.Query("SELECT id FROM runs WHERE state IN ('running','queued')")
	ids := []string{}
	for rows.Next() {
		var id string
		rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	for _, id := range ids {
		c.request("POST", "/api/v1/runs/"+id+"/cancel", "")
	}
}
