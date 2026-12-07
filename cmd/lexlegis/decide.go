package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// The actions of go test events that end a package or a test.
const (
	actionPass = "pass"
	actionFail = "fail"
	actionSkip = "skip"
)

// event is the part of a go test -json event that the command reads.
type event struct {
	Action      string `json:"Action"`
	Package     string `json:"Package"`
	Test        string `json:"Test"`
	Output      string `json:"Output"`
	Key         string `json:"Key"`
	Value       string `json:"Value"`
	ImportPath  string `json:"ImportPath"`
	FailedBuild string `json:"FailedBuild"`
}

// parseEvents returns the events and the lines that are not an event.
func parseEvents(output []byte) (events []event, bad []string) {
	for line := range bytes.Lines(output) {
		var e event
		if err := json.Unmarshal(line, &e); err != nil {
			bad = append(bad, strings.TrimSpace(string(line)))
			continue
		}
		events = append(events, e)
	}
	return events, bad
}

// verdict is what the events and records of one execution say.
type verdict struct {
	causes []string        // each is a reason for exit code 2
	relay  []string        // packages whose output explains a cause
	listed []report.Record // the selected records, in name order
}

func (v verdict) failed() bool {
	return slices.ContainsFunc(v.listed, func(r report.Record) bool { return r.State == report.Failed })
}

func (v verdict) code() int {
	switch {
	case len(v.causes) > 0:
		return exitDidNotRun
	case v.failed():
		return exitFailed
	}
	return 0
}

// testName names a test of a package.
type testName struct{ pkg, test string }

func (n testName) String() string {
	return "test " + report.EscapeName(n.test) + " in package " + report.EscapeName(n.pkg)
}

// packageState is what the events say about one package.
type packageState struct {
	terminal          string // pass, fail or skip
	endLine, passLine bool
}

// scan is what the events of go test say.
type scan struct {
	packages    map[string]*packageState
	ended       map[testName]bool
	linked      map[testName]bool // the test, or a subtest, links a failed record
	ran, failed []testName
	buildFailed bool
}

// addCausef adds a reason for exit code 2.
func addCausef(v *verdict, format string, args ...any) {
	v.causes = append(v.causes, fmt.Sprintf(format, args...))
}

// addRelay asks for the output of pkg, which explains a cause.
func addRelay(v *verdict, pkg string) {
	if !slices.Contains(v.relay, pkg) {
		v.relay = append(v.relay, pkg)
	}
}

// decide applies the rules of ADR 0005. records holds the records by file name.
// law is the --law value or "".
func decide(events []event, records map[string]report.Record, law string) verdict {
	var v verdict
	s := scanEvents(&v, events, records)
	checkTests(&v, s)
	checkPackages(&v, s)
	listRecords(&v, records, law)
	return v
}

// scanEvents reads the events in order. It adds the causes that one event gives.
func scanEvents(v *verdict, events []event, records map[string]report.Record) *scan {
	s := &scan{
		packages: map[string]*packageState{},
		ended:    map[testName]bool{},
		linked:   map[testName]bool{},
	}
	for _, e := range events {
		s.read(v, e, records)
	}
	if s.buildFailed {
		addCausef(v, "a build failed under ./laws/...")
	}
	return s
}

// read handles one event.
func (s *scan) read(v *verdict, e event, records map[string]report.Record) {
	if e.Action == "build-fail" || e.FailedBuild != "" {
		s.buildFailed = true
	}
	if e.Package == "" {
		return
	}
	p := s.packages[e.Package]
	if p == nil {
		p = &packageState{}
		s.packages[e.Package] = p
	}
	name := testName{e.Package, e.Test}
	switch e.Action {
	case "run":
		s.ran = append(s.ran, name)
	case "output":
		if e.Test == "" {
			p.endLine = p.endLine || e.Output == "FAIL\n"
			p.passLine = p.passLine || e.Output == "PASS\n"
		}
	case actionPass, actionFail, actionSkip:
		s.finish(v, p, e, name)
	case "attr":
		s.attribute(v, e, name, records)
	}
}

// finish handles the end of a package or of a test.
func (s *scan) finish(v *verdict, p *packageState, e event, name testName) {
	if e.Test == "" {
		p.terminal = e.Action
		return
	}
	s.ended[name] = true
	switch e.Action {
	case actionFail:
		s.failed = append(s.failed, name)
	case actionSkip:
		addCausef(v, "%s was skipped", name)
	}
}

