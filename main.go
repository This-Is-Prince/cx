package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"strings"
)

func init() {
	log.SetFlags(0)
}

func OutputOptionIndex(args []string) int {
	for i, arg := range args {
		if strings.ToLower(arg) == "-o" {
			return i
		}
	}

	return -1
}

func main() {
	args := os.Args

	if len(args) < 2 {
		return
	}

	lang := "c"

	switch strings.ToLower(args[1]) {
	case "-c":
		lang = "c"
		args = args[2:]
	case "-go", "-golang":
		lang = "go"
		args = args[2:]
	default:
		// log.Fatal("<-c, -go> no language selected")
		args = args[1:]
	}

	if len(args) == 0 {
		log.Fatal("<main.c/go> no files selected")
	}

	for _, arg := range args {
		if strings.ToLower(arg) != "-o" && !strings.HasSuffix(arg, fmt.Sprintf(".%s", lang)) {
			log.Fatalf("<%s> different type of files\n", arg)
		}
	}

	wd, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	if lang == "c" {
		out := "main"

		idx := OutputOptionIndex(args)
		if idx != -1 {
			if len(args) > idx+1 {
				out = args[idx+1]
			}
			args = args[:idx]
		}

		args = append(args, "-o", out)

		cmd := exec.Command("gcc", args...)

		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err := cmd.Run()
		if err != nil {
			log.Fatal(err)
		}

		cmd = exec.Command(path.Join(wd, out))

		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		err = cmd.Run()
		if err != nil {
			log.Fatal(err)
		}
	}
}
