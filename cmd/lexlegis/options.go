package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

const usage = "usage: go tool lexlegis [--json=<file>] [--law=<name>] [--timeout=<duration>]\n"

var (
	errRepeated    = errors.New("the option is repeated")
	errEmpty       = errors.New("the value is empty")
	errMissing     = errors.New("the value is missing")
	errOnlyOptions = errors.New("the command takes only options")
)

type options struct{ json, law, timeout string }

// once is a flag value that accepts one value that is not empty.
type once struct{ value *string }

func (o once) String() string { return "" }

func (o once) Set(s string) error {
	switch {
	case *o.value != "":
		return errRepeated
	case s == "":
		return errEmpty
	case strings.HasPrefix(s, "-"):
		// "--json --law=x" lacks a value. A file "-x" is "./-x".
		return errMissing
	}
	*o.value = s
	return nil
}

func parseOptions(args []string) (options, error) {
	var o options
	flags := flag.NewFlagSet("lexlegis", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Var(once{&o.json}, "json", "")
	flags.Var(once{&o.law}, "law", "")
	flags.Var(once{&o.timeout}, "timeout", "")
	if err := flags.Parse(args); err != nil {
		return o, fmt.Errorf("parse: %w", err)
	}
	if flags.NArg() > 0 || slices.Contains(args, "--") {
		return o, errOnlyOptions
	}
	if o.timeout != "" {
		if _, err := time.ParseDuration(o.timeout); err != nil {
			return o, fmt.Errorf("--timeout: %w", err)
		}
	}
	return o, nil
}
