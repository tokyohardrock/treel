package drawer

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

func Draw(entries []shared.EntryMeadata) {
	prefix := make([]string, 0, 16)
	lineNumber := int64(0)
	for _, e := range entries {
		for len(prefix) > e.Level {
			prefix = prefix[:len(prefix)-1]
		}

		b := branch
		if e.IsClosingEntry {
			b = closingBranch
		}
		lineNumStr := strconv.FormatInt(lineNumber, 36)
		fmt.Println(
			strings.Join(
				[]string{
					strings.Join(prefix, ""),
					b,
					"\033[30m[",
					lineNumStr,
					"]\033[0m",
					strings.Join([]string{fmt.Sprintf("\033[%sm", colors.Match(e.Name, e.Path, colors.Colors)), e.Name, "\033[0m"}, ""),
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
