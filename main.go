package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	pflag "github.com/spf13/pflag"
)

var (
	recursionLevel        = math.MaxInt64
	allFiles              = false
	directoriesOnly       = false
	pruneEmptyDirectories = false
)

var (
	directoryColor = 34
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

func findNearestFile(root string) bool {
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
		return findNearestFile(strings.Join([]string{root, "/", e.Name()}, ""))
	}

	return false
}

func walkDir(root string, level int) []entryMeadata {
	if level == recursionLevel {
		return nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	if directoriesOnly && level == 0 {
		tmp := make([]os.DirEntry, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() {
				tmp = append(tmp, e)
			}
		}
		entries = tmp
	}

	result := make([]entryMeadata, 0, len(entries))
	for i, e := range entries {
		if (!allFiles && e.Name()[0] == '.') ||
			(directoriesOnly && level == 0 && !e.IsDir()) {
			continue
		}

		path := root + "/" + e.Name()
		result = append(result, entryMeadata{
			name:           e.Name(),
			isDir:          e.IsDir(),
			path:           path,
			level:          level,
			isClosingEntry: i == len(entries)-1,
		})

		if e.IsDir() {
			if pruneEmptyDirectories && level+1 >= recursionLevel && findNearestFile(path) {
				continue
			}
			content := walkDir(path, level+1)
			if pruneEmptyDirectories && len(content) == 0 {
				result = result[:len(result)-1]
				continue
			}
			if directoriesOnly {
				closingEntryOnLevel := make(map[int]int)
				tmp := make([]entryMeadata, 0, len(content))
				for _, entry := range content {
					if entry.isDir {
						closingEntryOnLevel[entry.level] = len(tmp)
						tmp = append(tmp, entry)
					}
				}
				for _, i := range closingEntryOnLevel {
					tmp[i].isClosingEntry = true
				}
				content = tmp
			}
			result = append(result, content...)
		}
	}

	return result
}

func drawTree(entries []entryMeadata) {
	prefix := make([]string, 0, 16)
	lineNumber, lineNumMaxLen := 0, len(strconv.Itoa(len(entries)))
	for _, e := range entries {
		for len(prefix) > e.level {
			prefix = prefix[:len(prefix)-1]
		}

		b := branch
		if e.isClosingEntry {
			b = closingBranch
		}
		lineNumStr := strconv.Itoa(lineNumber)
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

	pflag.IntVarP(&recursionLevel, "level", "l", math.MaxInt64, "Determines the recursion depth when traversing a directory tree.")
	pflag.BoolVarP(&allFiles, "all", "a", false, "All files are printed. By default tree does not print hidden files (those beginning with a dot `.').")
	pflag.BoolVarP(&directoriesOnly, "dir-only", "d", false, "List directories only.")
	pflag.BoolVarP(&pruneEmptyDirectories, "prune", "p", false, "Makes tree prune empty directories from the output.")

	full := pflag.IntP("full", "f", -1, "Prints the file/directory full path. Takes a line number as input.")
	relative := pflag.IntP("relative", "r", -1, "Prints the file/directory relative path. Takes a line number as input.")

	pflag.Parse()

	args := pflag.Args()
	root, _ := os.Getwd()
	if len(args) > 0 && exists(args[0]) {
		root = args[0]
	} else if len(args) > 0 {
		fmt.Println("\033[31mERROR!\033[0m Invalid path.")
		os.Exit(1)
	}

	entries := walkDir(root, 0)

	line := max(*full, *relative)

	if line == -1 {
		drawTree(entries)
		return
	}

	if line >= len(entries) {
		fmt.Println("\033[31mERROR!\033[0m Given line number is bigger than total entries.")
		os.Exit(1)
	}

	if *full != -1 {
		entry := entries[*full]
		fmt.Println(entry.path)
	}
	if *relative != -1 {
		entry := entries[*relative]
		fmt.Println("." + strings.TrimPrefix(entry.path, root))
	}
}
