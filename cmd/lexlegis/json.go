package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// specVersion is the version of the specification that the report follows.
const specVersion = "0.1"

type jsonReport struct {
	Spec string    `json:"spec"`
	Laws []jsonLaw `json:"laws"`
}

//nolint:govet // fieldalignment: the field order is the order of the keys in the report.
type jsonLaw struct {
	Name    string     `json:"name"`
	Status  string     `json:"status"`
	Reason  string     `json:"reason,omitempty"`
	Message *string    `json:"message,omitempty"` // each failed law has one
	Seed    int64      `json:"seed"`
	Runs    int        `json:"runs"`
	Steps   []jsonStep `json:"steps,omitzero"`
}

//nolint:govet // fieldalignment: the field order is the order of the keys in the report.
type jsonStep struct {
	Action   string                     `json:"action"`
	Input    map[string]json.RawMessage `json:"input"`
	Rejected bool                       `json:"rejected"`
}

// encodeReport is the report of records that are all passed or failed. Input
// values keep the bytes of the record.
func encodeReport(records []report.Record) ([]byte, error) {
	out := jsonReport{Spec: specVersion, Laws: []jsonLaw{}}
	for _, r := range records {
		law := jsonLaw{Name: r.Law, Status: r.State, Seed: *r.Seed, Runs: r.Runs}
		if r.State == report.Failed {
			law.Reason, law.Message, law.Steps = r.Reason, &r.Message, []jsonStep{}
			for _, s := range r.Steps {
				input := map[string]json.RawMessage{}
				for _, in := range s.Inputs {
					input[in.Name] = in.Value
				}
				law.Steps = append(law.Steps, jsonStep{Action: s.Action, Input: input, Rejected: s.Rejected})
			}
		}
		out.Laws = append(out.Laws, law)
	}
	data, err := report.Marshal(out)
	if err != nil {
		return nil, fmt.Errorf("encode the report: %w", err)
	}
	return append(data, '\n'), nil
}

var (
	errNotRegularStays = errors.New("is not a regular file, so it stays")
	errNotReportStays  = errors.New("is not a lexlegis report, so it stays")
)

// removable returns nil if path is free or holds a lexlegis report, and says if
// it holds one.
func removable(path string) (exists bool, err error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("stat the report: %w", err)
	case !info.Mode().IsRegular():
		return true, fmt.Errorf("%s %w", path, errNotRegularStays)
	}
	//nolint:gosec // G304: the path is the --json value, which the user chose to write.
	data, err := os.ReadFile(path)
	if err != nil {
		return true, fmt.Errorf("read the report: %w", err)
	}
	var keys map[string]json.RawMessage
	if json.Unmarshal(data, &keys) != nil || len(keys) != 2 || keys["spec"] == nil || keys["laws"] == nil {
		return true, fmt.Errorf("%s %w", path, errNotReportStays)
	}
	return true, nil
}

// prepareJSON removes an old report and checks that a file can be created.
func prepareJSON(path string) error {
	exists, err := removable(path)
	if err != nil {
		return err
	}
	if exists {
		if err = os.Remove(path); err != nil {
			return fmt.Errorf("remove the old report: %w", err)
		}
	}
	probe, err := os.CreateTemp(filepath.Dir(path), ".lexlegis-*")
	if err != nil {
		return fmt.Errorf("create a probe file: %w", err)
	}
	if err = errors.Join(probe.Close(), os.Remove(probe.Name())); err != nil {
		return fmt.Errorf("remove the probe file: %w", err)
	}
	return nil
}

// writeJSON writes the report with a rename, so that no partial file remains.
// The file is readable by its owner only, because a report can hold secrets.
func writeJSON(path string, records []report.Record) error {
	data, err := encodeReport(records)
	if err != nil {
		return err
	}
	// A law can have put a file of the developer at the path.
	if _, err = removable(path); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".lexlegis-*")
	if err != nil {
		return fmt.Errorf("create the temporary file: %w", err)
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		err = errors.Join(fmt.Errorf("write the report: %w", err), os.Remove(f.Name()))
	}
	return err
}
