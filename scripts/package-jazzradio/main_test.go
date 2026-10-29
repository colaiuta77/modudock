// 오프라인 배포 ZIP의 파일 권한과 SHA-256 및 덮어쓰기 방지를 검증한다.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestArchivePreservesExecutableAndNotices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "radio.zip")
	digest, err := writeArchive(path, []entry{{"jazzradio", []byte("binary"), 0755}, {"LICENSE", []byte("license"), 0644}, {"notices.txt", []byte("notices"), 0644}})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	sum := sha256.Sum256(raw)
	if digest != hex.EncodeToString(sum[:]) {
		t.Fatal("digest mismatch")
	}
	zip, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zip.Close()
	if len(zip.File) != 3 {
		t.Fatal("notices missing")
	}
	f := zip.File[0]
	r, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(r)
	r.Close()
	if f.Name != "jazzradio" || f.Mode().Perm() != 0755 || string(data) != "binary" {
		t.Fatal("bad executable")
	}
}
func TestOutputMustBeNewOrEmpty(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "keep"), []byte("user data"), 0600)
	if err := prepareOutput(dir); err == nil {
		t.Fatal("nonempty output accepted")
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "keep"))
	if string(raw) != "user data" {
		t.Fatal("existing output changed")
	}
}
