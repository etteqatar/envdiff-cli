package envfile_test

import (
	"strings"
	"testing"

	"github.com/etteqatar/envdiff-cli/internal/envfile"
)

func TestReadSkipsCommentsAndBlanks(t *testing.T) {
	file, err := envfile.Read("sample.env", strings.NewReader("# heading\n\nKEY=value\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(file.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(file.Entries))
	}
	if file.Entries[0].Line != 3 {
		t.Errorf("line = %d, want 3", file.Entries[0].Line)
	}
}

func TestReadKeepsEmptyValues(t *testing.T) {
	file, err := envfile.Read("sample.env", strings.NewReader("EMPTY=\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	value, ok := file.Lookup("EMPTY")
	if !ok || value != "" {
		t.Fatalf("Lookup = %q, %v; want empty string present", value, ok)
	}
}
