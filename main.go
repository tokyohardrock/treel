package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

var (
	recursionLevel = math.MaxInt64
	lineNumber     = 0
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
	lineNumMaxLen := len(strconv.Itoa(len(entries)))
	for _, e := range entries {
		for len(prefix) > e.Level {
			prefix = prefix[:len(prefix)-1]
		}

		b := branch
		if e.IsClosingEntry {
			b = closingBranch
		}
		lineNumStr := strconv.Itoa(lineNumber)
		fmt.Println(lineNumStr + strings.Repeat(" ", lineNumMaxLen-len(lineNumStr)) + strings.Join(prefix, "") + b + e.Name)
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

func main() {
	args := os.Args
	root := args[len(args)-1]

	for i := range args {
		switch {
		case args[i] == "-L":
			if i+1 >= len(args) {
				log.Fatal("Recursion level should be a number")
			}
			level, err := strconv.ParseInt(args[i+1], 10, 64)
			if err != nil {
				log.Fatalf("Invalid recursion level. Want a decimal positive integer number, got %s", args[i+1])
			}
			recursionLevel = int(level)
		}
	}

	entries := walkDir(root, 0)
	drawTree(entries)
}
