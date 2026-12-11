// 기존 Android 앱의 읽기 전용 세일 URL을 공개 전용 플러그인 리소스로 연결한다.
package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"
)

func (s *Server) registerSalePublicRoutes() {
	base := "/api/public/plugins/local-mart-sale/resources/sales"
	s.mux.HandleFunc(base+"/today", s.salePublic)
	s.mux.HandleFunc(base+"/batches/{batch}", s.salePublic)
}
func (s *Server) salePublic(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		apiError(w, 405, "method_not_allowed", "Only GET is supported")
		return
	}
	input := map[string]any{}
	if batch := r.PathValue("batch"); batch != "" {
		if len(batch) > 80 {
			apiError(w, 400, "invalid_input", "Invalid sale ID")
			return
		}
		input["id"] = batch
	}
	for key, values := range r.URL.Query() {
		if input["id"] != nil || (key != "date" && key != "store_id") || len(values) != 1 || len(values[0]) > 80 {
			apiError(w, 400, "invalid_input", "Invalid public query")
			return
		}
		input[key] = values[0]
	}
	plugin, e := s.plugin("local-mart-sale")
	if e != nil || plugin.State != "active" {
		apiError(w, 404, "not_found", "Sale plugin unavailable")
		return
	}
	var resource *Resource
	for _, decl := range plugin.Manifest.Resources {
		if decl.ID == "sales-public" && slices.Contains(decl.Methods, "GET") {
			copy := decl
			resource = &copy
			break
		}
	}
	if resource == nil {
		apiError(w, 404, "not_found", "Public sales are not declared")
		return
	}
	if validateInput(resource.InputSchema, input) != nil {
		apiError(w, 400, "invalid_input", "Invalid public query")
		return
	}
	if resource.TimeoutSeconds > 5 {
		resource.TimeoutSeconds = 5
	}
	key, e := json.Marshal(input)
	if e != nil {
		apiError(w, 400, "invalid_input", "Invalid public query")
		return
	}
	// Identical requests after a push share one plugin process; successful reads are reused briefly.
	status, payload, e := s.saleCache.load(r.Context(), string(key), func(ctx context.Context) (int, map[string]any, error) {
		slot := time.NewTimer(publicSaleWait)
		defer slot.Stop()
		select {
		case s.publicSaleSlots <- struct{}{}:
			defer func() { <-s.publicSaleSlots }()
		case <-slot.C:
			return 0, nil, errPublicSaleBusy
		case <-ctx.Done():
			return 0, nil, errPublicSaleBusy
		}
		result, e := s.invokeResource(ctx, plugin, *resource, "GET", input)
		if e != nil {
			return 0, nil, e
		}
		status, ok := result["status"].(float64)
		payload, payloadOK := result["data"].(map[string]any)
		if !ok || !payloadOK || (status != 200 && status != 400 && status != 404 && status != 500) {
			return 0, nil, errors.New("invalid public response")
		}
		return int(status), payload, nil
	})
	if errors.Is(e, errPublicSaleBusy) {
		w.Header().Set("Retry-After", "2")
		apiError(w, 429, "busy", "Try again shortly")
		return
	}
	if e != nil {
		apiError(w, 502, "plugin_failed", "Cannot read public sales")
		return
	}
	writeJSON(w, status, payload)
}

const publicSaleCacheTTL = 10 * time.Second
const publicSaleWait = 3 * time.Second

var errPublicSaleBusy = errors.New("public sale slots busy")

type publicSaleEntry struct {
	status  int
	payload map[string]any
	expires time.Time
}
type publicSaleCall struct {
	done    chan struct{}
	status  int
	payload map[string]any
	err     error
}

// publicSaleCache coalesces concurrent identical reads and keeps 200 responses until the next change.
type publicSaleCache struct {
	mu      sync.Mutex
	gen     uint64
	entries map[string]publicSaleEntry
	calls   map[string]*publicSaleCall
}

// invalidate drops cached reads; calls already running cannot store their older result.
func (c *publicSaleCache) invalidate() {
	c.mu.Lock()
	c.gen++
	c.entries = nil
	c.calls = nil
	c.mu.Unlock()
}
func (c *publicSaleCache) load(ctx context.Context, key string, fetch func(context.Context) (int, map[string]any, error)) (int, map[string]any, error) {
	now := time.Now()
	c.mu.Lock()
	if entry, ok := c.entries[key]; ok && now.Before(entry.expires) {
		c.mu.Unlock()
		return entry.status, entry.payload, nil
	}
	call, ok := c.calls[key]
	if !ok {
		call = &publicSaleCall{done: make(chan struct{})}
		if c.calls == nil {
			c.calls = map[string]*publicSaleCall{}
		}
		c.calls[key] = call
		gen := c.gen
		go func() {
			// The shared read must not stop when the first requester disconnects.
			fetchCtx, cancel := context.WithTimeout(context.Background(), publicSaleWait+5*time.Second)
			defer cancel()
			call.status, call.payload, call.err = fetch(fetchCtx)
			c.mu.Lock()
			if c.calls[key] == call {
				delete(c.calls, key)
			}
			if c.gen == gen && call.err == nil && call.status == 200 {
				if c.entries == nil {
					c.entries = map[string]publicSaleEntry{}
				}
				c.entries[key] = publicSaleEntry{status: call.status, payload: call.payload, expires: time.Now().Add(publicSaleCacheTTL)}
			}
			c.mu.Unlock()
			close(call.done)
		}()
	}
	c.mu.Unlock()
	wait := time.NewTimer(publicSaleWait + 5*time.Second)
	defer wait.Stop()
	select {
	case <-call.done:
		return call.status, call.payload, call.err
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	case <-wait.C:
		return 0, nil, errPublicSaleBusy
	}
}
