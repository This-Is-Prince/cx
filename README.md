# Tiny cross-language runner/build wrapper for C, Go, and more.
cx — tiny cross-language runner / build wrapper

`cx` is a small Go command-line helper that simplifies compiling and running small programs written in C or Go.
It provides a concise, gcc/go-friendly wrapper that detects language, invokes the appropriate toolchain, and forwards runtime arguments.
This README documents how `cx` behaves (see `main.go`) and how to build/use the tool.

## Features
- Auto-detects language: `.go` files trigger Go build, otherwise defaults to C.
- Accepts explicit language flags `-c` (C) and `-go`/`-golang` (Go).
- Supports separating compiler/build args from program args using `--`.
- For C: uses `gcc` to compile and optionally runs the produced executable.
- For Go: runs `go build` then executes the produced binary.

## Quick usage

General invocation pattern:

	cx [ -c | -go ] <compiler-args> [ -- <program-args> ]

Examples:

- Compile and run a C file `main.c`:

	cx main.c

	This runs: `gcc main.c -o a.out` (or the platform default) then `./a.out`.

- Compile only (C):

	cx -c -O2 -c main.c

	Note: flags like `-c`, `-S`, `-E`, or `-shared` are treated as compile-only and `cx` will not attempt to run the output.

- Provide an output name (C):

	cx main.c -o myprog -- arg1 arg2

	This compiles to `myprog` and runs it with `arg1 arg2` as program args.

- Build and run a Go program:

	cx -go main.go -- argA argB

	This runs: `go build -o app main.go` (defaults to `app` or `app.exe` on Windows), then executes it with the provided args.

## Parsing rules (behaviour from `main.go`)

- Language detection:
	- If the first argument is `-c` => force C.
	- If the first argument is `-go` or `-golang` => force Go.
	- If any argument ends with `.go` => treat as Go.
	- Otherwise default to C.

- Argument splitting:
	- `cx` splits arguments at `--`. Arguments before `--` are passed to the compiler/build tool. Arguments after `--` are used as runtime args for the produced executable.

- Output filename handling:
	- `-o NAME` or `-oNAME` is parsed and used as the output name. If not provided, defaults are `a.out` for C or `app` for Go (with `.exe` on Windows).

## Build the `cx` tool

To build the `cx` binary for local use:

```bash
go build -v -o cx .
```

Or run it directly during development:

```bash
go run . -- <args>
```

## Requirements

- Go toolchain (Go 1.20+ recommended) to build `cx`.
- `gcc` (or equivalent) available in PATH for compiling C files.

## Contributing

Small improvements and fixes are welcome. Suggested first steps:

1. Fork the repo and create a short descriptive branch.
2. Add tests or example commands that demonstrate behavior.
3. Open a pull request with a clear description and motivation.

## License

No license file is included. Add a `LICENSE` file to declare terms you want to use.

## Notes

- The source of truth for behavior is `main.go` — check it to understand edge cases and exact semantics.
- If you want this project renamed (module path change in `go.mod`) or restructured (move `main.go` to `cmd/cx/`), tell me and I can make the changes.
