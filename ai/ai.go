package ai

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

func init() { log.SetFlags(0) }

// split "--" into [compileArgs], [runArgs]
func splitCompileRunArgs(args []string) (compileArgs, runArgs []string) {
	for i, a := range args {
		if a == "--" {
			return args[:i], args[i+1:]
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
	for _, a := range args {
		if strings.HasSuffix(strings.ToLower(a), ".go") {
			return "go", args
		}
	}
	return "c", args
}

// findOutput parses -o out and -oout. Returns (name, found).
func findOutput(args []string) (string, bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-o" {
			if i+1 < len(args) {
				return args[i+1], true
			}
			// "-o" at end => let compiler error out, we won't guess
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
	return filepath.Join(wd, p), nil
}

// runCmd wires stdio and returns the exact exit code from the child.
func runCmd(cmd *exec.Cmd) int {
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			// return child's exit status
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok {
				return ws.ExitStatus()
			}
			return 1
		}
		// couldn't start the process (ENOENT, permission, etc.)
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage:\n  ccwrap [ -c | -go ] <compiler-args> [ -- <program-args> ]")
		os.Exit(2)
	}

	// 1) decide language
	lang, rest := detectLang(os.Args[1:])
	if len(rest) == 0 {
		log.Fatal("<main.c/go> no files selected")
	}

	// 2) split compile vs run args with `--`
	compileArgs, runArgs := splitCompileRunArgs(rest)

	switch lang {
	case "c":
		// 3) ensure we have an output (unless user chose compile-only)
		outName, hasOut := findOutput(compileArgs)
		justCompile := compileOnly(compileArgs)

		argsForGCC := append([]string{}, compileArgs...) // copy

		if !hasOut && !justCompile {
			// add our default -o <name>
			outName = defaultOut()
			argsForGCC = append(argsForGCC, "-o", outName)
		}

		// 4) compile
		compile := exec.Command("gcc", argsForGCC...)
		exit := runCmd(compile)
		if exit != 0 {
			os.Exit(exit)
		}

		// 5) if not producing an exe (e.g. -c), don't run
		if justCompile {
			return
		}

		// If user gave no -o and also passed something like -Wl,-o, that's exotic.
		// We rely on our -o default above; otherwise we require -o to be parsable.
		if outName == "" {
			// Try GCC default names as a last resort
			outName = defaultOut()
		}

		exePath, err := ensureAbsolute(outName)
		if err != nil {
			log.Fatal(err)
		}

		// 6) run the compiled program with any runArgs after `--`
		run := exec.Command(exePath, runArgs...)
		os.Exit(runCmd(run))

	case "go":
		// Minimal Go support: build then run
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

	default:
		log.Fatalf("unsupported language: %s", lang)
	}
}
