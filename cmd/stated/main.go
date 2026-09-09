package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"

	"github.com/stated-lang/stated/engineering"
	installed "github.com/stated-lang/stated/release"
)

func run(args []string, stdout, stderr io.Writer) int {
	var diagnosticSourcePath string
	report := func(err error) int {
		var diagnostic *engineering.Diagnostic
		if !errors.As(err, &diagnostic) {
			diagnostic = &engineering.Diagnostic{Category: "build", Message: err.Error(), At: engineering.Origin{Kind: "command"}}
		}
		if diagnostic.At.Kind == "source" && diagnostic.At.Path == "" {
			diagnostic.At.Path = diagnosticSourcePath
		}
		_ = json.NewEncoder(stderr).Encode(diagnostic)
		return 1
	}
	flags := flag.NewFlagSet("stated", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	sourcePath := flags.String("source", "", "self-declaring controlled-English project document")
	emitGoPath := flags.String("emit-go", "", "write a callable generated Go package")
	if flags.Parse(args) != nil || flags.NArg() != 0 || *sourcePath == "" || *emitGoPath == "" {
		return report(&engineering.Diagnostic{Category: "usage", Message: "stated -source PROJECT.ce -emit-go GENERATED.go", At: engineering.Origin{Kind: "command"}})
	}
	diagnosticSourcePath = *sourcePath
	source, err := os.ReadFile(*sourcePath)
	if err != nil {
		return report(err)
	}
	vocabulary, profile, err := installed.LanguagePackage()
	if err != nil {
		return report(err)
	}
	project, err := engineering.ResolveProject(string(source), vocabulary, profile)
	if err != nil {
		return report(err)
	}
	generated, err := engineering.CompileGoProject(project)
	if err != nil {
		return report(err)
	}
	if err := os.WriteFile(*emitGoPath, generated, 0o600); err != nil {
		return report(err)
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
