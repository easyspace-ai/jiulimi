package gateway

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var officeExt = map[string]struct{}{
	".pdf": {}, ".pptx": {}, ".ppt": {}, ".docx": {}, ".doc": {}, ".xlsx": {}, ".xls": {},
}

func wantsMarkitdownConversion(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	_, ok := officeExt[ext]
	return ok
}

// tryMarkitdownToFile converts src to destMarkdown using MarkItDown when available (CLI or python -m).
func tryMarkitdownToFile(src, destMarkdown string) error {
	if _, err := exec.LookPath("markitdown"); err == nil {
		cmd := exec.Command("markitdown", src, "-o", destMarkdown)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("markitdown: %w: %s", err, stderr.String())
		}
		return nil
	}
	if py, err := exec.LookPath("python3"); err == nil {
		cmd := exec.Command(py, "-m", "markitdown", src, "-o", destMarkdown)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("python -m markitdown: %w: %s", err, stderr.String())
		}
		return nil
	}
	return fmt.Errorf("markitdown executable and python3 -m markitdown not available")
}

func stubMarkdownFallback(destMarkdown, srcBase string, convErr error) error {
	msg := fmt.Sprintf("# Conversion unavailable\n\nSource: %q\n\nInstall [MarkItDown](https://github.com/microsoft/markitdown) (`pip install markitdown`) or put `markitdown` on PATH.\n\nError: %v\n", srcBase, convErr)
	return os.WriteFile(destMarkdown, []byte(msg), 0644)
}
