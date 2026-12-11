// Firebase HTTP v1 알림을 보내고 중복 및 발송 불명 상태를 영속 기록한다.
package main

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func notify(db *sql.DB, settings map[string]any, b batch, client *http.Client) (string, error) {
	topic := setting(settings, "fcm_topic", "mart-main")
	if !regexp.MustCompile(`^[a-zA-Z0-9_.~%\-]{1,900}$`).MatchString(topic) {
		return "failed", errors.New("FCM 주제 형식이 잘못되었습니다.")
	}
	var status string
	err := db.QueryRow("SELECT status FROM push_deliveries WHERE batch_id=? AND version=?", b.ID, b.Version).Scan(&status)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("cannot read delivery state")
	}
	if status == "sent" {
		return "already_sent", nil
	}
	if status == "sending" || status == "unknown" {
		return status, errors.New("이 버전의 발송 결과가 불명확합니다. 앱 수신 상태를 확인하세요. 자동 재발송하지 않습니다.")
	}
	enabled, _ := settings["fcm_enabled"].(bool)
	state := "sending"
	if !enabled {
		state = "skipped"
	}
	result, err := db.Exec(`INSERT INTO push_deliveries(id,batch_id,version,topic,status,error,sent_at) VALUES(?,?,?,?,?,'',?) ON CONFLICT(batch_id,version) DO UPDATE SET topic=excluded.topic,status=excluded.status,error='',sent_at=excluded.sent_at WHERE push_deliveries.status IN ('pending','failed','skipped')`, uuid(), b.ID, b.Version, topic, state, now())
	if err != nil {
		return "", errors.New("cannot claim notification")
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return "", errors.New("알림은 다른 작업에서 이미 처리 중입니다.")
	}
	if !enabled {
		return "skipped", nil
	}
	messageID, state, sendErr := sendFCM(settings, b, topic, client)
	issue := ""
	if sendErr != nil {
		issue = sendErr.Error()
	}
	if _, err = db.Exec("UPDATE push_deliveries SET status=?,fcm_message_id=?,error=?,sent_at=? WHERE batch_id=? AND version=? AND status='sending'", state, messageID, issue, now(), b.ID, b.Version); err != nil {
		return "unknown", errors.New("발송 결과 기록에 실패했습니다. 수신 여부 확인 전 다시 보내지 마세요.")
	}
	return state, sendErr
}
func sendFCM(settings map[string]any, b batch, topic string, client *http.Client) (string, string, error) {
	fail := func(message string) (string, string, error) { return "", "failed", errors.New(message) }
	file, err := os.Open(text(settings, "fcm_service_account_file"))
	if err != nil {
		return fail("Firebase 서비스 계정 파일을 읽을 수 없습니다.")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, (64<<10)+1))
	if err != nil || len(raw) > 64<<10 {
		return fail("Firebase 서비스 계정 파일이 올바르지 않습니다.")
	}
	var account struct {
		Type       string `json:"type"`
		ProjectID  string `json:"project_id"`
		Email      string `json:"client_email"`
		PrivateKey string `json:"private_key"`
	}
	if json.Unmarshal(raw, &account) != nil || account.Type != "service_account" || !regexp.MustCompile(`^[a-z][a-z0-9-]{4,61}[a-z0-9]$`).MatchString(account.ProjectID) || !strings.Contains(account.Email, "@") {
		return fail("Firebase 서비스 계정 형식을 확인해 주세요.")
	}
	block, _ := pem.Decode([]byte(account.PrivateKey))
	if block == nil {
		return fail("Firebase 개인 키 형식이 잘못되었습니다.")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return fail("Firebase 개인 키 형식이 잘못되었습니다.")
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok || rsaKey.N.BitLen() < 2048 {
		return fail("Firebase RSA 키를 확인해 주세요.")
	}
	stamp := time.Now().Unix()
	claims, _ := json.Marshal(map[string]any{"iss": account.Email, "scope": "https://www.googleapis.com/auth/firebase.messaging", "aud": "https://oauth2.googleapis.com/token", "iat": stamp, "exp": stamp + 3600})
	encode := base64.RawURLEncoding.EncodeToString
	signed := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(claims)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, crypto.SHA256, digest[:])
	if err != nil {
		return fail("Firebase 인증 서명에 실패했습니다.")
	}
	// Credentials never choose destinations or redirects; only Google's fixed HTTPS APIs receive them.
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	safeClient := *client
	safeClient.Timeout = 15 * time.Second
	safeClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {signed + "." + encode(signature)}}
	req, _ := http.NewRequest("POST", "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := safeClient.Do(req)
	if err != nil {
		return fail("Firebase 인증 서버 연결에 실패했습니다.")
	}
	tokenRaw, readErr := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	res.Body.Close()
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if readErr != nil || res.StatusCode != 200 || json.Unmarshal(tokenRaw, &token) != nil || token.AccessToken == "" {
		return fail("Firebase 인증에 실패했습니다. 서비스 계정 권한을 확인해 주세요.")
	}
	payload, _ := json.Marshal(map[string]any{"message": map[string]any{"topic": topic, "notification": map[string]string{"title": setting(settings, "store_name", "우리동네마트"), "body": b.Title}, "data": map[string]string{"type": "daily_sale_published", "store_id": b.StoreID, "sale_batch_id": b.ID, "version": strconv.Itoa(b.Version), "sale_date": b.SaleDate}}})
	req, _ = http.NewRequest("POST", "https://fcm.googleapis.com/v1/projects/"+account.ProjectID+"/messages:send", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	res, err = safeClient.Do(req)
	if err != nil {
		return "", "unknown", errors.New("FCM 응답을 확인하지 못했습니다. 앱 수신 여부를 확인해 주세요.")
	}
	defer res.Body.Close()
	// FCM documents 429/500/503 as not sent and safe to retry; only an unreadable outcome stays unknown.
	if res.StatusCode == 429 || res.StatusCode == 500 || res.StatusCode == 503 {
		return fail(fmt.Sprintf("FCM 서버가 일시적으로 요청을 처리하지 못했습니다. HTTP %d. 잠시 후 알림 재시도를 눌러 주세요.", res.StatusCode))
	}
	if res.StatusCode >= 400 && res.StatusCode < 500 {
		return fail(fmt.Sprintf("FCM 전송이 거부되었습니다. HTTP %d. 프로젝트·권한·주제를 확인해 주세요.", res.StatusCode))
	}
	var answer struct {
		Name string `json:"name"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&answer) != nil || answer.Name == "" {
		return "", "unknown", errors.New("FCM 발송 결과가 불명확합니다. 앱 수신 여부를 확인해 주세요.")
	}
	return answer.Name, "sent", nil
}
