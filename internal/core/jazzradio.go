// 로그인과 플러그인 상태를 확인해 고정 방송국 스트림과 PCM 자산을 제공한다.
package core

import (
	"context"
	"io"
	"io/fs"
	"mime"
	"modudock/internal/jazzradio"
	"modudock/internal/web"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
)

func (s *Server) registerRadioRoutes() {
	s.radioHTTP = jazzradio.NewClient(0)
	s.radioSlots = make(chan struct{}, 8)
	s.route("GET /api/v1/jazzradio/data", "viewer", "plugins:read", s.radioData)
	s.route("GET /jazzradio/{asset...}", "viewer", "plugins:read", func(w http.ResponseWriter, r *http.Request, p principal) {
		if !s.radioActive() {
			apiError(w, 404, "not_found", "Radio plugin unavailable")
			return
		}
		s.radioAsset(w, r, r.PathValue("asset"))
	})
}
func (s *Server) radioActive() bool {
	p, err := s.plugin("jazzradio")
	return err == nil && p.State == "active"
}
func (s *Server) radioData(w http.ResponseWriter, r *http.Request, p principal) {
	plugin, err := s.plugin("jazzradio")
	if err != nil || plugin.State != "active" {
		apiError(w, 404, "not_found", "Radio plugin unavailable")
		return
	}
	query := r.URL.Query()
	mode := ""
	stationID := ""
	for key, values := range query {
		if len(values) != 1 {
			apiError(w, 400, "invalid_input", "Singular radio query required")
			return
		}
		value := values[0]
		switch key {
		case "type":
			if value == "general" {
				continue
			}
		case "station":
			if _, ok := jazzradio.StationByID(value); ok {
				stationID = value
				continue
			}
		case "stream", "decoder", "pcm_test":
			if value == "1" && mode == "" {
				mode = key
				continue
			}
		}
		apiError(w, 400, "invalid_input", "Invalid radio query")
		return
	}
	if (mode == "stream" && stationID == "") || ((mode == "decoder" || mode == "pcm_test") && stationID != "") {
		apiError(w, 400, "invalid_input", "Invalid radio query")
		return
	}
	switch mode {
	case "decoder":
		s.radioAsset(w, r, "vendor/mpg123-decoder.min.js")
		return
	case "pcm_test":
		s.radioAsset(w, r, "pcm_probe.html")
		return
	case "stream":
		station, _ := jazzradio.StationByID(stationID)
		s.radioRelay(w, r, station)
		return
	}
	for _, resource := range plugin.Manifest.Resources {
		if resource.ID != "radio" || !slices.Contains(resource.Methods, "GET") {
			continue
		}
		input := map[string]any{}
		if stationID != "" {
			input["station"] = stationID
		}
		if validateInput(resource.InputSchema, input) != nil {
			apiError(w, 400, "invalid_input", "Invalid radio station")
			return
		}
		select {
		case s.resourceSlots <- struct{}{}:
			defer func() { <-s.resourceSlots }()
		default:
			apiError(w, 429, "busy", "Radio metadata busy")
			return
		}
		if resource.TimeoutSeconds > 10 {
			resource.TimeoutSeconds = 10
		}
		result, err := s.invokeResource(r.Context(), plugin, resource, "GET", input)
		if err != nil {
			apiError(w, 502, "plugin_failed", "Cannot read radio data")
			return
		}
		writeJSON(w, 200, result)
		return
	}
	apiError(w, 404, "not_found", "Radio resource unavailable")
}
func (s *Server) radioAsset(w http.ResponseWriter, r *http.Request, name string) {
	if !slices.Contains([]string{"index.html", "script.js", "style.css", "pcm_probe.html", "LICENSE", "SOURCE.md", "vendor/mpg123-decoder.min.js", "vendor/THIRD_PARTY_NOTICES.txt", "vendor/LICENSE-MIT.txt", "vendor/COPYING-mpg123.txt", "vendor/NOTICE-puff.txt"}, name) {
		http.NotFound(w, r)
		return
	}
	files := s.options.WebFS
	if files == nil {
		files = web.FS()
	}
	data, err := fs.ReadFile(files, "jazzradio/"+name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = "text/plain; charset=utf-8"
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(data)
}
func (s *Server) radioRelay(w http.ResponseWriter, r *http.Request, station jazzradio.Station) {
	select {
	case s.radioSlots <- struct{}{}:
		defer func() { <-s.radioSlots }()
	default:
		w.Header().Set("Retry-After", "2")
		apiError(w, 429, "busy", "Too many radio streams")
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	// 별도 탭의 로그아웃·권한 철회도 최대 1초 안에 지속 연결을 중단한다.
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.done:
				cancel()
				return
			case <-ticker.C:
				if _, err := s.authenticate(r); err != nil || !s.radioActive() {
					cancel()
					return
				}
			}
		}
	}()
	req, err := http.NewRequestWithContext(ctx, "GET", station.StreamURL, nil)
	if err != nil {
		internalError(w)
		return
	}
	req.Header.Set("Icy-MetaData", "0")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("User-Agent", "ModuDock-JazzRadio/"+jazzradio.Version)
	response, err := s.radioHTTP.Do(req)
	if err != nil {
		apiError(w, 502, "radio_unavailable", "Cannot connect to station")
		return
	}
	defer response.Body.Close()
	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || response.StatusCode != 200 || !strings.HasPrefix(mediaType, "audio/") || response.Header.Get("Icy-Metaint") != "" {
		apiError(w, 502, "radio_unavailable", "Station did not return plain audio")
		return
	}
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(200)
	controller := http.NewResponseController(w)
	_ = controller.Flush()
	buffer := make([]byte, 16<<10)
	for {
		n, err := response.Body.Read(buffer)
		if n > 0 {
			_ = controller.SetWriteDeadline(time.Now().Add(20 * time.Second))
			if _, e := w.Write(buffer[:n]); e != nil {
				return
			}
			if e := controller.Flush(); e != nil {
				return
			}
		}
		if err != nil {
			if err != io.EOF {
				s.logs.logger.Debug("Radio stream ended", "component", "jazzradio")
			}
			return
		}
	}
}
