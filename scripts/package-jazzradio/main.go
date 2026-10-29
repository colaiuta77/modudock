// 코어와 Jazz Radio 플러그인 및 대응 소스를 오프라인 배포 폴더로 묶는다.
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
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type entry struct {
	name string
	data []byte
	mode os.FileMode
}

func main() {
	output := flag.String("output", "dist/jazzradio-1.8.1", "New or empty package folder")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments")
		os.Exit(1)
	}
	if err := pack(*output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func prepareOutput(path string) error {
	entries, err := os.ReadDir(path)
	if err == nil && len(entries) > 0 {
		return errors.New("output is not empty; choose another --output")
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.MkdirAll(path, 0755)
}
func pack(output string) error {
	if _, err := os.Stat("frontend/dist/jazzradio/index.html"); err != nil {
		return errors.New("run node scripts/port-jazzradio.mjs and npm --prefix frontend run build first")
	}
	if err := prepareOutput(output); err != nil {
		return err
	}
	if err := filepath.WalkDir("frontend/dist", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel("frontend/dist", path)
		if err != nil {
			return err
		}
		target := filepath.Join("internal/web/dist", relative)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	}); err != nil {
		return err
	}
	raw, err := os.ReadFile("plugins/jazzradio/modudock.template.json")
	if err != nil {
		return err
	}
	var manifest map[string]any
	if err = json.Unmarshal(raw, &manifest); err != nil {
		return err
	}
	legal := []entry{}
	for _, file := range []struct{ source, name string }{{"third_party/jazzradio/LICENSE", "LICENSE"}, {"frontend/public/third-party-notices.txt", "third-party-notices.txt"}, {"frontend/public/jazzradio/SOURCE.md", "SOURCE.md"}, {"third_party/jazzradio/vendor/THIRD_PARTY_NOTICES.txt", "vendor/THIRD_PARTY_NOTICES.txt"}, {"third_party/jazzradio/vendor/LICENSE-MIT.txt", "vendor/LICENSE-MIT.txt"}, {"third_party/jazzradio/vendor/COPYING-mpg123.txt", "vendor/COPYING-mpg123.txt"}, {"third_party/jazzradio/vendor/NOTICE-puff.txt", "vendor/NOTICE-puff.txt"}} {
		data, e := os.ReadFile(file.source)
		if e != nil {
			return e
		}
		legal = append(legal, entry{file.name, data, 0644})
	}
	stage, err := os.MkdirTemp(output, ".build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	artifacts := map[string]any{}
	for _, platform := range []string{"linux-amd64", "linux-arm64", "windows-amd64"} {
		parts := strings.Split(platform, "-")
		suffix := ""
		if parts[0] == "windows" {
			suffix = ".exe"
		}
		pluginName := "jazzradio" + suffix
		pluginPath := filepath.Join(stage, pluginName)
		if err = build(parts, pluginPath, "./plugins/jazzradio", ""); err != nil {
			return err
		}
		binary, e := os.ReadFile(pluginPath)
		if e != nil {
			return e
		}
		zipName := "jazzradio-" + platform + ".zip"
		digest, e := writeArchive(filepath.Join(output, zipName), append([]entry{{pluginName, binary, 0755}}, legal...))
		if e != nil {
			return e
		}
		artifacts[platform] = map[string]string{"url": "https://github.com/colaiuta77/jazzradio/releases/download/v1.8.1-modudock.1/" + zipName, "sha256": digest, "executable": pluginName}
		if err = build(parts, filepath.Join(output, "modudock-"+platform+suffix), "./cmd/modudock", "-X main.version=dev-jazzradio-1.8.1"); err != nil {
			return err
		}
	}
	manifest["artifacts"] = artifacts
	raw, err = json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(output, "modudock.json"), append(raw, '\n'), 0644); err != nil {
		return err
	}
	for _, file := range []struct{ source, name string }{{"plugins/jazzradio/README.md", "README.md"}, {"scripts/install.sh", "install.sh"}, {"LICENSE", "LICENSE"}, {"frontend/public/third-party-notices.txt", "third-party-notices.txt"}} {
		data, e := os.ReadFile(file.source)
		if e != nil {
			return e
		}
		if e = os.WriteFile(filepath.Join(output, file.name), data, 0644); e != nil {
			return e
		}
	}
	// Git에 추적되거나 명시적으로 추가될 소스만 포함하며 data/.tools/비밀 파일은 제외한다.
	names, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return err
	}
	source := []entry{}
	for _, name := range strings.Split(string(names), "\x00") {
		if name == "" {
			continue
		}
		info, e := os.Lstat(name)
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, e := os.ReadFile(name)
		if e != nil {
			return e
		}
		source = append(source, entry{name, data, info.Mode().Perm()})
	}
	if _, err = writeArchive(filepath.Join(output, "modudock-jazzradio-source.zip"), source); err != nil {
		return err
	}
	files, err := os.ReadDir(output)
	if err != nil {
		return err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name() < files[j].Name() })
	checks := ""
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		data, e := os.ReadFile(filepath.Join(output, file.Name()))
		if e != nil {
			return e
		}
		sum := sha256.Sum256(data)
		checks += hex.EncodeToString(sum[:]) + "  " + file.Name() + "\n"
	}
	if err = os.WriteFile(filepath.Join(output, "SHA256SUMS"), []byte(checks), 0644); err != nil {
		return err
	}
	fmt.Println("Core, plugins, corresponding source and checksums packaged locally:", output)
	return nil
}
func build(platform []string, output, pkg, version string) error {
	args := []string{"build", "-trimpath", "-ldflags", strings.TrimSpace("-s -w " + version), "-o", output, pkg}
	cmd := exec.Command("go", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "GOOS=") && !strings.HasPrefix(e, "GOARCH=") && !strings.HasPrefix(e, "CGO_ENABLED=") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.Env = append(cmd.Env, "GOOS="+platform[0], "GOARCH="+platform[1], "CGO_ENABLED=0")
	return cmd.Run()
}
func writeArchive(path string, entries []entry) (string, error) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, e := range entries {
		header := &zip.FileHeader{Name: filepath.ToSlash(e.name), Method: zip.Deflate}
		header.SetMode(e.mode)
		file, err := writer.CreateHeader(header)
		if err != nil {
			return "", err
		}
		if _, err = file.Write(e.data); err != nil {
			return "", err
		}
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0644); err != nil {
		return "", err
	}
	sum := sha256.Sum256(buffer.Bytes())
	return hex.EncodeToString(sum[:]), nil
}
