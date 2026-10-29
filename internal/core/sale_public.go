// 기존 Android 앱의 읽기 전용 세일 URL을 공개 전용 플러그인 리소스로 연결한다.
package core

import (
	"net/http"
	"slices"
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
	select {
	case s.publicSaleSlots <- struct{}{}:
		defer func() { <-s.publicSaleSlots }()
	default:
		w.Header().Set("Retry-After", "2")
		apiError(w, 429, "busy", "Try again shortly")
		return
	}
	if resource.TimeoutSeconds > 5 {
		resource.TimeoutSeconds = 5
	}
	result, e := s.invokeResource(r.Context(), plugin, *resource, "GET", input)
	if e != nil {
		apiError(w, 502, "plugin_failed", "Cannot read public sales")
		return
	}
	status, ok := result["status"].(float64)
	payload, payloadOK := result["data"].(map[string]any)
	if !ok || !payloadOK || (status != 200 && status != 400 && status != 404 && status != 500) {
		apiError(w, 502, "plugin_failed", "Invalid public response")
		return
	}
	writeJSON(w, int(status), payload)
}
