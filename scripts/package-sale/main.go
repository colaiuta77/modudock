// 세일 플러그인의 플랫폼별 실행파일과 검증 가능한 오프라인 ZIP을 생성한다.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if err := pack(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func pack() error {
	output := flag.String("output", "dist/local-mart-sale-1.0.0", "New output directory")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	template, err := os.ReadFile("plugins/local-mart-sale/modudock.template.json")
	if err != nil {
		return err
	}
	var manifest map[string]any
	if err = json.Unmarshal(template, &manifest); err != nil {
		return err
	}
	license, err := os.ReadFile("LICENSE")
	if err != nil {
		return err
	}
	notices, err := os.ReadFile("frontend/public/third-party-notices.txt")
	if err != nil {
		return errors.New("generate third-party notices with node scripts/notices.mjs first")
	}
	if entries, e := os.ReadDir(*output); e == nil && len(entries) > 0 {
		return errors.New("output directory is not empty; choose another --output")
	}
	if err = os.MkdirAll(*output, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(*output, ".build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	artifacts := map[string]any{}
	checks := ""
	for _, platform := range []string{"linux-amd64", "linux-arm64", "windows-amd64"} {
		parts := strings.Split(platform, "-")
		name := "local-mart-sale"
		if parts[0] == "windows" {
			name += ".exe"
		}
		exe := filepath.Join(stage, name)
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", exe, "./plugins/local-mart-sale")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "GOOS=") && !strings.HasPrefix(e, "GOARCH=") && !strings.HasPrefix(e, "CGO_ENABLED=") {
				cmd.Env = append(cmd.Env, e)
			}
		}
		cmd.Env = append(cmd.Env, "GOOS="+parts[0], "GOARCH="+parts[1], "CGO_ENABLED=0")
		if err = cmd.Run(); err != nil {
			return err
		}
		zipName := "local-mart-sale-" + platform + ".zip"
		digest, err := archive(filepath.Join(*output, zipName), exe, name, license, notices)
		if err != nil {
			return err
		}
		artifacts[platform] = map[string]string{"url": "https://github.com/colaiuta77/local-mart-sale/releases/download/v" + manifest["version"].(string) + "/" + zipName, "sha256": digest, "executable": name}
		checks += digest + "  " + zipName + "\n"
	}
	manifest["artifacts"] = artifacts
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	sum := sha256.Sum256(data)
	if err = os.WriteFile(filepath.Join(*output, "modudock.json"), data, 0644); err != nil {
		return err
	}
	checks += hex.EncodeToString(sum[:]) + "  modudock.json\n"
	if err = os.WriteFile(filepath.Join(*output, "SHA256SUMS"), []byte(checks), 0644); err != nil {
		return err
	}
	readme, err := os.ReadFile("plugins/local-mart-sale/README.md")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(*output, "README.md"), readme, 0644); err != nil {
		return err
	}
	fmt.Println("Local packages generated:", *output, "(nothing published to GitHub)")
	return nil
}
func archive(path, executable, name string, license, notices []byte) (string, error) {
	binary, err := os.ReadFile(executable)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, entry := range []struct {
		name string
		data []byte
		mode os.FileMode
	}{{name, binary, 0755}, {"LICENSE", license, 0644}, {"third-party-notices.txt", notices, 0644}} {
		h := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		h.SetMode(entry.mode)
		w, e := z.CreateHeader(h)
		if e != nil {
			return "", e
		}
		if _, e = w.Write(entry.data); e != nil {
			return "", e
		}
	}
	if err = z.Close(); err != nil {
		return "", err
	}
	if err = os.WriteFile(path, out.Bytes(), 0644); err != nil {
		return "", err
	}
	sum := sha256.Sum256(out.Bytes())
	return hex.EncodeToString(sum[:]), nil
}
