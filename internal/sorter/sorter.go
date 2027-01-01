package sorter

import (
	"cmp"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/tokyohardrock/treel/internal/config"
	"github.com/tokyohardrock/treel/internal/shared"
)

type entryWithSortContext struct {
	entry          os.DirEntry
	normalizedName string
	modTime        time.Time
	err            error
}

func Sort(entries []os.DirEntry) {
	reverse := 1
	if config.ReverseSort {
		reverse = -1
	}

	switch config.SortType {
	case shared.Alphabetically:
		wrapped := make([]entryWithSortContext, len(entries))
		for i, e := range entries {
			wrapped[i] = entryWithSortContext{entry: e, normalizedName: strings.ToLower(e.Name())}
		}

		slices.SortStableFunc(wrapped, func(a, b entryWithSortContext) int {
			if c := cmp.Compare(a.normalizedName, b.normalizedName); c != 0 {
				return c * reverse
			}
			return 0
		})

		for i, w := range wrapped {
			entries[i] = w.entry
		}
	case shared.ModTime:
		wrapped := make([]entryWithSortContext, len(entries))
		for i, e := range entries {
			info, err := e.Info()
			var mt time.Time
			if err == nil {
				mt = info.ModTime()
			}
			wrapped[i] = entryWithSortContext{entry: e, modTime: mt, err: err}
		}

		slices.SortStableFunc(wrapped, func(a, b entryWithSortContext) int {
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
