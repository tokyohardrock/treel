package main

import (
	"cmp"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gobwas/glob"
	pflag "github.com/spf13/pflag"
)

type sort int

const (
	none sort = iota
	alphabetically
	modTime
)

var (
	recursionLevel        = math.MaxInt64
	allFiles              = false
	directoriesOnly       = false
	pruneEmptyDirectories = false
	directoriesFirst      = false
	filesFirst            = false
	sortType              = none
	reverseSort           = false
)

var (
	include *glob.Pattern
	exclude *glob.Pattern
)

const (
	directoryColor = 34
	errorColor     = 31
)

const (
	pipe          = "│"
	indent        = "  "
	branch        = "├──"
	closingBranch = "╰──"
)

type entryMeadata struct {
	name           string
	isDir          bool
	path           string
	level          int
	isClosingEntry bool
}

func containsAtLeastOneFile(root string) bool {
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}

	for _, e := range entries {
		if !allFiles && e.Name()[0] == '.' {
			continue
		}

		if !e.IsDir() {
			return true
		}
		if containsAtLeastOneFile(filepath.Join(root, e.Name())) {
			return true
		}
	}

	return false
}

type entryWithModTime struct {
	entry          os.DirEntry
	normalizedName string
	modTime        time.Time
	err            error
}

func sortEntries(entries []os.DirEntry) {
	reverse := 1
	if reverseSort {
		reverse = -1
	}

	switch sortType {
	case alphabetically:
		wrapped := make([]entryWithModTime, len(entries))
		for i, e := range entries {
			wrapped[i] = entryWithModTime{entry: e, normalizedName: strings.ToLower(e.Name())}
		}

		slices.SortStableFunc(wrapped, func(a, b entryWithModTime) int {
			if c := cmp.Compare(a.normalizedName, b.normalizedName); c != 0 {
				return c * reverse
			}
			return 0
		})

		for i, w := range wrapped {
			entries[i] = w.entry
		}
	case modTime:
		wrapped := make([]entryWithModTime, len(entries))
		for i, e := range entries {
			info, err := e.Info()
			var mt time.Time
			if err == nil {
				mt = info.ModTime()
			}
			wrapped[i] = entryWithModTime{entry: e, modTime: mt, err: err}
		}

		slices.SortStableFunc(wrapped, func(a, b entryWithModTime) int {
			if a.err != nil && b.err != nil {
				return 0
			}
			if a.err != nil {
				return reverse
			}
			if b.err != nil {
				return -reverse
			}
			return a.modTime.Compare(b.modTime) * reverse
		})

		for i, w := range wrapped {
			entries[i] = w.entry
		}
	}
}

type walkDirResult struct {
	entries    []entryMeadata
	hasInclude bool
}

func walkDir(root string, level int) walkDirResult {
	if level == recursionLevel {
		return walkDirResult{}
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return walkDirResult{}
	}

	if !allFiles {
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
			return e.Name()[0] == '.'
		})
	}

	if directoriesOnly && level == 0 {
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
			return !e.IsDir()
		})
	}

	if exclude != nil {
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
			return exclude.Match(filepath.Join(root, e.Name()))
		})
	}

	edge := 0
	if directoriesFirst || filesFirst {
		for i, e := range entries {
			if !(directoriesFirst && entries[i].IsDir()) && !(filesFirst && !entries[i].IsDir()) {
				continue
			}
			copy(entries[edge+1:i+1], entries[edge:i])
			entries[edge], edge = e, edge+1
		}
	}

	if sortType != none {
		sortEntries(entries[:edge])
		sortEntries(entries[edge:])
	}

	result := walkDirResult{}

	resultEntries := make([]entryMeadata, 0, len(entries))
	for i, e := range entries {
		path := filepath.Join(root, e.Name())

		if !e.IsDir() {
			if include != nil && !include.Match(path) {
				continue
			}
			result.hasInclude = true
			resultEntries = append(resultEntries, entryMeadata{
				name:           e.Name(),
				isDir:          e.IsDir(),
				path:           path,
				level:          level,
				isClosingEntry: i == len(entries)-1,
			})
			continue
		}

		resultEntries = append(resultEntries, entryMeadata{
			name:           e.Name(),
			isDir:          e.IsDir(),
			path:           path,
			level:          level,
			isClosingEntry: i == len(entries)-1,
		})

		if pruneEmptyDirectories && level+1 >= recursionLevel && containsAtLeastOneFile(path) {
			continue
		}

		content := walkDir(path, level+1)

		if (pruneEmptyDirectories && len(content.entries) == 0) ||
			(include != nil && !content.hasInclude) {
			resultEntries = resultEntries[:len(resultEntries)-1]
			continue
		}

		result.hasInclude = include != nil && true

		closingEntryIdx := -1
		for i := range content.entries {
			if directoriesOnly && !content.entries[i].isDir {
				continue
			}
			if content.entries[i].level == level+1 {
				closingEntryIdx = len(resultEntries)
			}
			resultEntries = append(resultEntries, content.entries[i])
		}
		if closingEntryIdx != -1 {
			resultEntries[closingEntryIdx].isClosingEntry = true
		}
	}

	if level == 0 {
		closingEntryIdx := -1
		for i := range resultEntries {
			if resultEntries[i].level == 0 {
				closingEntryIdx = i
			}
		}
		if closingEntryIdx != -1 {
			resultEntries[closingEntryIdx].isClosingEntry = true
		}
	}

	result.entries = resultEntries
	return result
}

