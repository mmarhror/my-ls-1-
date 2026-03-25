# My-LS-1

A **custom implementation of the `ls` command** in Go, supporting various flags and directory listing.

---

## Features

* Lists files and directories with optional flags.
* Supports multiple source directories.
* Custom flag parsing and routing for different listing modes.
* Error handling for invalid flags or paths.

---

## Usage

```bash
go run . [flags] [directories]
```

Example:

```bash
go run . -l .
```

---

## Project Structure

```
my-ls-1/
├─ go.mod
├─ main.go
├─ options/            # Flag options
├─ repo/
│  ├─ parse.go         # Argument and flag parsing
│  └─ router.go        # Listing logic
├─ utils/              # Utility functions
```

---