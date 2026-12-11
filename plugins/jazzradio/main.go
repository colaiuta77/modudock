// Jazz Radio의 단건 표준 입출력 프로토콜을 제공한다.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"modudock/internal/jazzradio"
	"net/http"
	"os"
	"time"
)

type request struct {
	ProtocolVersion int            `json:"protocol_version"`
	Operation       string         `json:"operation"`
	Resource        string         `json:"resource"`
	Method          string         `json:"method"`
	Input           map[string]any `json:"input"`
	Settings        map[string]any `json:"settings"`
	DataDir         string         `json:"data_dir"`
}

func main() {
	if err := run(os.Stdin, os.Stdout, jazzradio.NewClient(7*time.Second)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(in io.Reader, out io.Writer, client *http.Client) error {
	raw, err := io.ReadAll(io.LimitReader(in, (64<<10)+1))
	if err != nil {
		return err
	}
	if len(raw) > 64<<10 {
		return errors.New("request too large")
	}
	var r request
	if json.Unmarshal(raw, &r) != nil || r.ProtocolVersion != 1 || r.Input == nil || r.Settings == nil {
		return errors.New("invalid protocol")
	}
	var result any
	if r.Operation == "health" {
		result = map[string]any{"healthy": true, "protocol_version": 1}
	} else {
		if r.Operation != "resource" || r.Resource != "radio" || r.Method != "GET" {
			return errors.New("unsupported operation")
		}
		var playing any
		for key, value := range r.Input {
			id, ok := value.(string)
			station, exists := jazzradio.StationByID(id)
			if key != "station" || !ok || !exists {
				return errors.New("invalid station")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			playing = jazzradio.NowPlaying(ctx, client, station, r.DataDir, time.Now())
			cancel()
		}
		result = map[string]any{"success": true, "version": jazzradio.Version, "stations": jazzradio.Stations(), "count": 3, "now_playing": playing}
	}
	return json.NewEncoder(out).Encode(map[string]any{"type": "result", "result": result})
}
