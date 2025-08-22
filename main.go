package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func init() {
	log.SetFlags(0)
}

// split "--" into [compileArgs], [runArgs]
func splitCompileRunArgs(args []string) (compileArgs, runArgs []string) {
	for i, a := range args {
		if a == "--" {
			if i+1 < len(args) {
				return args[:i], args[i+1:]
			}
			return args[:i], nil
		}
	}

	return args, nil
}

// detect language: if first arg is "-c" or "-go"/"-golang" (wrapper flags), consume it.
// otherwise auto-detect by file extension (any .go means go, else c).
func detectLang(args []string) (lang string, rest []string) {
	if len(args) == 0 {
		return "c", args
	}

	switch strings.ToLower(args[0]) {
	case "-c":
		return "c", args[1:]
	case "-go", "-golang":
		return "go", args[1:]
	}

	for _, arg := range args {
		if strings.HasSuffix(strings.ToLower(arg), ".go") {
			return "go", args
		}
	}

	return "c", args
}

// findOutput parses -o out and -oout. Returns (name, found).
func findOutput(args []string) (string, bool) {
	for i, a := range args {
		if a == "-o" {
			if i+1 < len(args) {
				return args[i+1], true
			}

			return "", false
		}
		if strings.HasPrefix(a, "-o") && a != "-o" {
			return a[2:], true
		}
	}

	return "", false
}

// compileOnly tells us if gcc shouldn't produce a runnable exe.
func compileOnly(args []string) bool {
	for _, a := range args {
		switch a {
		case "-c", "-S", "-E", "-shared":
			return true
		}
	}

	return false
}

// default output name (when -o not provided)
func defaultOut() string {
	if runtime.GOOS == "windows" {
		return "a.exe"
	}

	return "a.out"
}

// ensureAbsolute ensures we have an absolute path for exec.
func ensureAbsolute(p string) (string, error) {
	if p == "" {
		return "", errors.New("empty executable path")
	}

	if filepath.IsAbs(p) {
		return p, nil
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	return filepath.Join(wd, p), err
}

// runCmd wires stdio and returns the exact exit code from the child.
func runCmd(cmd *exec.Cmd) int {
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		// couldn't start the process (ENOENT, permission, etc.)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}

// main execution
func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "usage:\n cx [ -c | -go ] <compiler-args> [ -- <program-args> ]")
		os.Exit(2)
	}

	lang, rest := detectLang(args[1:])
	if len(rest) == 0 {
		log.Fatal("<main.c/go> no files selected")
	}

	compileArgs, runArgs := splitCompileRunArgs(rest)

	switch lang {
	case "c":
		{
			outName, hasOut := findOutput(compileArgs)
			justCompile := compileOnly(compileArgs)

			argsForGCC := append([]string{}, compileArgs...)

			if !hasOut && !justCompile {
				outName = defaultOut()
				argsForGCC = append(argsForGCC, "-o", outName)
			}

			compile := exec.Command("gcc", argsForGCC...)
			exit := runCmd(compile)
			if exit != 0 {
				os.Exit(exit)
			}

			if justCompile {
				return
			}

			if outName == "" {
				outName = defaultOut()
			}

			exePath, err := ensureAbsolute(outName)
			if err != nil {
				log.Fatal(err)
			}

			run := exec.Command(exePath, runArgs...)
			os.Exit(runCmd(run))
		}
	case "go":
		{
			outName, hasOut := findOutput(compileArgs)
			if !hasOut {
				if runtime.GOOS == "windows" {
					outName = "app.exe"
				} else {
					outName = "app"
				}
				compileArgs = append(compileArgs, "-o", outName)
			}

			argsForGo := append([]string{"build"}, compileArgs...)
			build := exec.Command("go", argsForGo...)
			exit := runCmd(build)
			if exit != 0 {
				os.Exit(exit)
			}

			exePath, err := ensureAbsolute(outName)
			if err != nil {
				log.Fatal(err)
			}
			run := exec.Command(exePath, runArgs...)
			os.Exit(runCmd(run))
		}

	default:
		log.Fatalf("unsupported language: %s", lang)
	}
}
