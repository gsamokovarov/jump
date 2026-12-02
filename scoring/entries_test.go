package scoring

import (
	"testing"

	"github.com/gsamokovarov/assert"
)

func TestEntriesLen(t *testing.T) {
	e1 := &Entry{"/foo", Score{100, Now}}
	e2 := &Entry{"/foo/bar", Score{200, Now}}

	entries := Entries{e1, e2}
	assert.Len(t, 2, entries)
}

func TestEntriesFind(t *testing.T) {
	e1 := &Entry{"/foo", Score{100, Now}}
	e2 := &Entry{"/foo/bar", Score{200, Now}}

	entries := Entries{e1, e2}

	e, ok := entries.Find("/foo")
	assert.True(t, ok)
	assert.Equal(t, e1, e)

	e, ok = entries.Find("/foo/bar")
	assert.True(t, ok)
	assert.Equal(t, e2, e)
}

func TestEntriesRemove(t *testing.T) {
	e1 := &Entry{"/foo", Score{100, Now}}
	e2 := &Entry{"/foo/bar", Score{200, Now}}

	entries := Entries{e1, e2}

	assert.True(t, entries.Remove("/foo"))
	assert.Len(t, 1, entries)
}

func TestEntriesSort(t *testing.T) {
	e1 := &Entry{"/foo", Score{100, Now}}
	e2 := &Entry{"/foo/bar", Score{200, Now}}

	entries := Entries{e2, e1}
	entries.Sort()

	assert.Equal(t, Entries{e1, e2}, entries)
}

func TestEntriesUnder(t *testing.T) {
	e1 := &Entry{"/home", Score{100, Now}}
	e2 := &Entry{"/home/user", Score{200, Now}}
	e3 := &Entry{"/home/user/documents", Score{300, Now}}
	e4 := &Entry{"/home/user/downloads", Score{400, Now}}
	e5 := &Entry{"/var/log", Score{500, Now}}

	entries := Entries{e1, e2, e3, e4, e5}

	t.Run("returns entries under specified path", func(t *testing.T) {
		result := entries.Under("/home")
		expected := Entries{e2, e3, e4}
		assert.Equal(t, expected, result)
	})

	t.Run("returns entries under nested path", func(t *testing.T) {
		result := entries.Under("/home/user")
		expected := Entries{e3, e4}
		assert.Equal(t, expected, result)
	})

	t.Run("returns empty when no entries under path", func(t *testing.T) {
		result := entries.Under("/nonexistent")
		assert.Len(t, 0, result)
	})

	t.Run("excludes exact path match", func(t *testing.T) {
		result := entries.Under("/home/user")
		for _, entry := range result {
			assert.NotEqual(t, "/home/user", entry.Path)
		}
	})

	t.Run("excludes siblings sharing the prefix", func(t *testing.T) {
		repo := &Entry{"/work/repo", Score{100, Now}}
		lib := &Entry{"/work/repo/lib", Score{200, Now}}
		old := &Entry{"/work/repo-old", Score{300, Now}}
		oldLib := &Entry{"/work/repo-old/lib", Score{400, Now}}

		result := Entries{repo, lib, old, oldLib}.Under("/work/repo")
		assert.Equal(t, Entries{lib}, result)
	})

	t.Run("ignores a trailing separator", func(t *testing.T) {
		assert.Equal(t, entries.Under("/home/user"), entries.Under("/home/user/"))
	})

	t.Run("root includes everything but itself", func(t *testing.T) {
		root := &Entry{"/", Score{100, Now}}

		result := append(Entries{root}, entries...).Under("/")
		assert.Equal(t, entries, result)
	})
}

func TestEntriesRanked(t *testing.T) {
	t.Run("best match first", func(t *testing.T) {
		e1 := &Entry{"/Development/web-console", Score{100, Now}}
		e2 := &Entry{"/Development/website", Score{200, Now}}

		ranked := Entries{e1, e2}.Ranked("wc")

		assert.Equal(t, Entries{e1, e2}, ranked)
	})

	t.Run("heavier entry first among equal matches", func(t *testing.T) {
		e1 := &Entry{"/Development/web-client", Score{100, Now}}
		e2 := &Entry{"/Development/web-console", Score{200, Now}}

		assert.Equal(t, Entries{e2, e1}, Entries{e1, e2}.Ranked("wc"))
		assert.Equal(t, Entries{e2, e1}, Entries{e2, e1}.Ranked("wc"))
	})

	t.Run("empty term orders by score alone", func(t *testing.T) {
		e1 := &Entry{"/Development/web-client", Score{100, Now}}
		e2 := &Entry{"/Development/web-console", Score{200, Now}}

		assert.Equal(t, Entries{e2, e1}, Entries{e1, e2}.Ranked(""))
	})

	t.Run("leaves the entries untouched", func(t *testing.T) {
		e1 := &Entry{"/Development/web-client", Score{100, Now}}
		e2 := &Entry{"/Development/web-console", Score{200, Now}}

		entries := Entries{e1, e2}
		entries.Ranked("wc")

		assert.Equal(t, Entries{e1, e2}, entries)
	})
}

func TestEntriesMatching(t *testing.T) {
	t.Run("keeps the entries with every character of the term", func(t *testing.T) {
		e1 := &Entry{"/Development/web-console", Score{100, Now}}
		e2 := &Entry{"/Development/website", Score{200, Now}}
		e3 := &Entry{"/Development/neuvents", Score{300, Now}}

		assert.Equal(t, Entries{e1, e2}, Entries{e1, e2, e3}.Matching("web"))
		assert.Equal(t, Entries{e1}, Entries{e1, e2, e3}.Matching("wc"))
	})

	t.Run("needs the characters in order", func(t *testing.T) {
		e1 := &Entry{"/Development/web-console", Score{100, Now}}

		assert.Len(t, 0, Entries{e1}.Matching("cw"))
	})

	t.Run("matches every part in its own component", func(t *testing.T) {
		e1 := &Entry{"/Development/chaos/website", Score{100, Now}}
		e2 := &Entry{"/Development/society/website", Score{200, Now}}

		assert.Equal(t, Entries{e1}, Entries{e1, e2}.Matching("ch/web"))
		assert.Len(t, 0, Entries{e1, e2}.Matching("web/ch"))
	})

	t.Run("is case-sensitive with a capital letter", func(t *testing.T) {
		e1 := &Entry{"/Users/genadi/Development", Score{100, Now}}
		e2 := &Entry{"/Users/genadi/dev-tools", Score{200, Now}}

		assert.Equal(t, Entries{e1, e2}, Entries{e1, e2}.Matching("dev"))
		assert.Equal(t, Entries{e1}, Entries{e1, e2}.Matching("Dev"))
	})

	t.Run("empty term matches every entry", func(t *testing.T) {
		e1 := &Entry{"/Development/web-client", Score{100, Now}}
		e2 := &Entry{"/Development/web-console", Score{200, Now}}

		assert.Equal(t, Entries{e1, e2}, Entries{e1, e2}.Matching(""))
	})
}