// attribute handles an attribute of a test: a record error or a link to a record.
func (s *scan) attribute(v *verdict, e event, name testName, records map[string]report.Record) {
	switch e.Key {
	case "lexlegis-error":
		addCausef(v, "%s had a record error", name)
		addRelay(v, e.Package)
	case "lexlegis":
		r, ok := records[e.Value]
		if !ok {
			addCausef(v, "%s names a record that cannot be read: %s", name, report.EscapeName(e.Value))
			return
		}
		if r.State != report.Failed {
			return
		}
		for test := e.Test; test != ""; {
			s.linked[testName{e.Package, test}] = true
			test = test[:max(strings.LastIndexByte(test, '/'), 0)]
		}
	}
}

// checkTests finds the tests that failed or did not end without a reason.
func checkTests(v *verdict, s *scan) {
	for _, n := range s.failed {
		if !s.linked[n] {
			addCausef(v, "%s failed and no failed law explains it", n)
			addRelay(v, n.pkg)
		}
	}
	for _, n := range s.ran {
		if !s.ended[n] {
			addCausef(v, "%s did not end", n)
			addRelay(v, n.pkg)
		}
	}
}

// packageFault says what is wrong with a package, or "" if nothing is.
func packageFault(p *packageState, failedTests int) string {
	switch {
	case p.terminal == actionSkip:
		return "" // no test files
	case p.terminal == actionPass && !p.passLine:
		return "passed without a PASS line, so its tests did not run"
	case p.terminal == actionPass:
		return ""
	case p.terminal == "":
		return "did not end"
	case !p.endLine:
		return "failed without a FAIL end line, so its tests can be cut off"
	case failedTests == 0:
		return "failed and no failed law explains it"
	}
	return ""
}

// checkPackages finds the packages that ended in a way that the tests do not explain.
func checkPackages(v *verdict, s *scan) {
	failedIn := map[string]int{}
	for _, n := range s.failed {
		failedIn[n.pkg]++
	}
	for _, pkg := range slices.Sorted(maps.Keys(s.packages)) {
		if text := packageFault(s.packages[pkg], failedIn[pkg]); text != "" {
			addCausef(v, "package %s %s", report.EscapeName(pkg), text)
			addRelay(v, pkg)
		}
	}
}

// addRecordCause adds the cause that the state of a record gives, if any.
func addRecordCause(v *verdict, r report.Record) {
	switch r.State {
	case report.Passed, report.Failed:
	case report.Started:
		seed := ""
		if r.Seed != nil {
			seed = fmt.Sprintf(", seed %d", *r.Seed)
		}
		addCausef(v, "law %s%s: the test process ended before the law finished", report.EscapeName(r.Law), seed)
	default:
		addCausef(v, "law %s did not run: %s", report.EscapeName(r.Law), r.Cause)
	}
}

// addDuplicateCauses adds a cause for each name that two or more laws use.
func addDuplicateCauses(v *verdict, known []string, names map[string]int) {
	for _, name := range known {
		if names[name] > 1 {
			addCausef(v, "two or more laws or Run calls have the name %s", report.EscapeName(name))
		}
	}
}

// listRecords selects the records of the laws and checks their states and names.
func listRecords(v *verdict, records map[string]report.Record, law string) {
	selected, found := 0, false
	names := map[string]int{}
	for _, file := range slices.Sorted(maps.Keys(records)) {
		r := records[file]
		names[r.Law]++
		if r.State == report.Filtered {
			continue
		}
		selected++
		found = found || r.Law == law
		v.listed = append(v.listed, r)
		addRecordCause(v, r)
	}
	slices.SortStableFunc(v.listed, func(a, b report.Record) int { return cmp.Compare(a.Law, b.Law) })
	known := slices.Sorted(maps.Keys(names))
	addDuplicateCauses(v, known, names)
	switch {
	case law != "" && !found:
		for i := range known {
			known[i] = report.EscapeName(known[i])
		}
		addCausef(v, "no law that ran has the name %s. Known names: %s", report.EscapeName(law), cmp.Or(strings.Join(known, ", "), "none"))
	case selected == 0:
		addCausef(v, "no law found under laws/")
	}
}
