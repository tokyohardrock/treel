package renderer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/tokyohardrock/treel/internal/colors"
	"github.com/tokyohardrock/treel/internal/shared"
)

const (
	pipe          = "│"
	indent        = "  "
	branch        = "├──"
	closingBranch = "╰──"
)

func Render(entries []shared.EntryMeadata) []string {
	out := make([]string, 0, len(entries))
	prefix := make([]string, 0, 16)

	for n, e := range entries {
		for len(prefix) > e.Level {
			prefix = prefix[:len(prefix)-1]
		}

		b := branch
		if e.IsClosingEntry {
			b = closingBranch
		}

		out = append(out, strings.Join([]string{
			strings.Join(prefix, ""),
			b,
			"\033[30m[",
			strconv.FormatInt(int64(n), 36),
			"]\033[0m",
			fmt.Sprintf("\033[%sm", colors.Match(e.Name, e.Path, colors.Colors)),
			e.Name,
			"\033[0m",
		}, ""))

		if e.IsDir {
			continuation := pipe + indent
			if e.IsClosingEntry {
				continuation = "   "
			}
			prefix = append(prefix, continuation)
		}
	}

	return out
}
