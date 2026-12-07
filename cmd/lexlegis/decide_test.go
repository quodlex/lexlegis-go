package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

func TestDecide(t *testing.T) {
	seed := int64(1)
	records := map[string]report.Record{
		"law-pass.json": {Law: "a", Seed: &seed, State: report.Passed},
		"law-fail.json": {Law: "b", Seed: &seed, State: report.Failed},
	}
	ev := func(action, test, text string) event {
		e := event{Action: action, Package: "p", Test: test, Output: text}
		if action == "attr" {
			e.Output, e.Key, e.Value = "", "lexlegis", text
		}
		return e
	}
	failedLaw := []event{ev("run", "T", ""), ev("attr", "T", "law-pass.json"), ev("pass", "T", ""),
		ev("run", "U/s", ""), ev("attr", "U/s", "law-fail.json"), ev("fail", "U/s", ""), ev("fail", "U", "")}
	end := func(events []event, line, action string) []event {
		events = slices.Clone(events)
		if line != "" {
			events = append(events, ev("output", "", line))
		}
		return append(events, ev(action, "", ""))
	}
	for _, c := range []struct {
		name   string
		events []event
		code   int
		cause  string
	}{
		{"explained", end(failedLaw, "FAIL\n", "fail"), 1, ""},
		{"no end line", end(failedLaw, "FAIL p 0.1s\n", "fail"), 2, "without a FAIL end line"},
		{"no pass line", end(failedLaw, "", "pass"), 2, "without a PASS line"},
		{"no terminal package event", failedLaw, 2, "did not end"},
		{"failed outside a test", end(failedLaw[:3], "FAIL\n", "fail"), 2, "no failed law explains it"},
		{"name outside the directory", end([]event{ev("attr", "T", "../law-pass.json")}, "PASS\n", "pass"), 2, "cannot be read"},
		{"absolute name", end([]event{ev("attr", "T", "/etc/passwd")}, "PASS\n", "pass"), 2, "cannot be read"},
		{"record error", end([]event{{Action: "attr", Package: "p", Test: "T", Key: "lexlegis-error"}}, "PASS\n", "pass"), 2, "record error"},
		{"build", []event{{Action: "build-fail", ImportPath: "p"}}, 2, "build failed"},
	} {
		v := decide(c.events, records, "")
		if v.code() != c.code || !strings.Contains(strings.Join(v.causes, "\n"), c.cause) {
			t.Errorf("%s: code %d, causes %q", c.name, v.code(), v.causes)
		}
	}
	if v := decide(nil, nil, ""); v.code() != 2 {
		t.Error("no record gives", v.code())
	}
	if v := decide(nil, map[string]report.Record{"f": {Law: "a", State: report.Filtered}}, "a"); v.code() != 2 {
		t.Error("only a filtered record gives", v.code())
	}
}

// A temporary directory can hold characters of a file pattern.
func TestReadRecords(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a[1")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file, err := report.Create(dir)
	if err == nil {
		err = report.Write(file, report.Record{Law: "a", State: report.Filtered})
	}
	if err != nil {
		t.Fatal(err)
	}
	records, unreadable := readRecords(dir)
	if records[report.Name(file)].Law != "a" || len(unreadable) != 0 {
		t.Error(records, unreadable)
	}
}

func TestTestArgs(t *testing.T) {
	if slices.ContainsFunc(testArgs(""), func(a string) bool { return strings.HasPrefix(a, "-timeout") }) {
		t.Error("a timeout without --timeout")
	}
	if !slices.Contains(testArgs("30m"), "-timeout=30m") {
		t.Error(testArgs("30m"))
	}
}

func TestParseEvents(t *testing.T) {
	events, bad := parseEvents([]byte("{\"Action\":\"run\"}\nnot an event\n"))
	if len(events) != 1 || len(bad) != 1 {
		t.Error(events, bad)
	}
}
