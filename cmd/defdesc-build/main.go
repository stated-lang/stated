package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"defdesc2/engineering"
	installed "defdesc2/release"
)

func run(args []string, stdout, stderr io.Writer) int {
	report := func(err error) int {
		var diagnostic *engineering.Diagnostic
		if !errors.As(err, &diagnostic) {
			diagnostic = &engineering.Diagnostic{Category: "build", Message: err.Error(), At: engineering.Origin{Kind: "command"}}
		}
		_ = json.NewEncoder(stderr).Encode(diagnostic)
		return 1
	}
	flags := flag.NewFlagSet("defdesc-build", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	sourcePath := flags.String("source", "", "self-declaring controlled-English project document")
	outputPath := flags.String("output", "", "standalone executable")
	if flags.Parse(args) != nil || flags.NArg() != 0 || *sourcePath == "" || *outputPath == "" {
		return report(&engineering.Diagnostic{Category: "usage", Message: "defdesc-build -source PROJECT.ce -output EXECUTABLE", At: engineering.Origin{Kind: "command"}})
	}
	source, err := os.ReadFile(*sourcePath)
	if err != nil {
		return report(err)
	}
	vocabulary, profile, err := installed.LanguagePackage()
	if err != nil {
		return report(err)
	}
	composition, err := engineering.CompileProject(string(source), vocabulary, profile)
	if err != nil {
		return report(err)
	}
	generated, err := engineering.CompileGo(composition)
	if err != nil {
		return report(err)
	}
	directory, err := os.MkdirTemp("", "defdesc-build-")
	if err != nil {
		return report(err)
	}
	defer os.RemoveAll(directory)
	mainPath := filepath.Join(directory, "main.go")
	if err := os.WriteFile(mainPath, generated, 0o600); err != nil {
		return report(err)
	}
	absoluteOutput, err := filepath.Abs(*outputPath)
	if err != nil {
		return report(err)
	}
	command := exec.Command("go", "build", "-o", absoluteOutput, mainPath)
	command.Stdout = stdout
	var buildError bytes.Buffer
	command.Stderr = &buildError
	if err := command.Run(); err != nil {
		return report(fmt.Errorf("Go toolchain: %w: %s", err, buildError.String()))
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
