package scoring

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Entries represents the scored directories in the database.
type Entries []*Entry

// Find finds an entry by a given path.
//
// If the entry isn't found, (nil, false) is returned.
func (e Entries) Find(path string) (*Entry, bool) {
	for _, entry := range e {
		if entry.Path == path {
			return entry, true
		}
	}

	return nil, false
}

// Remove an entry by its path.
func (e *Entries) Remove(path string) bool {
	for i, entry := range *e {
		if entry.Path == path {
			*e = slices.Delete(*e, i, i+1)
			return true
		}
	}

	return false
}

// Under selects entries within a specific path.
//
// The path itself and its siblings sharing the same prefix, like repo-old
// next to repo, are left out.
func (e Entries) Under(path string) Entries {
	prefix := filepath.Clean(path)
	if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		prefix += string(os.PathSeparator)
	}

	var entries Entries
	for _, entry := range e {
		if len(entry.Path) > len(prefix) && strings.HasPrefix(entry.Path, prefix) {
			entries = append(entries, entry)
		}
	}

	return entries
}

// Ranked returns a copy of the entries ordered by how well they match the
// term, best match first. Entries that match equally well are ordered by
// their score, so the more frequently visited one comes first.
//
// The match and the score of every entry are computed once, before sorting.
func (e Entries) Ranked(term string) Entries {
	type rank struct {
		entry *Entry
		match uint64
		score float64
	}

	matcher := newMatcher(term)

	ranks := make([]rank, len(e))
	for i, entry := range e {
		ranks[i] = rank{entry, matcher.match(entry.Path), entry.CalculateScore()}
	}

	slices.SortStableFunc(ranks, func(a, b rank) int {
		return cmp.Or(
			cmp.Compare(b.match, a.match),
			cmp.Compare(b.score, a.score),
		)
	})

	ranked := make(Entries, len(ranks))
	for i, rank := range ranks {
		ranked[i] = rank.entry
	}

	return ranked
}

// Matching returns the entries that contain every character of the term in
// order. As in Ranked, each part of the term is looked for in its own path
// component. An empty term matches every entry.
func (e Entries) Matching(term string) Entries {
	matcher := newMatcher(term)

	var length uint64
	for _, part := range matcher.parts {
		length += uint64(len(part))
	}

	var matching Entries
	for _, entry := range e {
		if matcher.match(entry.Path) >= length {
			matching = append(matching, entry)
		}
	}

	return matching
}

// Sort orders the entries by their score, lightest first. The database is
// kept in that order on disk.
func (e Entries) Sort() {
	slices.SortFunc(e, func(a, b *Entry) int {
		return cmp.Compare(a.CalculateScore(), b.CalculateScore())
	})
}
