package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/stated-lang/stated/language"
)

var decimal = regexp.MustCompile(`^-?[0-9]+$`)

func argument(text string) (language.Value, error) {
	kind, payload, ok := strings.Cut(text, ":")
	if ok && kind == "integer" && decimal.MatchString(payload) {
		if n, err := strconv.ParseInt(payload, 10, 64); err == nil {
			return language.Int(n), nil
		}
	}
	if ok && kind == "boolean" {
		if payload == "true" {
			return language.Bool(true), nil
		}
		if payload == "false" {
			return language.Bool(false), nil
		}
	}
	return language.Value{}, &language.Diagnostic{Category: "argument", Message: fmt.Sprintf("invalid typed argument %q; expected integer:DECIMAL or boolean:true|false", text), Location: language.Location{Line: 1, Column: 1}}
}

// run keeps CLI behavior testable without spawning a subprocess.
func run(args []string, stdout, stderr io.Writer) int {
	fail := func(err error) int { _ = json.NewEncoder(stderr).Encode(err); return 1 }
	if len(args) < 2 {
		return fail(&language.Diagnostic{Category: "usage", Message: "usage: stated-expr SOURCE ENTRY [integer:DECIMAL|boolean:true|boolean:false ...]", Location: language.Location{Line: 1, Column: 1}})
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		return fail(&language.Diagnostic{Category: "io", Message: err.Error(), Location: language.Location{Line: 1, Column: 1}})
	}
	program, err := language.Compile(string(source))
	if err != nil {
		return fail(err)
	}
	values := make([]language.Value, 0, len(args)-2)
	for _, text := range args[2:] {
		value, err := argument(text)
		if err != nil {
			return fail(err)
		}
		values = append(values, value)
	}
	result, err := program.Run(args[1], values)
	if err != nil {
		return fail(err)
	}
	fmt.Fprintln(stdout, result.String())
	return 0
}
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
