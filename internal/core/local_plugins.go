// 중지된 코어에서 로컬 플러그인 패키지를 기존 검증 경로로 설치한다.
package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"runtime"
	"time"
)

// InstallLocal requires the exclusive data-directory lock held by Open.
func (s *Server) InstallLocal(ctx context.Context, manifestPath, archivePath string) (Plugin, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	select {
	case installGate <- struct{}{}:
		defer func() { <-installGate }()
	case <-ctx.Done():
		return Plugin{}, ctx.Err()
	}
	read := func(path string, limit int64) ([]byte, error) {
		f, e := os.Open(path)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() || info.Size() > limit {
			return nil, errors.New("package file is not regular or exceeds limit")
		}
		b, e := io.ReadAll(io.LimitReader(f, limit+1))
		if int64(len(b)) > limit {
			return nil, errors.New("package exceeds limit")
		}
		return b, e
	}
	data, e := read(manifestPath, 64<<10)
	if e != nil {
		return Plugin{}, e
	}
	m, e := parseManifest(data)
	if e != nil {
		return Plugin{}, e
	}
	a, ok := m.Artifacts[runtime.GOOS+"-"+runtime.GOARCH]
	if !ok {
		return Plugin{}, errors.New("no artifact for this platform")
	}
	repo, e := repositoryFromArtifact(a.URL)
	if e != nil {
		return Plugin{}, e
	}
	archive, e := read(archivePath, maxArchiveBytes)
	if e != nil {
		return Plugin{}, e
	}
	digest := sha256.Sum256(data)
	return s.installArchive(ctx, repo, "local-"+hex.EncodeToString(digest[:]), data, archive)
}
