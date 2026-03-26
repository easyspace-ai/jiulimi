package presentfile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestResolveUnderOutputs(t *testing.T) {
	tmp := t.TempDir()
	outputs := filepath.Join(tmp, "out")
	if err := os.MkdirAll(outputs, 0755); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(outputs, "sub", "a.txt")
	if err := os.MkdirAll(filepath.Dir(inner), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inner, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	absInner, _ := filepath.Abs(inner)

	t.Run("relative", func(t *testing.T) {
		got, err := resolveUnderOutputs(outputs, "sub/a.txt")
		if err != nil {
			t.Fatal(err)
		}
		if got != absInner {
			t.Fatalf("got %q want %q", got, absInner)
		}
	})

	t.Run("absolute_under_outputs", func(t *testing.T) {
		got, err := resolveUnderOutputs(outputs, absInner)
		if err != nil {
			t.Fatal(err)
		}
		if got != absInner {
			t.Fatalf("got %q want %q", got, absInner)
		}
	})

	t.Run("virtual_mnt", func(t *testing.T) {
		got, err := resolveUnderOutputs(outputs, "mnt/user-data/outputs/sub/a.txt")
		if err != nil {
			t.Fatal(err)
		}
		if got != absInner {
			t.Fatalf("got %q want %q", got, absInner)
		}
	})

	t.Run("outside_rejected", func(t *testing.T) {
		outside := filepath.Join(tmp, "secret.txt")
		_ = os.WriteFile(outside, []byte("y"), 0644)
		_, err := resolveUnderOutputs(outputs, outside)
		if err == nil {
			t.Fatal("expected error for path outside outputs")
		}
	})

	if runtime.GOOS != "windows" {
		t.Run("unix_absolute_outside", func(t *testing.T) {
			_, err := resolveUnderOutputs(outputs, "/etc/passwd")
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
