// Package report holds the records that Run writes for the lexlegis command.
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// The states of a record.
const (
	Started   = "started"
	Filtered  = "filtered" // --law did not select the law
	Passed    = "passed"
	Failed    = "failed"
	DidNotRun = "did not run"
)

// Record is what one Run call writes.
//
//nolint:govet // fieldalignment: the field order is the order of the keys in the record.
type Record struct {
	Law     string `json:"law"`
	Seed    *int64 `json:"seed,omitempty"` // nil if no seed was chosen
	State   string `json:"state"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
	Runs    int    `json:"runs"`
	Steps   []Step `json:"steps,omitzero"`  // empty, not nil, for a failure with no step
	Cause   string `json:"cause,omitempty"` // why the law did not run
}

// Step is one action call.
type Step struct {
	Action   string  `json:"action"`
	Inputs   []Input `json:"inputs,omitempty"` // in declared order
	Rejected bool    `json:"rejected"`
}

// Input is one input of a step, encoded before the call.
type Input struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// Pattern is the name pattern of a record file.
const Pattern = "law-*.json"

// IsRecordName reports whether name is the name of a record file.
func IsRecordName(name string) bool {
	// A malformed pattern is the only error, and Pattern is a constant.
	ok, err := filepath.Match(Pattern, name)
	return err == nil && ok
}

// Create makes a new, empty record file in dir and returns its path.
func Create(dir string) (string, error) {
	f, err := os.CreateTemp(dir, Pattern)
	if err != nil {
		return "", fmt.Errorf("create the record file: %w", err)
	}
	return f.Name(), f.Close()
}

// Name is the name of a record file without its directory.
func Name(path string) string { return filepath.Base(path) }

// Write replaces the record file with a rename, so no partial record remains.
func Write(path string, r Record) error {
	data, err := Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "tmp-*")
	if err != nil {
		return fmt.Errorf("create the temporary file: %w", err)
	}
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		err = errors.Join(fmt.Errorf("write the record: %w", err), os.Remove(f.Name()))
	}
	return err
}

// Read returns the record of a file.
func Read(path string) (Record, error) {
	var r Record
	//nolint:gosec // G304: the command reads only files that it listed in its own report directory.
	data, err := os.ReadFile(path)
	if err != nil {
		return r, fmt.Errorf("read the record: %w", err)
	}
	if err = json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("decode the record: %w", err)
	}
	return r, nil
}
