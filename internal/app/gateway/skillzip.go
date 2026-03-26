package gateway

import (
	"archive/zip"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// readSkillZipEntry returns the content of a file inside a .skill zip archive.
// entry must be a relative path without ".." components.
func readSkillZipEntry(zipPath, entry string) ([]byte, error) {
	entry, ok := sanitizeZipInternalPath(entry)
	if !ok {
		return nil, fmt.Errorf("invalid zip entry path")
	}
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	for _, f := range r.File {
		name := filepath.ToSlash(f.Name)
		name = strings.TrimPrefix(name, "/")
		if name == entry {
			if f.FileInfo().IsDir() {
				return nil, fmt.Errorf("not a file")
			}
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(rc)
		}
	}
	return nil, fmt.Errorf("entry not found in archive")
}

func sanitizeZipInternalPath(p string) (string, bool) {
	p = filepath.ToSlash(strings.TrimSpace(p))
	p = strings.TrimPrefix(p, "/")
	if p == "" || strings.Contains(p, "..") {
		return "", false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return "", false
		}
	}
	return p, true
}
