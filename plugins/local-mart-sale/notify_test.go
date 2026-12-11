// 실제 서명과 가짜 외부 전송 경계로 FCM 계약 및 중복 방지를 검증한다.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func credential(t *testing.T) string {
	t.Helper()
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := x509.MarshalPKCS8PrivateKey(key)
	if e != nil {
		t.Fatal(e)
	}
	v, _ := json.Marshal(map[string]string{"type": "service_account", "project_id": "mart-test", "client_email": "test@mart-test.iam.gserviceaccount.com", "private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw})), "token_uri": "https://attacker.invalid/ignore"})
	p := filepath.Join(t.TempDir(), "firebase.json")
	if e = os.WriteFile(p, v, 0600); e != nil {
		t.Fatal(e)
	}
	return p
}
func responseJSON(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}
func TestFCMPayloadAndOnlyOneSendPerVersion(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "본문 전체")
	db, e := openStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	published, e := publishBatch(db, map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]}, "우리동네마트")
	if e != nil {
		t.Fatal(e)
	}
	sends := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() == "https://oauth2.googleapis.com/token" {
			if e := r.ParseForm(); e != nil {
				t.Fatal(e)
			}
			if len(strings.Split(r.Form.Get("assertion"), ".")) != 3 {
				t.Fatal("missing signed assertion")
			}
			return responseJSON(200, `{"access_token":"test-token"}`), nil
		}
		if r.URL.String() != "https://fcm.googleapis.com/v1/projects/mart-test/messages:send" {
			t.Fatalf("unexpected destination %s", r.URL)
		}
		sends++
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatal("no token")
		}
		var v struct {
			Message struct {
				Topic        string            `json:"topic"`
				Notification map[string]string `json:"notification"`
				Data         map[string]string `json:"data"`
			} `json:"message"`
		}
		if e := json.NewDecoder(r.Body).Decode(&v); e != nil {
			t.Fatal(e)
		}
		if v.Message.Topic != "mart-main" || v.Message.Notification["title"] != "우리동네마트" || v.Message.Notification["body"] != "내일 할인" || v.Message.Data["sale_batch_id"] != published.ID || v.Message.Data["sale_date"] != "2026-10-30" || v.Message.Data["version"] != "1" || v.Message.Data["type"] != "daily_sale_published" {
			t.Fatalf("contract changed %+v", v)
		}
		return responseJSON(200, `{"name":"projects/mart-test/messages/1"}`), nil
	})}
	settings := map[string]any{"fcm_enabled": true, "fcm_service_account_file": credential(t)}
	if status, e := notify(db, settings, published, client); e != nil || status != "sent" {
		t.Fatalf("%s %v", status, e)
	}
	if status, e := notify(db, settings, published, client); e != nil || status != "already_sent" {
		t.Fatalf("%s %v", status, e)
	}
	if sends != 1 {
		t.Fatalf("sent %d times", sends)
	}
}
func TestUncertainDeliveryDoesNotAutomaticallyResend(t *testing.T) {
	dir := t.TempDir()
	b := draft(t, dir, "본문")
	db, e := openStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	p, e := publishBatch(db, map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]}, "우리동네마트")
	if e != nil {
		t.Fatal(e)
	}
	sends := 0
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "oauth2.googleapis.com" {
			return responseJSON(200, `{"access_token":"x"}`), nil
		}
		sends++
		return nil, errors.New("connection lost with secret-token")
	})}
	settings := map[string]any{"fcm_enabled": true, "fcm_service_account_file": credential(t)}
	if _, e = notify(db, settings, p, client); e == nil || strings.Contains(e.Error(), "secret-token") {
		t.Fatal("missing safe error")
	}
	if _, e = notify(db, settings, p, client); e == nil {
		t.Fatal("uncertain status retried")
	}
	if sends != 1 {
		t.Fatal(sends)
	}
	var status, issue string
	if e = db.QueryRow("SELECT status,error FROM push_deliveries").Scan(&status, &issue); e != nil || status != "unknown" || strings.Contains(issue, "secret-token") {
		t.Fatalf("%s %s %v", status, issue, e)
	}
}
func TestTemporaryFCMErrorsStayRetryable(t *testing.T) {
	for _, code := range []int{429, 500, 503} {
		dir := t.TempDir()
		b := draft(t, dir, "본문")
		db, e := openStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		p, e := publishBatch(db, map[string]any{"sale_batch_id": b["id"], "version": b["version"], "updated_at": b["updated_at"]}, "우리동네마트")
		if e != nil {
			t.Fatal(e)
		}
		sends := 0
		answer := code
		client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "oauth2.googleapis.com" {
				return responseJSON(200, `{"access_token":"x"}`), nil
			}
			sends++
			if sends == 1 {
				return responseJSON(answer, `{"error":{}}`), nil
			}
			return responseJSON(200, `{"name":"projects/mart-test/messages/2"}`), nil
		})}
		settings := map[string]any{"fcm_enabled": true, "fcm_service_account_file": credential(t)}
		if status, e := notify(db, settings, p, client); e == nil || status != "failed" {
			t.Fatalf("HTTP %d: %s %v", code, status, e)
		}
		if status, e := notify(db, settings, p, client); e != nil || status != "sent" || sends != 2 {
			t.Fatalf("HTTP %d retry: %s %v %d", code, status, e, sends)
		}
		db.Close()
	}
}
