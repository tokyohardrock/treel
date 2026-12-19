# `treel`

A CLI utility that prints a directory tree with numbered entries, so you can grab the full or relative path to any file in seconds - without selecting and copying long paths with a mouse.

## Why?

Finding a file visually in standard `tree` is easy; extracting its path isn't. `treel` numbers every entry in the tree so you can simply rerun your last command with `-f` or `-r` and the target number:

```bash
treel -l 3
# ... spot the file you need at #17 ...
!! -f 17
# /abs/path/to/project/main.go
```

You can also plug it straight into other commands:

```bash
vim $(!! -r 17)
cat $(!! -f 17)
```

## Features
- Numbered entries — quick access to any file or directory by index.
- Full and relative paths — -f (full) and -r (relative) flags.
- Depth control — -l <depth>.
- True prune at any depth — unlike vanilla tree, which treats a directory as "empty" and hides it if matching files live deeper than the selected -L level, treel checks the entire subtree. If a directory contains a file at any depth, it stays visible even with -l 1.
