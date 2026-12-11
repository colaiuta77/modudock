// 세일 플러그인의 표준 입출력 프로토콜과 안전한 데이터 가져오기 명령을 제공한다.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type request struct {
	ProtocolVersion int            `json:"protocol_version"`
	Operation       string         `json:"operation"`
	TaskID          string         `json:"task_id,omitempty"`
	Resource        string         `json:"resource,omitempty"`
	Method          string         `json:"method,omitempty"`
	Input           map[string]any `json:"input"`
	Settings        map[string]any `json:"settings"`
	DataDir         string         `json:"data_dir"`
	RunID           string         `json:"run_id,omitempty"`
}

func main() {
	var err error
	if len(os.Args) > 1 {
		if os.Args[1] != "import" {
			err = errors.New("usage: local-mart-sale import --source OLD_SALES_DB --data-dir NEW_PLUGIN_DATA")
		} else {
			f := flag.NewFlagSet("import", flag.ContinueOnError)
			source := f.String("source", "", "Read-only source sales.db")
			dir := f.String("data-dir", "", "Empty destination plugin data directory")
			err = f.Parse(os.Args[2:])
			if err == nil {
				if f.NArg() != 0 {
					err = errors.New("unexpected arguments")
				} else {
					err = importDatabase(*source, *dir)
				}
			}
			if err == nil {
				fmt.Println("Imported sales.db. Source preserved; existing destination databases are never overwritten.")
			}
		}
	} else {
		err = run(os.Stdin, os.Stdout, &http.Client{Timeout: 15 * time.Second})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(in io.Reader, out io.Writer, client *http.Client) error {
	raw, err := io.ReadAll(io.LimitReader(in, (512<<10)+1))
	if err != nil {
		return err
	}
	if len(raw) > 512<<10 {
		return errors.New("request exceeds 512 KiB")
	}
	var r request
	if err = json.Unmarshal(raw, &r); err != nil {
		return errors.New("invalid JSON request")
	}
	if r.ProtocolVersion != 1 || r.Input == nil || r.Settings == nil {
		return errors.New("invalid protocol")
	}
	result, err := handle(r, client)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(map[string]any{"type": "result", "result": result})
}
func handle(r request, client *http.Client) (map[string]any, error) {
	if r.Operation == "health" {
		return map[string]any{"healthy": true, "protocol_version": 1}, nil
	}
	if r.Operation != "resource" && r.Operation != "task" {
		return nil, errors.New("unknown operation")
	}
	db, err := openStore(r.DataDir)
	if err != nil {
		return nil, errors.New("cannot open sales database")
	}
	defer db.Close()
	if r.Operation == "resource" {
		return resource(db, r), nil
	}
	switch r.TaskID {
	case "publish":
		b, err := publishBatch(db, r.Input, setting(r.Settings, "store_name", "우리동네마트"))
		if err != nil {
			return nil, err
		}
		status, err := notify(db, r.Settings, b, client)
		if err != nil {
			return nil, err
		}
		return map[string]any{"sale_batch_id": b.ID, "version": b.Version, "push_status": status}, nil
	case "publish-due":
		return publishDue(db, r.Settings, client, time.Now())
	case "send-notification":
		b, err := findBatch(db, text(r.Input, "sale_batch_id"))
		if err != nil {
			return nil, errors.New("sale not found")
		}
		if b.Status != "published" || number(r.Input, "version") != b.Version {
			return nil, errors.New("published version changed")
		}
		status, err := notify(db, r.Settings, b, client)
		return map[string]any{"status": status}, err
	default:
		return nil, errors.New("unknown task")
	}
}
func text(m map[string]any, k string) string { s, _ := m[k].(string); return s }
func number(m map[string]any, k string) int {
	v, ok := m[k].(float64)
	if !ok || v != float64(int(v)) {
		return -1
	}
	return int(v)
}
func setting(m map[string]any, k, fallback string) string {
	if s := text(m, k); s != "" {
		return s
	}
	return fallback
}
