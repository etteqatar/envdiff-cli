package diff_test

import (
	"strings"
	"testing"

	"github.com/etteqatar/envdiff-cli/internal/diff"
	"github.com/etteqatar/envdiff-cli/internal/envfile"
)

func parse(t *testing.T, name, body string) *envfile.File {
	t.Helper()
	file, err := envfile.Read(name, strings.NewReader(body))
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return file
}

func TestCompareKinds(t *testing.T) {
	left := parse(t, "left.env", "DB_POOL=10\nREGION=eu\nLEGACY=1\n")
	right := parse(t, "right.env", "DB_POOL=20\nREGION=eu\nFEATURE=beta\n")
	result := diff.Compare(left, right)
	if len(result.Changes) != 3 {
		t.Fatalf("expected 3 changes, got %d", len(result.Changes))
	}
	want := []struct {
		kind diff.Kind
		key  string
	}{
		{diff.KindChanged, "DB_POOL"},
		{diff.KindAdded, "FEATURE"},
		{diff.KindRemoved, "LEGACY"},
	}
	for i, expect := range want {
		got := result.Changes[i]
		if got.Kind != expect.kind || got.Key != expect.key {
			t.Errorf("change %d = %s %s, want %s %s", i, got.Kind, got.Key, expect.kind, expect.key)
		}
	}
}

func TestCompareClean(t *testing.T) {
	left := parse(t, "a.env", "# comment\nFOO=bar\n")
	right := parse(t, "b.env", "export FOO=\"bar\"\n")
	if result := diff.Compare(left, right); !result.Empty() {
		t.Fatalf("expected no changes, got %v", result.Changes)
	}
}

func TestCompareDuplicateLastWins(t *testing.T) {
	left := parse(t, "a.env", "FOO=one\nFOO=two\n")
	right := parse(t, "b.env", "FOO=two\n")
	if result := diff.Compare(left, right); !result.Empty() {
		t.Fatal("expected the last assignment to win")
	}
}

func TestReadQuotedValues(t *testing.T) {
	file := parse(t, "q.env", "A=\"one two\"\nB='three'\nC=plain\n")
	cases := map[string]string{"A": "one two", "B": "three", "C": "plain"}
	for key, want := range cases {
		got, ok := file.Lookup(key)
		if !ok || got != want {
			t.Errorf("Lookup(%q) = %q, %v; want %q", key, got, ok, want)
		}
	}
}

func TestReadRejectsBadLines(t *testing.T) {
	if _, err := envfile.Read("bad.env", strings.NewReader("NOEQUALS\n")); err == nil {
		t.Fatal("expected error for missing '='")
	}
	if _, err := envfile.Read("bad.env", strings.NewReader("1BAD=x\n")); err == nil {
		t.Fatal("expected error for invalid key")
	}
}
