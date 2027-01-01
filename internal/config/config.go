package config

import (
	"math"

	"github.com/gobwas/glob"
	"github.com/tokyohardrock/treel/internal/shared"
)

var (
	RecursionLevel        = math.MaxInt64
	AllFiles              = false
	DirectoriesOnly       = false
	PruneEmptyDirectories = false
	DirectoriesFirst      = false
	FilesFirst            = false
	SortType              = shared.None
	ReverseSort           = false
	Interactive           = false
)

var (
	Include *glob.Pattern
	Exclude *glob.Pattern
)
