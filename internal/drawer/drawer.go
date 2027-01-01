package drawer

import (
	"fmt"

	"github.com/tokyohardrock/treel/internal/renderer"
	"github.com/tokyohardrock/treel/internal/shared"
)

const (
	pipe          = "│"
	indent        = "  "
	branch        = "├──"
	closingBranch = "╰──"
)

func Draw(entries []shared.EntryMeadata) {
	for _, line := range renderer.Render(entries) {
		fmt.Println(line)
	}
}
