// 단건 JSON 플러그인의 입력 검증과 방송국 응답을 검증한다.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestRadioProtocol(t *testing.T) {
	for _, input := range []string{`{"protocol_version":1,"operation":"resource","resource":"radio","method":"GET","input":{},"settings":{}}`, `{"protocol_version":1,"operation":"health","input":{},"settings":{}}`} {
		var out bytes.Buffer
		if err := run(strings.NewReader(input), &out, &http.Client{}); err != nil {
			t.Fatal(err)
		}
		var result map[string]any
		if err := json.Unmarshal(out.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result["type"] != "result" {
			t.Fatal(result)
		}
		payload := result["result"].(map[string]any)
		if strings.Contains(input, `"radio"`) && (payload["count"] != float64(3) || payload["version"] != "1.8.1" || payload["success"] != true || payload["now_playing"] != nil) {
			t.Fatal(payload)
		}
	}
	for _, input := range []string{`{}`, `{"protocol_version":2,"operation":"health","input":{},"settings":{}}`, `{"protocol_version":1,"operation":"resource","resource":"radio","method":"POST","input":{},"settings":{}}`, `{"protocol_version":1,"operation":"resource","resource":"radio","method":"GET","input":{"station":"http://localhost"},"settings":{}}`, `{"protocol_version":1,"operation":"resource","resource":"radio","method":"GET","input":{"url":"http://localhost"},"settings":{}}`} {
		if err := run(strings.NewReader(input), &bytes.Buffer{}, &http.Client{}); err == nil {
			t.Fatal("invalid input accepted", input)
		}
	}
}
