package main

import (
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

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
	closingBranch = "└──"
)

type entryMeadata struct {
	name           string
	isDir          bool
	path           string
	level          int
	isClosingEntry bool
}

func dirContains(root string, pattern *glob.Pattern, level *int) bool {
	if level != nil && *level == recursionLevel-1 {
		return false
	}

	var next *int
	if level != nil {
		next = new(int)
		*next = *level + 1
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}

	for _, e := range entries {
		if !allFiles && e.Name()[0] == '.' {
			continue
		}

		path := filepath.Join(root, e.Name())
		if !e.IsDir() && (pattern == nil || pattern.Match(path)) {
			return true
		}
		if dirContains(path, pattern, next) {
			return true
		}
	}

	return false
}

func sortEntries(entries []os.DirEntry) {
	reverse := 1
	if reverseSort {
		reverse = -1
	}
	slices.SortStableFunc(entries, func(a, b os.DirEntry) int {
		switch sortType {
		case alphabetically:
			if strings.ToLower(a.Name()) < strings.ToLower(b.Name()) {
				return reverse * (-1)
			}
			return reverse
		case modTime:
			infoA, errA := a.Info()
			infoB, errB := b.Info()
			if errA != nil || errB != nil {
				return 0
			}
			if infoA.ModTime().Before(infoB.ModTime()) {
				return reverse * (-1)
			}
			return reverse
		}
		return 0
	})
}

func walkDir(root string, level int) []entryMeadata {
	if level == recursionLevel {
		return nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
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

	paths := make([]string, len(entries))
	for i := range entries {
		paths[i] = filepath.Join(root, entries[i].Name())
	}

	pruneEntry := func(i int) int {
		entries = slices.Delete(entries, i, i+1)
		paths = slices.Delete(paths, i, i+1)
		return i - 1
	}
	if include != nil {
		for i := 0; i < len(entries); i++ {
			if entries[i].IsDir() {
				levelPtr := new(int)
				*levelPtr = level
				if !dirContains(paths[i], include, levelPtr) {
					i = pruneEntry(i)
				}
				continue
			}
			if !include.Match(paths[i]) {
				i = pruneEntry(i)
			}
		}
	}
	if exclude != nil {
		for i := 0; i < len(entries); i++ {
			if exclude.Match(paths[i]) {
				i = pruneEntry(i)
			}
		}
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

	result := make([]entryMeadata, 0, len(entries))
	for i, e := range entries {
		result = append(result, entryMeadata{
			name:           e.Name(),
			isDir:          e.IsDir(),
			path:           paths[i],
			level:          level,
			isClosingEntry: i == len(entries)-1,
		})

		if e.IsDir() {
			if pruneEmptyDirectories && level+1 >= recursionLevel && dirContains(paths[i], nil, nil) {
				continue
			}
			content := walkDir(paths[i], level+1)
			if pruneEmptyDirectories && len(content) == 0 {
				result = result[:len(result)-1]
				continue
			}
			if directoriesOnly {
				closingEntryIdx := -1
				for i := range content {
					if !content[i].isDir {
						continue
					}
					if content[i].level == level+1 {
						closingEntryIdx = len(result)
					}
					result = append(result, content[i])
				}
				if closingEntryIdx != -1 {
					result[closingEntryIdx].isClosingEntry = true
				}
				continue
			}
			result = append(result, content...)
		}
	}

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

	entries := walkDir(root, 0)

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
