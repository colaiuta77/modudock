// 공개 세일 조회의 요청 합치기, 짧은 캐시, 변경 시 무효화를 검증한다.
package core

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPublicSaleCacheCoalescesAndCachesOnlySuccess(t *testing.T) {
	var c publicSaleCache
	var calls atomic.Int32
	release := make(chan struct{})
	fetch := func(context.Context) (int, map[string]any, error) {
		calls.Add(1)
		<-release
		return 200, map[string]any{"id": "sale-1"}, nil
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if status, payload, e := c.load(t.Context(), "k", fetch); e != nil || status != 200 || payload["id"] != "sale-1" {
				t.Error(status, payload, e)
			}
		}()
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("burst started %d plugin calls", calls.Load())
	}
	if _, _, e := c.load(t.Context(), "k", fetch); e != nil || calls.Load() != 1 {
		t.Fatal("successful read was not reused", calls.Load(), e)
	}
	missing := func(context.Context) (int, map[string]any, error) {
		calls.Add(1)
		return 404, map[string]any{"detail": "none"}, nil
	}
	c.load(t.Context(), "missing", missing)
	c.load(t.Context(), "missing", missing)
	if calls.Load() != 3 {
		t.Fatal("404 must not be cached so a fresh publish is visible at once", calls.Load())
	}
}
func TestPublicSaleCacheInvalidationDropsStaleResults(t *testing.T) {
	var c publicSaleCache
	release := make(chan struct{})
	old := func(context.Context) (int, map[string]any, error) {
		<-release
		return 200, map[string]any{"version": 1}, nil
	}
	done := make(chan struct{})
	go func() { c.load(t.Context(), "k", old); close(done) }()
	time.Sleep(20 * time.Millisecond)
	c.invalidate()
	close(release)
	<-done
	_, payload, e := c.load(t.Context(), "k", func(context.Context) (int, map[string]any, error) {
		return 200, map[string]any{"version": 2}, nil
	})
	if e != nil || payload["version"] != 2 {
		t.Fatal("read started before a change was cached after it", payload, e)
	}
}
func TestPublicSaleWritesAndChangesInvalidateCache(t *testing.T) {
	c := newClient(t)
	c.s.saleCache.entries = map[string]publicSaleEntry{"k": {status: 200, expires: time.Now().Add(time.Minute)}}
	c.s.notify()
	if len(c.s.saleCache.entries) != 0 {
		t.Fatal("state change kept cached public sale")
	}
}
