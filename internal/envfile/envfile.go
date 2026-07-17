// Package envfile parses captured environment files into ordered entries.
package envfile

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Entry is one KEY=VALUE assignment found in an environment file.
type Entry struct {
	Key   string
	Value string
	Line  int
}

// File is a parsed environment file plus its source path.
type File struct {
	Path    string
	Entries []Entry
}

// Lookup returns the value bound to key; the last assignment wins.
func (f *File) Lookup(key string) (string, bool) {
	value, ok := "", false
	for _, entry := range f.Entries {
		if entry.Key == key {
			value, ok = entry.Value, true
		}
	}
	return value, ok
}

// Parse reads and parses the environment file at path.
func Parse(path string) (*File, error) {
	handle, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer handle.Close()
	return Read(path, handle)
}

// Read parses assignments from r, tagging errors with path and line number.
func Read(path string, r io.Reader) (*File, error) {
	file := &File{Path: path}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; scanner.Scan(); line++ {
		entry, ok, err := parseLine(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		if !ok {
			continue
		}
		entry.Line = line
		file.Entries = append(file.Entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

func parseLine(raw string) (Entry, bool, error) {
	line := strings.TrimSpace(raw)
	if line == "" || strings.HasPrefix(line, "#") {
		return Entry{}, false, nil
	}
	line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
	key, rest, found := strings.Cut(line, "=")
	if !found {
		return Entry{}, false, fmt.Errorf("missing '=' in assignment")
	}
	key = strings.TrimSpace(key)
	if !validKey(key) {
		return Entry{}, false, fmt.Errorf("invalid key %q", key)
	}
	return Entry{Key: key, Value: unquote(strings.TrimSpace(rest))}, true, nil
}

func validKey(key string) bool {
	if key == "" {
		return false
	}
	for i, r := range key {
		switch {
		case r == '_', r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return true
}

func unquote(value string) string {
	if len(value) < 2 {
		return value
	}
	quote := value[0]
	if (quote != '"' && quote != '\'') || value[len(value)-1] != quote {
		return value
	}
	return value[1 : len(value)-1]
}
