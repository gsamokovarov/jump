package cmd

import (
	"os"
	p "path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gsamokovarov/assert"
	"github.com/gsamokovarov/jump/cli"
	"github.com/gsamokovarov/jump/config"
	s "github.com/gsamokovarov/jump/scoring"
)

func Test_cdCmd(t *testing.T) {
	t.Run("basic fuzzy matching", func(t *testing.T) {
		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p.Join(td, "web-console"), s.Score{Weight: 100, Age: s.Now}),
				entry(p.Join(td, "/client/website"), s.Score{Weight: 90, Age: s.Now}),
			},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"wc"}, conf))
		})

		assert.True(t, strings.Contains(output, p.Join(td, "web-console")))
	})

	t.Run("no entries", func(t *testing.T) {
		conf := &config.InMemory{}

		output := capture(&os.Stderr, func() {
			assert.Nil(t, cdCmd(cli.Args{"wc"}, conf))
		})

		assert.Equal(t, noEntriesMessage, output)
	})

	t.Run("multiple arguments as separators", func(t *testing.T) {
		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p.Join(td, "web-console"), s.Score{Weight: 100, Age: s.Now}),
				entry(p.Join(td, "/client/website"), s.Score{Weight: 90, Age: s.Now}),
			},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"cl", "web"}, conf))
		})

		assert.True(t, strings.Contains(output, p.Join(td, "/client/website")))
	})

	t.Run("absolute path", func(t *testing.T) {
		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p.Join(td, "web-console"), s.Score{Weight: 100, Age: s.Now}),
				entry(p.Join(td, "/client/website"), s.Score{Weight: 90, Age: s.Now}),
			},
		}

		absolutePath := p.Join(td, "client")

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{absolutePath}, conf))
		})

		assert.Equal(t, absolutePath+"\n", output)
	})

	t.Run("exact match with insufficient length", func(t *testing.T) {
		p1 := p.Join(td, "web-console")
		p2 := p.Join(td, "/client/webcon")
		p3 := p.Join(td, "web")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p3, s.Score{Weight: 80, Age: s.Now}),
				entry(p2, s.Score{Weight: 90, Age: s.Now}),
				entry(p1, s.Score{Weight: 100, Age: s.Now}),
			},
		}

		// You have to type at least 5 characters here to trigger the exact match
		// here to avoid jumps to popular `app`, `src`, `test`, `spec` or the likes
		// that are common to project structures.
		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"web"}, conf))
		})

		assert.NotEqual(t, p3+"\n", output)
	})

	t.Run("exact match with sufficient length", func(t *testing.T) {
		p1 := p.Join(td, "web-console")
		p2 := p.Join(td, "/client/webcon")
		p3 := p.Join(td, "web")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p3, s.Score{Weight: 80, Age: s.Now}),
				entry(p2, s.Score{Weight: 90, Age: s.Now}),
				entry(p1, s.Score{Weight: 100, Age: s.Now}),
			},
		}

		// If someone typed a dir exactly, jump straight to it.
		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"webcon"}, conf))
		})

		assert.Equal(t, p2+"\n", output)
	})

	t.Run("implicit config space", func(t *testing.T) {
		p1 := p.Join(td, "web-console")
		p2 := p.Join(td, "/client/webcon")
		p3 := p.Join(td, "web")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p3, s.Score{Weight: 80, Age: s.Now}),
				entry(p2, s.Score{Weight: 90, Age: s.Now}),
				entry(p1, s.Score{Weight: 100, Age: s.Now}),
			},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"cli", "web"}, conf))
		})

		assert.Equal(t, p2+"\n", output)
	})

	t.Run("explicit config space", func(t *testing.T) {
		p1 := p.Join(td, "web-console")
		p2 := p.Join(td, "/client/webcon")
		p3 := p.Join(td, "web")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p3, s.Score{Weight: 80, Age: s.Now}),
				entry(p2, s.Score{Weight: 90, Age: s.Now}),
				entry(p1, s.Score{Weight: 100, Age: s.Now}),
			},
			Settings: config.Settings{Space: config.SpaceSlash},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"cli", "web"}, conf))
		})

		assert.Equal(t, p2+"\n", output)
	})

	t.Run("acts like cd for direct children", func(t *testing.T) {
		baseDir := p.Join(td, "client")
		childDir := "web/"

		conf := &config.InMemory{
			Entries: s.Entries{},
		}

		t.Chdir(td)

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{baseDir, childDir}, conf))
		})

		expectedPath := p.Join(td, childDir)
		assert.Equal(t, expectedPath+"\n", output)
	})

	t.Run("based mode", func(t *testing.T) {
		baseDir := p.Join(td, "client")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(p.Join(baseDir, "website"), s.Score{Weight: 100, Age: s.Now}),
				entry(p.Join(baseDir, "webtools"), s.Score{Weight: 90, Age: s.Now}),
				entry(p.Join(td, "web-console"), s.Score{Weight: 200, Age: s.Now}), // Higher score but not under baseDir
			},
		}

		t.Run("finds entry under base directory", func(t *testing.T) {
			output := capture(&os.Stdout, func() {
				assert.Nil(t, cdCmd(cli.Args{baseDir, "website"}, conf))
			})

			assert.Equal(t, p.Join(baseDir, "website")+"\n", output)
		})

		t.Run("fuzzy matches under base directory", func(t *testing.T) {
			output := capture(&os.Stdout, func() {
				assert.Nil(t, cdCmd(cli.Args{baseDir, "web"}, conf))
			})

			assert.Equal(t, p.Join(baseDir, "website")+"\n", output)
		})

		t.Run("returns base directory when no matches found", func(t *testing.T) {
			conf := &config.InMemory{
				Entries: s.Entries{},
			}

			output := capture(&os.Stdout, func() {
				assert.Nil(t, cdCmd(cli.Args{baseDir, "foo"}, conf))
			})

			assert.Equal(t, baseDir+"\n", output)
		})

		t.Run("ignores entries outside base directory", func(t *testing.T) {
			// Even though web-console has higher score, it should not be returned
			// because it's not under the base directory
			output := capture(&os.Stdout, func() {
				assert.Nil(t, cdCmd(cli.Args{baseDir, "web"}, conf))
			})

			assert.NotEqual(t, p.Join(td, "web-console")+"\n", output)
			assert.Equal(t, p.Join(baseDir, "website")+"\n", output)
		})

		t.Run("direct children", func(t *testing.T) {
			baseDir := td
			childDir := "web/"

			conf := &config.InMemory{
				Entries: s.Entries{},
			}

			t.Chdir(td)

			output := capture(&os.Stdout, func() {
				assert.Nil(t, cdCmd(cli.Args{baseDir, childDir}, conf))
			})

			// Should return the direct child path since td/web exists
			assert.Equal(t, p.Join(baseDir, childDir)+"\n", output)
		})
	})
}

