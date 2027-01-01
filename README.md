# `treel`

A CLI utility that prints a directory tree with numbered entries, so you can grab the full or relative path to any file in seconds - without selecting and copying long paths with a mouse.

## Example:
```bash
> treel ~ -P "{*.md,*.txt}" -a
├──[0].cache
│  ├──[1]clipboard-indicator@tudmotu.com
│  │  ╰──[2]registry.txt
│  ├──[3]fastfetch
│  │  ╰──[4]packages
│  │     ╰──[5]dpkg.txt
│  ├──[6]go-build
│  │  ╰──[7]trim.txt
│  ╰──[8]tracker3
│     ╰──[9]files
│        ╰──[a]last-crawl.txt
├──[b].config
│  ├──[c]herdr-app
│  │  ├──[d]AGENTS.local.md
│  │  ├──[e]AGENTS.md
│  │  ├──[f]icons
│  │  │  ├──[g]LICENSE-LobeHub.txt
│  │  │  ├──[h]LICENSE-Lucide.txt
│  │  │  ├──[i]LICENSE-oh-my-pi.txt
│  │  │  ╰──[j]LICENSES.md
...
│           │     ╰──[w1]readme.md
│           ├──[w2]spf13
│           │  ╰──[w3]pflag@v1.1.0
│           │     ├──[w4]README.md
│           │     ╰──[w5]RELEASING.md
│           ╰──[w6]tokyohardrock
│              ├──[w7]treel@v0.0.0-20261225184649-d0d51a65ea72
│              │  ╰──[w8]README.md
│              ╰──[w9]treel@v0.0.0-20261226175745-ac1e5d6b4993
│                 ╰──[wa]README.md
├──[wb]hello.txt
╰──[wc]repos
   ├──[wd]dotfiles
   │  ├──[we]README.md
   │  ├──[wf]gnome-extensions
   │  │  ╰──[wg]gnome-extensions-list.txt
   │  ╰──[wh]herdr-app
   │     ╰──[wi]AGENTS.local.md
   ╰──[wj]treel
      ╰──[wk]README.md
> cat $(!! -f wb)
cat $(treel ~ -P "{*.md,*.txt}" -a -f wb)
hello! 
```

## Why?

Finding a file visually in standard `tree` is easy; extracting its path isn't. `treel` numbers every entry in the tree so you can simply rerun your last command with `-f` or `-r` and the target number:

```bash
treel -L 3
# ... spot the file you need at #17 ...
!! -f 17
# /abs/path/to/project/main.go
```

You can also plug it straight into other commands:

```bash
vim $(!! -r 17)
cat $(!! -f 17)
```

## Installation

### Prerequisites

- [Go](https://go.dev/dl/) 1.27 or newer

### Building from source

```bash
# Clone the repository
git clone https://github.com/tokyohardrock/treel.git
cd treel

# Build the binary
go build -o treel ./cmd/app/main.go

# (Optional) Move it somewhere on your PATH
sudo mv treel /usr/local/bin/
```

### Install directly with go install

```bash
go install github.com/tokyohardrock/treel/cmd/app@latest
mv "$(go env GOPATH)/bin/app" "$(go env GOPATH)/bin/treel"
```

## Features
- Numbered entries: quick access to any file or directory by index.
- Full and relative paths: -f (full) and -r (relative) flags.
- True prune at any depth: unlike vanilla tree, which treats a directory as "empty" and hides it if matching files live deeper than the selected -L level, treel checks the entire subtree. If a directory contains a file at any depth, it stays visible even with -L 1.
- Interactive viewer: Browse the tree with less-style scrolling and a highlighted cursor line.
- And more:
```bash
> treel -h
Usage of treel:
  -L, --level int                  Determines the recursion depth when traversing a directory tree. (default 9223372036854775807)
  -a, --all[=true|false]           All files are printed. By default tree does not print hidden files (those beginning with a dot '.').
  -d, --dirs-only[=true|false]     List directories only.
  -P, --include value              List only those files that match the wild-card pattern.
  -I, --exclude value              Do not list those files that match the wild-card pattern.
  -p, --prune[=true|false]         Makes tree prune empty directories from the output.
      --dirs-first[=true|false]    List directories before files.
      --files-first[=true|false]   List files before directories.
      --alpha                      Sort the output alphabetically.
      --mtime                      Sort the output by last modification time.
      --rev[=true|false]           Sort the output in reverse order.
  -i, --interactive[=true|false]   Shows tree in interactive mode.
  -f, --full string                Prints the file/directory full path. Takes a line number as input.
  -r, --relative string            Prints the file/directory relative path. Takes a line number as input.
```
