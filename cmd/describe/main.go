// describe compiles engineering prose to composition JSON; it never executes it.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"

	"defdesc2/engineering"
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
	usage := func() int {
		return report(&engineering.Diagnostic{Category: "usage", Message: "describe -source FILE -context FILE -vocabulary FILE -profile FILE", At: engineering.Origin{Kind: "command"}})
	}
	if flags.Parse(args) != nil || flags.NArg() != 0 || *source == "" || *context == "" || *vocab == "" || *profile == "" {
		return usage()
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
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if e = enc.Encode(d); e != nil {
		return report(e)
	}
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
