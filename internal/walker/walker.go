package walker

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/tokyohardrock/treel/internal/config"
	"github.com/tokyohardrock/treel/internal/shared"
	"github.com/tokyohardrock/treel/internal/sorter"
)

func containsAtLeastOneFile(root string) bool {
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}

	for _, e := range entries {
		if !config.AllFiles && e.Name()[0] == '.' {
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

type walkDirResult struct {
	Entries    []shared.EntryMeadata
	HasInclude bool
}

func Walk(root string, level int) walkDirResult {
	if level == config.RecursionLevel {
		return walkDirResult{}
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return walkDirResult{}
	}

	if !config.AllFiles {
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
			return e.Name()[0] == '.'
		})
	}

	if config.DirectoriesOnly && level == 0 {
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
			return !e.IsDir()
		})
	}

	if config.Exclude != nil {
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool {
			return config.Exclude.Match(filepath.Join(root, e.Name()))
		})
	}

	edge := 0
	if config.DirectoriesFirst || config.FilesFirst {
		for i, e := range entries {
			if !(config.DirectoriesFirst && entries[i].IsDir()) && !(config.FilesFirst && !entries[i].IsDir()) {
				continue
			}
			copy(entries[edge+1:i+1], entries[edge:i])
			entries[edge], edge = e, edge+1
		}
	}

	if config.SortType != shared.None {
		sorter.Sort(entries[:edge])
		sorter.Sort(entries[edge:])
	}

	result := walkDirResult{}

	resultEntries := make([]shared.EntryMeadata, 0, len(entries))
	for i, e := range entries {
		path := filepath.Join(root, e.Name())

		if !e.IsDir() {
			if config.Include != nil && !config.Include.Match(path) {
				continue
			}
			result.HasInclude = true
			resultEntries = append(resultEntries, shared.EntryMeadata{
				Name:           e.Name(),
				IsDir:          e.IsDir(),
				Path:           path,
				Level:          level,
				IsClosingEntry: i == len(entries)-1,
			})
			continue
		}

		resultEntries = append(resultEntries, shared.EntryMeadata{
			Name:           e.Name(),
			IsDir:          e.IsDir(),
			Path:           path,
			Level:          level,
			IsClosingEntry: i == len(entries)-1,
		})

		if config.PruneEmptyDirectories && level+1 >= config.RecursionLevel && containsAtLeastOneFile(path) {
			continue
		}

		content := Walk(path, level+1)

		if (config.PruneEmptyDirectories && len(content.Entries) == 0) ||
			(config.Include != nil && !content.HasInclude) {
			resultEntries = resultEntries[:len(resultEntries)-1]
			continue
		}

		result.HasInclude = config.Include != nil && true

		closingEntryIdx := -1
		for i := range content.Entries {
			if config.DirectoriesOnly && !content.Entries[i].IsDir {
				continue
			}
			if content.Entries[i].Level == level+1 {
				closingEntryIdx = len(resultEntries)
			}
			resultEntries = append(resultEntries, content.Entries[i])
		}
		if closingEntryIdx != -1 {
			resultEntries[closingEntryIdx].IsClosingEntry = true
		}
	}

	if level == 0 {
		closingEntryIdx := -1
		for i := range resultEntries {
			if resultEntries[i].Level == 0 {
				closingEntryIdx = i
			}
		}
		if closingEntryIdx != -1 {
			resultEntries[closingEntryIdx].IsClosingEntry = true
		}
	}

	result.Entries = resultEntries
	return result
}
