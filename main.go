// azure-whatif-filter removes known noise from Azure what-if output.
//
//	az deployment group what-if ... --no-pretty-print | azure-whatif-filter -summary summary.md > filtered.json
//
// Exit codes: 0 no real change remains, 2 real changes remain, 1 error.
package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/harshit3355/azure-whatif-filter/internal/rules"
	"github.com/harshit3355/azure-whatif-filter/internal/whatif"
)

//go:embed rules/rules.yaml
var defaultRules []byte

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("azure-whatif-filter", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesFile := fs.String("rules", "", "rules file (default: built-in rules)")
	summary := fs.String("summary", "", "write a Markdown summary to this file ('-' for stdout)")
	jsonOut := fs.String("json", "-", "write the filtered JSON to this file ('-' for stdout)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}
	if *summary == "-" && *jsonOut == "-" {
		return fail(stderr, errors.New("-summary and -json cannot both write to stdout"))
	}

	var set *rules.Set
	var err error
	if *rulesFile != "" {
		set, err = rules.Load(*rulesFile)
	} else {
		set, err = rules.Parse(defaultRules)
	}
	if err != nil {
		return fail(stderr, err)
	}
	var input []byte
	input, err = io.ReadAll(in)
	if err != nil {
		return fail(stderr, err)
	}
	var res *whatif.Result
	if whatif.LooksLikeText(input) {
		res = whatif.ParseText(input)
		if len(res.Changes) == 0 {
			return fail(stderr, errors.New("input is neither what-if JSON nor what-if text (no resource lines found)"))
		}
	} else if res, err = whatif.Parse(bytes.NewReader(input)); err != nil {
		return fail(stderr, err)
	}
	if res.HasError() {
		return fail(stderr, fmt.Errorf("what-if reported an error: %s", res.Error))
	}

	rep := rules.Filter(res, set)
	data, err := json.MarshalIndent(rep.Result, "", "  ")
	if err != nil {
		return fail(stderr, err)
	}
	if err := write(*jsonOut, append(data, '\n'), stdout); err != nil {
		return fail(stderr, err)
	}
	if *summary != "" {
		if err := write(*summary, []byte(rep.Markdown()), stdout); err != nil {
			return fail(stderr, err)
		}
	}
	if rep.Real {
		return 2
	}
	return 0
}

func write(dest string, data []byte, stdout io.Writer) error {
	if dest == "-" {
		_, err := stdout.Write(data)
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

func fail(w io.Writer, err error) int {
	fmt.Fprintln(w, "azure-whatif-filter:", err)
	return 1
}
