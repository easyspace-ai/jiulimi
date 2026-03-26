package tests

import (
	"go/parser"
	"go/token"
	"testing"
)

// TestHarnessNeverImportsApp ensures pkg/harness never imports internal/app or pkg/models (persistence).
func TestHarnessNeverImportsApp(t *testing.T) {
	fset := token.NewFileSet()

	// Parse all files under pkg/harness
	pkgs, err := parser.ParseDir(fset, "../pkg/harness", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatalf("Failed to parse harness directory: %v", err)
	}

	for _, pkg := range pkgs {
		for filename, file := range pkg.Files {
			for _, imp := range file.Imports {
				path := imp.Path.Value

				// Check for forbidden imports
				if contains(path, `"lginx/internal/app"`) ||
					contains(path, `"lginx/internal"`) {
					t.Fatalf("Forbidden import in harness: %s imports %s", filename, path)
				}
				if contains(path, `"lginx/pkg/models"`) {
					t.Fatalf("Forbidden import in harness (use pkg/agentstore at app boundary): %s imports %s", filename, path)
				}
			}
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[1:len(s)-1] == substr[1:len(substr)-1]
}
