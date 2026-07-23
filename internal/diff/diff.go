// Package diff compares two parsed environment files key by key.
package diff

import (
	"sort"

	"github.com/etteqatar/envdiff-cli/internal/envfile"
)

// Kind classifies a single key-level difference.
type Kind string

const (
	// KindAdded marks keys that only exist in the right file.
	KindAdded Kind = "added"
	// KindRemoved marks keys that only exist in the left file.
	KindRemoved Kind = "removed"
	// KindChanged marks keys whose values differ between the files.
	KindChanged Kind = "changed"
)

// Change is one difference between the left and right file.
type Change struct {
	Kind  Kind
	Key   string
	Left  string
	Right string
}

// Result holds every difference found between two files.
type Result struct {
	Left    string
	Right   string
	Changes []Change
}

// Empty reports whether the two files agree on every key.
func (r Result) Empty() bool {
	return len(r.Changes) == 0
}

// Compare diffs left against right, returning changes sorted by key.
func Compare(left, right *envfile.File) Result {
	result := Result{Left: left.Path, Right: right.Path}
	leftValues := index(left)
	rightValues := index(right)
	keys := make([]string, 0, len(leftValues)+len(rightValues))
	for key := range leftValues {
		keys = append(keys, key)
	}
	for key := range rightValues {
		if _, seen := leftValues[key]; !seen {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		leftValue, inLeft := leftValues[key]
		rightValue, inRight := rightValues[key]
		switch {
		case !inLeft:
			result.Changes = append(result.Changes, Change{Kind: KindAdded, Key: key, Right: rightValue})
		case !inRight:
			result.Changes = append(result.Changes, Change{Kind: KindRemoved, Key: key, Left: leftValue})
		case leftValue != rightValue:
			result.Changes = append(result.Changes, Change{Kind: KindChanged, Key: key, Left: leftValue, Right: rightValue})
		}
	}
	return result
}

func index(file *envfile.File) map[string]string {
	values := make(map[string]string, len(file.Entries))
	for _, entry := range file.Entries {
		values[entry.Key] = entry.Value
	}
	return values
}
