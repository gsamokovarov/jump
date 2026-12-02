package cmd

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gsamokovarov/jump/cli"
	"github.com/gsamokovarov/jump/config"
)

var errNoEntries = errors.New("no entries in the database")

const noEntriesMessage = `Jump's database is empty. This could mean:

1. You are running jump for the first time. Have you integrated jump with your
   shell? Run the following command for help:
	
       $ jump shell

   If you have run the integration, enter a few directories in a new shell to
   populate the database.

   Are you coming from autojump or z? You can import their existing scoring
   databases into jump with:

       $ jump import

2. The database is corrupted. You can open an issue on jump's issue tracker
   at https://github.com/gsamokovarov/jump/issues.
`

func cdCmd(args cli.Args, conf config.Config) error {
	settings := conf.ReadSettings()

	var term, baseDir string
	if filepath.IsAbs(args.First()) && dirIsAccessible(args.First()) {
		baseDir = cwdAncestor(args.First())

		if len(args) == 1 {
			cli.Outf("%s\n", baseDir)
			return nil
		}

		term = termFromArgs(args.Rest(), settings)
	} else {
		term = termFromArgs(args, settings)
	}

	path, err := cdEntry(term, baseDir, settings, conf)
	if errors.Is(err, errNoEntries) {
		cli.Errf(noEntriesMessage)
		return nil
	} else if err != nil {
		return err
	}

	cli.Outf("%s\n", path)

	return nil
}

func cdEntry(term, baseDir string, settings config.Settings, conf config.Config) (string, error) {
	index, search := 0, conf.ReadSearch()

	// If we happen to match the last term, e.g. j is called with no
	// arguments then retry the previous search. The shell remembers the
	// arguments of the last jump separated by spaces and counts the retries.
	if term == "" {
		term, index = termFromArgs(strings.Fields(search.Term), settings), search.Index
	} else {
		// If there is a term given, first see if there is a pin for
		// it and if so, always follow it.
		if dir, found := conf.FindPin(term); found {
			// Except if we land on the current directory again. Then
			// ignore the term.
			if !sameDir(dir, ".") {
				return dir, nil
			}
		}
	}

	// If the term names an existing directory, like a completed path or one
	// under the cwd, act like cd and just go there. On Windows the path can
	// be typed with either kind of separator.
	if strings.Contains(filepath.ToSlash(term), "/") {
		if path, err := filepath.Abs(term); err == nil && dirIsAccessible(path) {
			return path, nil
		}
	}

	// The entries are read only now, as the pins and the existing
	// directories above don't need them.
	entries, err := conf.ReadEntries()
	if err != nil {
		return "", err
	}

	candidates := entries
	if baseDir != "" {
		candidates = entries.Under(baseDir)
	}

	ranked := candidates.Ranked(term)

	removed := false
	for ; index < len(ranked); index++ {
		entry := ranked[index]

		// Remove the entries that no longer exists.
		if _, err := os.Stat(entry.Path); errors.Is(err, fs.ErrNotExist) && !settings.Preserve {
			entries.Remove(entry.Path)
			removed = true
			continue
		}

		// Jump to the next entry, if the jump is going to land on the
		// current directory.
		if !sameDir(entry.Path, ".") {
			break
		}
	}

	// Save the entries once, no matter how many of them were removed.
	if removed {
		conf.WriteEntries(entries)
	}

	if index < len(ranked) {
		return ranked[index].Path, nil
	}

	// If we're given a base directory, and there is no match, go to the base.
	if baseDir != "" {
		return baseDir, nil
	}

	return "", errNoEntries
}

// cwdAncestor returns path spelled the way the current directory is, when
// path is the current directory or one of its ancestors. Git resolves the
// symlinks in the base directory, while the entries are kept as the shell
// spelled them.
func cwdAncestor(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return path
	}

	for dir := cwd; ; dir = filepath.Dir(dir) {
		if sameDir(dir, path) {
			return dir
		}

		if filepath.Dir(dir) == dir {
			return path
		}
	}
}

// sameDir reports whether both paths lead to the same existing directory, even
// if one of them goes through a symlink.
func sameDir(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}

	bi, err := os.Stat(b)
	if err != nil {
		return false
	}

	return os.SameFile(ai, bi)
}

func dirIsAccessible(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}

	return fi.IsDir()
}

func init() {
	cli.RegisterCommand("cd", "Fuzzy match a directory to jump to.", cdCmd)
}