func Test_cdCmd_staleEntry(t *testing.T) {
	t.Run("keeps entries outside base directory", func(t *testing.T) {
		baseDir := p.Join(td, "client")
		stale := p.Join(baseDir, "gone")
		other := p.Join(td, "web-console")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(other, s.Score{Weight: 100, Age: s.Now}),
				entry(stale, s.Score{Weight: 90, Age: s.Now}),
			},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{baseDir, "gone"}, conf))
		})

		// The stale entry is removed, but the entries outside the base must stay.
		assert.Equal(t, baseDir+"\n", output)
		assert.Len(t, 1, conf.Entries)
		assert.Equal(t, other, conf.Entries[0].Path)
	})

	t.Run("keeps reverse jumping on track", func(t *testing.T) {
		stale := p.Join(td, "web-gone")
		console := p.Join(td, "web-console")
		web := p.Join(td, "web")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(stale, s.Score{Weight: 300, Age: s.Now}),
				entry(console, s.Score{Weight: 200, Age: s.Now}),
				entry(web, s.Score{Weight: 100, Age: s.Now}),
			},
		}

		// The stale entry ranks first, gets removed and the next one is picked.
		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"web"}, conf))
		})

		assert.Equal(t, console+"\n", output)
		assert.Len(t, 2, conf.Entries)

		// A bare j continues from the entry after the one just picked. The shell
		// remembers the search and counts the retries.
		conf.Search = config.Search{Term: "web", Index: 1}

		output = capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{}, conf))
		})

		assert.Equal(t, web+"\n", output)
	})
}

func Test_cdCmd_behindSymlink(t *testing.T) {
	t.Run("finds entry under base directory spelled by git", func(t *testing.T) {
		real, link := symlinkedDirs(t, "repo", "repo/shell", "shop")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(filepath.Join(link, "shop"), s.Score{Weight: 200, Age: s.Now}),
				entry(filepath.Join(link, "repo/shell"), s.Score{Weight: 100, Age: s.Now}),
			},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{filepath.Join(real, "repo"), "sh"}, conf))
		})

		assert.Equal(t, filepath.Join(link, "repo/shell")+"\n", output)
	})

	t.Run("returns base directory spelled like the current directory", func(t *testing.T) {
		real, link := symlinkedDirs(t, "repo/shell", "repo/shell")

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{filepath.Join(real, "repo")}, &config.InMemory{}))
		})

		assert.Equal(t, filepath.Join(link, "repo")+"\n", output)
	})

	t.Run("skips the current directory", func(t *testing.T) {
		_, link := symlinkedDirs(t, "repo", "repo", "report")

		conf := &config.InMemory{
			Entries: s.Entries{
				entry(filepath.Join(link, "repo"), s.Score{Weight: 200, Age: s.Now}),
				entry(filepath.Join(link, "report"), s.Score{Weight: 100, Age: s.Now}),
			},
		}

		output := capture(&os.Stdout, func() {
			assert.Nil(t, cdCmd(cli.Args{"rep"}, conf))
		})

		assert.Equal(t, filepath.Join(link, "report")+"\n", output)
	})
}

// symlinkedDirs creates dirs in a temporary directory and changes into cwd
// through a symlink to it. It returns the real and the symlinked spelling.
func symlinkedDirs(t *testing.T, cwd string, dirs ...string) (real, link string) {
	real, err := filepath.EvalSymlinks(t.TempDir())
	assert.Nil(t, err)

	for _, dir := range dirs {
		assert.Nil(t, os.MkdirAll(filepath.Join(real, "data", dir), 0o755))
	}

	link = filepath.Join(real, "link")
	assert.Nil(t, os.Symlink(filepath.Join(real, "data"), link))

	t.Chdir(filepath.Join(link, cwd))
	t.Setenv("PWD", filepath.Join(link, cwd))

	return filepath.Join(real, "data"), link
}
