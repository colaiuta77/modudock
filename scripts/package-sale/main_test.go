// 배포 ZIP의 실행파일·라이선스와 실제 체크섬을 검증한다.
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

func TestArchiveContainsExecutableAndMatchesDigest(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "sale")
	if err := os.WriteFile(exe, []byte("test executable"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "sale.zip")
	digest, err := archive(path, exe, "local-mart-sale", []byte("license"), []byte("notices"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	sum := sha256.Sum256(raw)
	if digest != hex.EncodeToString(sum[:]) {
		t.Fatal("wrong digest")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	if len(z.File) != 3 {
		t.Fatal("missing legal notices")
	}
	f := z.File[0]
	r, err := f.Open()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r)
	r.Close()
	if f.Name != "local-mart-sale" || string(b) != "test executable" || f.Mode().Perm() != 0755 {
		t.Fatal("bad executable entry")
	}
}
