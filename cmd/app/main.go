package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/tokyohardrock/treel/internal/config"
	"github.com/tokyohardrock/treel/internal/drawer"
	"github.com/tokyohardrock/treel/internal/errs"
	"github.com/tokyohardrock/treel/internal/flags"
	"github.com/tokyohardrock/treel/internal/tui"
	"github.com/tokyohardrock/treel/internal/walker"
)

func main() {
	root, full, relative := flags.Parse()

	entries := walker.Walk(root, 0).Entries

	line := int(max(full, relative))

	if line == -1 {
		if config.Interactive {
			tui.Interactive(entries)
			return
		}
		drawer.Draw(entries)
		return
	}

	if line >= len(entries) {
		print(errs.Format(errs.ErrGivenNumberIsOutOfBounds))
		os.Exit(1)
	}

	if full != -1 {
		entry := entries[full]
		fmt.Println(entry.Path)
	}
	if relative != -1 {
		entry := entries[relative]
		fmt.Println("." + strings.TrimPrefix(entry.Path, root))
	}
}
