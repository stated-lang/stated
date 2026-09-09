// describe inspects compositions and optionally executes supported resolved bodies.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"

	"github.com/stated-lang/stated/engineering"
)

func run(args []string, out, errout io.Writer) int {
	report := func(e error) int {
		var d *engineering.Diagnostic
		if !errors.As(e, &d) {
			d = &engineering.Diagnostic{Category: "io", Message: e.Error(), At: engineering.Origin{Kind: "command"}}
		}
		_ = json.NewEncoder(errout).Encode(d)
		return 1
	}
	flags := flag.NewFlagSet("describe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	source := flags.String("source", "", "description source")
	context := flags.String("context", "", "typed input context JSON")
	vocab := flags.String("vocabulary", "", "sealed vocabulary JSON")
	profile := flags.String("profile", "", "selected profile JSON")
	execute := flags.Bool("execute", false, "execute the resolved body")
	emitGo := flags.String("emit-go", "", "write a standalone Go program")
	inputs := flags.String("inputs", "", "runtime input JSON file")
	trace := flags.Bool("trace", false, "include runtime trace")
	steps := flags.Uint64("steps", engineering.DefaultStepBudget, "execution step budget")
	usage := func() int {
		return report(&engineering.Diagnostic{Category: "usage", Message: "describe -source FILE -context FILE -vocabulary FILE -profile FILE [-execute -inputs FILE [-trace] [-steps N] | -emit-go FILE]", At: engineering.Origin{Kind: "command"}})
	}
	if flags.Parse(args) != nil || flags.NArg() != 0 || *source == "" || *context == "" || *vocab == "" || *profile == "" {
		return usage()
	}
	if *execute && *emitGo != "" {
		return usage()
	}
	if *execute {
		if *inputs == "" || *steps == 0 {
			return usage()
		}
	} else {
		executionFlags := false
		flags.Visit(func(f *flag.Flag) {
			if f.Name == "inputs" || f.Name == "trace" || f.Name == "steps" {
				executionFlags = true
			}
		})
		if executionFlags {
			return usage()
		}
	}
	var c engineering.Context
	var v engineering.Vocabulary
	var p engineering.Profile
	for _, input := range []struct {
		path string
		dst  any
	}{{*context, &c}, {*vocab, &v}, {*profile, &p}} {
		b, e := os.ReadFile(input.path)
		if e != nil {
			return report(e)
		}
		if e = engineering.Decode(b, input.dst); e != nil {
			return report(&engineering.Diagnostic{Category: "metadata", Message: e.Error(), At: engineering.Origin{Kind: "metadata", Path: input.path}})
		}
	}
	if e := engineering.LoadDefinitionSources(&v, filepath.Dir(*vocab)); e != nil {
		return report(e)
	}
	b, e := os.ReadFile(*source)
	if e != nil {
		return report(e)
	}
	d, e := engineering.Compile(string(b), c, v, p)
	if e != nil {
		return report(e)
	}
	if *emitGo != "" {
		generated, err := engineering.CompileGo(d)
		if err != nil {
			return report(err)
		}
		if err := os.WriteFile(*emitGo, generated, 0o644); err != nil {
			return report(err)
		}
		return 0
	}
	var result any = d
	if *execute {
		data, err := os.ReadFile(*inputs)
		if err != nil {
			return report(err)
		}
		actuals, err := engineering.DecodeRuntimeInputs(data, d.Inputs)
		if err != nil {
			return report(err)
		}
		execution, err := engineering.Execute(d, actuals, engineering.ExecutionOptions{StepBudget: *steps, Trace: *trace})
		if err != nil {
			return report(err)
		}
		result = execution
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if e = enc.Encode(result); e != nil {
		return report(e)
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
