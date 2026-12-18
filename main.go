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
	recursionLevel = math.MaxInt64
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

type EntryMetadata struct {
	Name           string
	IsDir          bool
	Path           string
	Level          int
	IsClosingEntry bool
}

func walkDir(root string, level int) []EntryMetadata {
	if level == recursionLevel {
		return nil
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}

	result := make([]EntryMetadata, 0, len(entries))
	for i, e := range entries {
		path := root + "/" + e.Name()
		result = append(result, EntryMetadata{
			Name:           e.Name(),
			IsDir:          e.IsDir(),
			Path:           path,
			Level:          level,
			IsClosingEntry: i == len(entries)-1,
		})
		if e.IsDir() {
			result = append(result, walkDir(path, level+1)...)
		}
	}

	return result
}

func drawTree(entries []EntryMetadata) {
	prefix := make([]string, 0, 16)
	lineNumber, lineNumMaxLen := 0, len(strconv.Itoa(len(entries)))
	for _, e := range entries {
		for len(prefix) > e.Level {
			prefix = prefix[:len(prefix)-1]
		}

		b := branch
		if e.IsClosingEntry {
			b = closingBranch
		}
		lineNumStr := strconv.Itoa(lineNumber)
		name := e.Name
		if e.IsDir {
			name = strings.Join([]string{fmt.Sprintf("\033[1;%dm", directoryColor), e.Name, "\033[0m"}, "")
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

		if e.IsDir {
			continuation := pipe + indent
			if e.IsClosingEntry {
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
	pflag.IntVar(&recursionLevel, "L", math.MaxInt64, "Determines the recursion depth when traversing a directory tree.")
	full := pflag.Int("lf", -1, "Prints the file/directory full path.")
	relative := pflag.Int("lr", -1, "Prints the file/directory relative path.")

	pflag.Parse()

	args := pflag.Args()
	root, _ := os.Getwd()
	if len(args) > 0 && exists(args[0]) {
		root = args[0]
	} else if len(args) > 0 {
		fmt.Println("\033[33mWARN!\033[0m Invalid path. Using current directory")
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

	entry := entries[line]
	if *full != -1 {
		fmt.Println(entry.Path)
	}
	if *relative != -1 {
		fmt.Println("." + strings.TrimPrefix(entry.Path, root))
	}
}