func drawTree(entries []entryMeadata) {
	prefix := make([]string, 0, 16)
	lineNumber, lineNumMaxLen := int64(0), len(strconv.Itoa(len(entries)))
	for _, e := range entries {
		for len(prefix) > e.level {
			prefix = prefix[:len(prefix)-1]
		}

		b := branch
		if e.isClosingEntry {
			b = closingBranch
		}
		lineNumStr := strconv.FormatInt(lineNumber, 36)
		name := e.name
		if e.isDir {
			name = strings.Join([]string{fmt.Sprintf("\033[1;%dm", directoryColor), e.name, "\033[0m"}, "")
		}
		fmt.Println(
			strings.Join(
				[]string{
					lineNumStr,
					strings.Repeat(" ", lineNumMaxLen-len(lineNumStr)),
					strings.Join(prefix, ""),
					b,
					name,
				},
				""),
		)
		lineNumber++

		if e.isDir {
			continuation := pipe + indent
			if e.isClosingEntry {
				continuation = "   "
			}
			prefix = append(prefix, continuation)
		}
	}
}

func exists(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}

func main() {
	pflag.CommandLine.SortFlags = false

	pflag.IntVarP(&recursionLevel, "level", "L", math.MaxInt64, "Determines the recursion depth when traversing a directory tree.")
	pflag.BoolVarP(&allFiles, "all", "a", false, "All files are printed. By default tree does not print hidden files (those beginning with a dot `.').")
	pflag.BoolVarP(&directoriesOnly, "dirs-only", "d", false, "List directories only.")
	pflag.FuncP("include", "P", "List only those files that match the wild-card pattern.", func(s string) error {
		include = glob.MustCompile(s)
		return nil
	})
	pflag.FuncP("exclude", "I", "Do not list those files that match the wild-card pattern.", func(s string) error {
		exclude = glob.MustCompile(s)
		return nil
	})
	pflag.BoolVarP(&pruneEmptyDirectories, "prune", "p", false, "Makes tree prune empty directories from the output.")
	pflag.BoolVar(&directoriesFirst, "dirs-first", false, "List directories before files.")
	pflag.BoolVar(&filesFirst, "files-first", false, "List files before directories.")
	pflag.BoolFunc("alpha", "Sort the output alphabetically.", func(s string) error {
		enabled, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		if enabled {
			sortType = alphabetically
		}
		return nil
	})
	pflag.BoolFunc("mtime", "Sort the output by last modification time.", func(s string) error {
		enabled, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		if enabled {
			sortType = modTime
		}
		return nil
	})
	pflag.BoolVar(&reverseSort, "rev", false, "Sort the output in reverse order.")

	fullBase36 := pflag.StringP("full", "f", "", "Prints the file/directory full path. Takes a line number as input.")
	relativeBase36 := pflag.StringP("relative", "r", "", "Prints the file/directory relative path. Takes a line number as input.")

	pflag.Parse()

	args := pflag.Args()
	root, _ := os.Getwd()
	if len(args) > 0 && exists(args[0]) {
		root = args[0]
	} else if len(args) > 0 {
		fmt.Printf("\033[%dmERROR!\033[0m Invalid path.\n", errorColor)
		os.Exit(1)
	}

	entries := walkDir(root, 0).entries

	var full, relative int64 = -1, -1
	var err error

	if *fullBase36 != "" {
		full, err = strconv.ParseInt(*fullBase36, 36, 64)
		if err != nil {
			fmt.Printf("\033[%dmERROR!\033[0m Invalid line number.\n", errorColor)
			os.Exit(1)
		}
	}

	if *relativeBase36 != "" {
		relative, err = strconv.ParseInt(*relativeBase36, 36, 64)
		if err != nil {
			fmt.Printf("\033[%dmERROR!\033[0m Invalid line number.\n", errorColor)
			os.Exit(1)
		}
	}

	line := int(max(full, relative))

	if line == -1 {
		drawTree(entries)
		return
	}

	if line >= len(entries) {
		fmt.Printf("\033[%dmERROR!\033[0m Given line number is bigger than total entries.", errorColor)
		os.Exit(1)
	}

	if full != -1 {
		entry := entries[full]
		fmt.Println(entry.path)
	}
	if relative != -1 {
		entry := entries[relative]
		fmt.Println("." + strings.TrimPrefix(entry.path, root))
	}
}
