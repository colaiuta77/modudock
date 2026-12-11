// 고정 방송국과 DNS 재검증을 사용하는 안전한 HTTP 연결을 제공한다.
package jazzradio

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const Version = "1.8.1"
const DataURL = "/api/v1/jazzradio/data?type=general"

type Station struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	StreamURL   string `json:"stream_url"`
	RelayURL    string `json:"relay_url"`
	Quality     string `json:"quality"`
	Homepage    string `json:"homepage"`
	Icon        string `json:"icon"`
}

func Stations() []Station {
	stations := []Station{
		{ID: "relaxingjazz", Name: "RelaxingJazz", Subtitle: "Smooth Jazz · Saint Lucia", Description: "광고 없이 24시간 부드러운 스무스 재즈를 들을 수 있는 채널입니다.", StreamURL: "https://443-1.autopo.st/171/stream/3/", Quality: "MP3 · 320 kbps", Homepage: "https://relaxingjazz.com/", Icon: "fa-solid fa-mug-hot"},
		{ID: "radio-swiss-jazz", Name: "Radio Swiss Jazz", Subtitle: "Jazz · Blues · Soul · Switzerland", Description: "SRG SSR이 제공하는 재즈·블루스·소울 중심의 스위스 인터넷 라디오입니다.", StreamURL: "https://stream.srg-ssr.ch/srgssr/rsj/mp3/128", Quality: "MP3 · 128 kbps", Homepage: "https://www.radioswissjazz.ch/", Icon: "fa-solid fa-mountain-sun"},
		{ID: "jazz24", Name: "Jazz24", Subtitle: "Classic & Modern Jazz · Seattle", Description: "KNKX / Pacific Public Media가 운영하는 24시간 재즈 스트림입니다.", StreamURL: "https://knkx-live-a.edge.audiocdn.com/6285_128k", Quality: "MP3 · 128 kbps", Homepage: "https://www.jazz24.org/", Icon: "fa-solid fa-music"},
	}
	for i := range stations {
		stations[i].RelayURL = DataURL + "&stream=1&station=" + stations[i].ID
	}
	return stations
}
func StationByID(id string) (Station, bool) {
	for _, s := range Stations() {
		if s.ID == id {
			return s, true
		}
	}
	return Station{}, false
}

var swissHost = regexp.MustCompile(`^livestreaming-node-[0-9]+\.srg-ssr\.ch$`)

func ValidateURL(u *url.URL) error {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return errors.New("HTTPS station URL required")
	}
	host := strings.ToLower(u.Hostname())
	if host != "443-1.autopo.st" && host != "stream.srg-ssr.ch" && host != "knkx-live-a.edge.audiocdn.com" && host != "itunes.apple.com" && !swissHost.MatchString(host) {
		return errors.New("host is not a radio provider")
	}
	return nil
}
func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, block := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001:db8::/32", "2001::/32", "2002::/16", "64:ff9b::/96"} {
		if netip.MustParsePrefix(block).Contains(ip) {
			return false
		}
	}
	return true
}

type deadlineConn struct{ net.Conn }

func (c deadlineConn) Read(p []byte) (int, error) {
	_ = c.SetReadDeadline(time.Now().Add(20 * time.Second))
	return c.Conn.Read(p)
}
func NewClient(timeout time.Duration) *http.Client {
	transport := &http.Transport{Proxy: nil, ResponseHeaderTimeout: 6 * time.Second, TLSHandshakeTimeout: 5 * time.Second, IdleConnTimeout: 30 * time.Second, MaxIdleConns: 8, MaxConnsPerHost: 8, DisableCompression: true}
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, errors.New("no station addresses")
		}
		for _, ip := range ips {
			if !publicIP(ip) {
				return nil, errors.New("station resolved to a non-public address")
			}
		}
		// 검증한 IP로 직접 연결하여 연결 시점의 DNS 재해석을 막는다.
		dialer := net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}
		for _, ip := range ips {
			conn, e := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if e == nil {
				return deadlineConn{conn}, nil
			}
			err = e
		}
		return nil, err
	}
	return &http.Client{Timeout: timeout, Transport: transport, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 4 {
			return errors.New("too many station redirects")
		}
		return ValidateURL(r.URL)
	}}
}
