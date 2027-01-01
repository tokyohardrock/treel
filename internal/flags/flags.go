package flags

import (
	"math"
	"os"
	"strconv"

	"github.com/gobwas/glob"
	"github.com/spf13/pflag"
	"github.com/tokyohardrock/treel/internal/config"
	"github.com/tokyohardrock/treel/internal/errs"
	"github.com/tokyohardrock/treel/internal/shared"
)

func parseLineNumber(numberBase36 *string) int64 {
	var (
		number int64 = -1
		err    error
	)

	if *numberBase36 != "" {
		number, err = strconv.ParseInt(*numberBase36, 36, 64)
		if err != nil {
			print(errs.Format(errs.ErrInvalidLineNumber))
			os.Exit(1)
		}
	}

	return number
}

var (
	fullBase36     *string
	relativeBase36 *string
)

func init() {
	pflag.CommandLine.SortFlags = false

	pflag.IntVarP(&config.RecursionLevel, "level", "L", math.MaxInt64, "Determines the recursion depth when traversing a directory tree.")
	pflag.BoolVarP(&config.AllFiles, "all", "a", false, "All files are printed. By default tree does not print hidden files (those beginning with a dot `.').")
	pflag.BoolVarP(&config.DirectoriesOnly, "dirs-only", "d", false, "List directories only.")
	pflag.FuncP("include", "P", "List only those files that match the wild-card pattern.", func(s string) error {
		config.Include = glob.MustCompile(s)
		return nil
	})
	pflag.FuncP("exclude", "I", "Do not list those files that match the wild-card pattern.", func(s string) error {
		config.Exclude = glob.MustCompile(s)
		return nil
	})
	pflag.BoolVarP(&config.PruneEmptyDirectories, "prune", "p", false, "Makes tree prune empty directories from the output.")
	pflag.BoolVar(&config.DirectoriesFirst, "dirs-first", false, "List directories before files.")
	pflag.BoolVar(&config.FilesFirst, "files-first", false, "List files before directories.")
	pflag.BoolFunc("alpha", "Sort the output alphabetically.", func(s string) error {
		enabled, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		if enabled {
			config.SortType = shared.Alphabetically
		}
		return nil
	})
	pflag.BoolFunc("mtime", "Sort the output by last modification time.", func(s string) error {
		enabled, err := strconv.ParseBool(s)
		if err != nil {
			return err
		}
		if enabled {
			config.SortType = shared.ModTime
		}
		return nil
	})
	pflag.BoolVar(&config.ReverseSort, "rev", false, "Sort the output in reverse order.")
	pflag.BoolVarP(&config.Interactive, "interactive", "i", false, "Shows tree in interactive mode.")

	fullBase36 = pflag.StringP("full", "f", "", "Prints the file/directory full path. Takes a line number as input.")
	relativeBase36 = pflag.StringP("relative", "r", "", "Prints the file/directory relative path. Takes a line number as input.")
}

func Parse() (string, int64, int64) {
	pflag.Parse()

	args := pflag.Args()
	root, _ := os.Getwd()
	if len(args) > 0 && exists(args[0]) {
		root = args[0]
	} else if len(args) > 0 {
		print(errs.Format(errs.ErrInvalidPath))
		os.Exit(1)
	}

	return root, parseLineNumber(fullBase36), parseLineNumber(relativeBase36)
}

func exists(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}
