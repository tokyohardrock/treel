package colors

import (
	"os"
	"path/filepath"
	"strings"
)

var Colors = parseLSColors(os.Getenv("LS_COLORS"))

type LsColorTable struct {
	No    string
	Type  map[string]string
	Exact map[string]string
}

var typeKeys = map[string]struct{}{
	"fi": {}, "di": {}, "ln": {}, "or": {}, "mi": {},
	"pi": {}, "so": {}, "bd": {}, "cd": {}, "su": {},
	"sg": {}, "tw": {}, "ow": {}, "st": {}, "ex": {},
}

func parseLSColors(s string) LsColorTable {
	t := LsColorTable{No: "0", Type: map[string]string{}, Exact: map[string]string{}}
	if s == "" {
		return t
	}

	colors := strings.Split(s, ":")
	for i := range colors {
		ftype, value, found := strings.Cut(colors[i], "=")
		if !found {
			continue
		}
		if ftype == "rs" || ftype == "no" {
			t.No = value
			continue
		}
		if _, ok := typeKeys[ftype]; ok {
			t.Type[ftype] = value
			continue
		}
		t.Exact[ftype] = value
	}

	return t
}

func Match(name, path string, table LsColorTable) string {
	t := lsType(path)

	if t == "fi" {
		for k, v := range table.Exact {
			matched, err := filepath.Match(k, name)
			if err == nil && matched {
				return v
			}
		}
	}

	if v, ok := table.Type[t]; ok {
		return v
	}

	return table.No
}

func lsType(path string) string {
	fi, err := os.Lstat(path)
	if err != nil {
		return "mi"
	}
	m := fi.Mode()

	if m&os.ModeSymlink != 0 {
		if _, err := os.Stat(path); err != nil {
			return "or"
		}
		return "ln"
	}

	if m&os.ModeDevice != 0 && m&os.ModeCharDevice == 0 {
		return "bd"
	}
	if m&os.ModeCharDevice != 0 {
		return "cd"
	}
	if m&os.ModeNamedPipe != 0 {
		return "pi"
	}
	if m&os.ModeSocket != 0 {
		return "so"
	}

	if m.IsDir() {
		if m&os.ModeSticky != 0 {
			if m.Perm()&0002 != 0 {
				return "tw"
			}
			return "st"
		}
		if m.Perm()&0002 != 0 {
			return "ow"
		}
		return "di"
	}

	if m&os.ModeSetuid != 0 {
		return "su"
	}
	if m&os.ModeSetgid != 0 {
		return "sg"
	}

	if m.Perm()&0111 != 0 {
		return "ex"
	}

	return "fi"
}
