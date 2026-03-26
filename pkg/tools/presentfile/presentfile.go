// Package presentfile provides Deer-compatible present_files: expose output files as thread artifacts.
package presentfile

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"lginx/pkg/harness/middleware"
	"lginx/pkg/harness/state"
)

const outputsVirtualPrefix = "mnt/user-data/outputs"

type presentFilesRequest struct {
	Filepaths []string `json:"filepaths" jsonschema:"description=File paths under the thread outputs directory (absolute, relative to outputs, or virtual mnt/user-data/outputs/...). Only final deliverables."`
}

// PresentFiles registers paths under the thread outputs directory as user-visible artifacts.
func PresentFiles(ctx context.Context, req *presentFilesRequest) (string, error) {
	st := middleware.StateFromContext(ctx)
	if st == nil {
		return "", fmt.Errorf("harness state unavailable")
	}
	if req == nil || len(req.Filepaths) == 0 {
		return "", fmt.Errorf("filepaths must not be empty")
	}
	outputsDir := strings.TrimSpace(st.ThreadData.OutputsPath)
	if outputsDir == "" {
		return "", fmt.Errorf("thread outputs path not set (thread_data middleware)")
	}
	outputsDir, err := filepath.Abs(filepath.Clean(outputsDir))
	if err != nil {
		return "", fmt.Errorf("outputs dir: %w", err)
	}

	var normalized []string
	for _, raw := range req.Filepaths {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		abs, err := resolveUnderOutputs(outputsDir, p)
		if err != nil {
			return "", err
		}
		stFile, err := os.Stat(abs)
		if err != nil {
			return "", fmt.Errorf("%s: %w", abs, err)
		}
		if stFile.IsDir() {
			return "", fmt.Errorf("cannot present a directory: %s", abs)
		}
		rel, err := filepath.Rel(outputsDir, abs)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			return "", fmt.Errorf("path outside outputs: %s", raw)
		}
		vpath := outputsVirtualPrefix + "/" + filepath.ToSlash(rel)
		normalized = append(normalized, vpath)
	}

	if len(normalized) == 0 {
		return "", fmt.Errorf("no valid file paths after filtering")
	}

	mergeArtifactList(st, normalized)

	var b strings.Builder
	b.WriteString("Successfully presented files (virtual paths for /threads/{id}/artifacts/...):\n")
	for _, v := range normalized {
		b.WriteString("- ")
		b.WriteString(v)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String()), nil
}

func resolveUnderOutputs(outputsDir string, raw string) (string, error) {
	p := strings.TrimSpace(strings.ReplaceAll(raw, "\\", "/"))
	p = strings.TrimPrefix(p, "/")

	// Virtual: mnt/user-data/outputs/...
	if strings.HasPrefix(p, outputsVirtualPrefix+"/") || p == outputsVirtualPrefix {
		rel := strings.TrimPrefix(p, outputsVirtualPrefix)
		rel = strings.Trim(rel, "/")
		return filepath.Abs(filepath.Join(outputsDir, filepath.FromSlash(rel)))
	}
	// Legacy Deer-style /mnt/user-data/outputs/...
	if strings.HasPrefix(p, "mnt/user-data/outputs/") || p == "mnt/user-data/outputs" {
		rel := strings.TrimPrefix(p, "mnt/user-data/outputs")
		rel = strings.Trim(rel, "/")
		return filepath.Abs(filepath.Join(outputsDir, filepath.FromSlash(rel)))
	}

	candidate := filepath.Clean(raw)
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(outputsDir, raw)
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	outClean := filepath.Clean(outputsDir) + string(os.PathSeparator)
	absClean := filepath.Clean(abs)
	if absClean != filepath.Clean(outputsDir) && !strings.HasPrefix(absClean+string(os.PathSeparator), outClean) {
		return "", fmt.Errorf("only files under outputs can be presented: %s", raw)
	}
	return absClean, nil
}

func mergeArtifactList(st *state.State, add []string) {
	if st == nil || len(add) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(st.Artifacts)+len(add))
	var out []string
	for _, x := range st.Artifacts {
		x = strings.TrimSpace(x)
		if x == "" {
			continue
		}
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	for _, x := range add {
		if _, ok := seen[x]; ok {
			continue
		}
		seen[x] = struct{}{}
		out = append(out, x)
	}
	st.Artifacts = out
}
