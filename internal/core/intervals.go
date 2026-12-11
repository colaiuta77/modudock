// 매니페스트가 선언한 주기 작업을 코어가 빈 입력으로 정해진 간격마다 실행한다.
package core

import (
	"encoding/json"
	"sync"
	"time"
)

const intervalPrefix = "interval:"

// intervalUser marks runs the core queued on its own rather than for a person.
const intervalUser = "system"

type intervalState struct {
	mu      sync.Mutex
	last    map[string]time.Time
	checked time.Time
}

// processIntervalTasks queues each due interval task once; a tick still queued or running is not doubled.
func (s *Server) processIntervalTasks(now time.Time) error {
	s.intervals.mu.Lock()
	defer s.intervals.mu.Unlock()
	if now.Sub(s.intervals.checked) < 5*time.Second {
		return nil
	}
	s.intervals.checked = now
	if s.intervals.last == nil {
		s.intervals.last = map[string]time.Time{}
	}
	rows, e := s.db.Query("SELECT p.id,r.manifest FROM plugins p JOIN releases r ON r.id=p.active_release_id WHERE p.state='active'")
	if e != nil {
		return e
	}
	type due struct{ plugin, task string }
	items := []due{}
	for rows.Next() {
		var id, raw string
		if e = rows.Scan(&id, &raw); e != nil {
			rows.Close()
			return e
		}
		var m Manifest
		if json.Unmarshal([]byte(raw), &m) != nil {
			continue
		}
		for _, task := range m.Tasks {
			key := id + "/" + task.ID
			if task.IntervalSeconds > 0 && now.Sub(s.intervals.last[key]) >= time.Duration(task.IntervalSeconds)*time.Second {
				items = append(items, due{id, task.ID})
			}
		}
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	queued := false
	for _, d := range items {
		tx, e := s.db.Begin()
		if e != nil {
			return e
		}
		scheduleID := intervalPrefix + d.task
		var active int
		if e = tx.QueryRow("SELECT count(*) FROM runs WHERE plugin_id=? AND schedule_id=? AND state IN ('queued','running')", d.plugin, scheduleID).Scan(&active); e != nil {
			tx.Rollback()
			return e
		}
		if active == 0 {
			if _, e = enqueueTx(tx, d.plugin, d.task, map[string]any{}, intervalUser, "", scheduleID, ""); e != nil {
				tx.Rollback()
				s.log(LogEntry{Level: "ERROR", Message: "Interval task could not be queued", Component: "jobs", PluginID: d.plugin, TaskID: d.task})
				s.intervals.last[d.plugin+"/"+d.task] = now
				continue
			}
			queued = true
		}
		if e = tx.Commit(); e != nil {
			return e
		}
		s.intervals.last[d.plugin+"/"+d.task] = now
	}
	if queued {
		s.wakeJobs()
	}
	return nil
}

// discardRun removes a finished interval tick that reported no work.
func (s *Server) discardRun(id string) {
	if _, e := s.db.Exec("DELETE FROM runs WHERE id=? AND state='running'", id); e != nil {
		s.log(LogEntry{Level: "ERROR", Message: "Interval run cleanup failed", Component: "jobs", RunID: id})
	}
	s.notify()
}
