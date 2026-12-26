# `treel`

A CLI utility that prints a directory tree with numbered entries, so you can grab the full or relative path to any file in seconds - without selecting and copying long paths with a mouse.

## Example:
```bash
> treel ~ -P "{*.md,*.txt}" -a
0   ├──.cache
1   │  ├──clipboard-indicator@tudmotu.com
2   │  │  └──registry.txt
3   │  ├──fastfetch
4   │  │  └──packages
5   │  │     └──dpkg.txt
6   │  ├──go-build
7   │  │  └──trim.txt
8   │  └──tracker3
9   │     └──files
a   │        └──last-crawl.txt
b   ├──.config
c   │  ├──Postman
d   │  │  └──Partitions
e   │  │     └──5593f382-2971-4dfd-be80-ea1a52db4222
f   │  │        └──Service Worker
g   │  │           └──CacheStorage
h   │  │              └──53b563de69a8e9800e38f66c9c19e1e0dbd5106a
i   │  │                 └──index.txt
j   │  ├──herdr-app
...
3qm │              ├──.github
3qn │              │  └──ISSUE_TEMPLATE
3qo │              │     └──new-release.md
3qp │              ├──CONTRIBUTING.md
3qq │              ├──README.md
3qr │              ├──RELEASE.md
3qs │              ├──SECURITY.md
3qt │              ├──SPEC.md
3qu │              ├──TUTORIAL.md
3qv │              └──code-of-conduct.md
3qw ├──hello.txt
3qx └──repos
3qy    ├──dotfiles
3qz    │  ├──README.md
3r0    │  ├──gnome-extensions
3r1    │  │  └──gnome-extensions-list.txt
3r2    │  └──herdr-app
3r3    │     └──AGENTS.local.md
3r4    └──treel
3r5       └──README.md
> cat $(!! -f 3qw)
cat $(treel ~ -P "{*.md,*.txt}" -a -f 3qw)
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
go build -o treel .

# (Optional) Move it somewhere on your PATH
sudo mv treel /usr/local/bin/
```

### Install directly with go install

```bash
go install github.com/tokyohardrock/treel@latest
```

## Features
- Numbered entries — quick access to any file or directory by index.
- Full and relative paths — -f (full) and -r (relative) flags.
- True prune at any depth — unlike vanilla tree, which treats a directory as "empty" and hides it if matching files live deeper than the selected -L level, treel checks the entire subtree. If a directory contains a file at any depth, it stays visible even with -L 1.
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
  -f, --full string                Prints the file/directory full path. Takes a line number as input.
  -r, --relative string            Prints the file/directory relative path. Takes a line number as input.
```
