package main

import (
	"fmt"
	"strings"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// textReport is the report of the selected laws. records is in name order, and
// each passed or failed record has a seed.
func textReport(records []report.Record, code int) string {
	var b strings.Builder
	passed, failed := 0, 0
	for _, r := range records {
		switch r.State {
		case report.Passed:
			passed++
			fmt.Fprintf(&b, "PASSED %s, seed %d, %d runs", report.EscapeName(r.Law), *r.Seed, r.Runs)
		case report.Failed:
			failed++
			b.WriteString(report.FailureBlock(r))
		default:
			if r.State == report.Started {
				r.Cause, r.Reason = "the test process ended before the law finished", ""
			}
			b.WriteString(report.DidNotRunBlock(r))
		}
		b.WriteString("\n\n")
	}
	noun := "laws"
	if len(records) == 1 {
		noun = "law"
	}
	fmt.Fprintf(&b, "%d %s: %d passed, %d failed", len(records), noun, passed, failed)
	switch code {
	case exitDidNotRun:
		fmt.Fprintf(&b, ", %d did not run. Incomplete: other laws can be missing.", len(records)-passed-failed)
	case 0:
		b.WriteString(". No failure was found.")
	default:
		b.WriteString(".")
	}
	fmt.Fprintf(&b, " Exit %d.\n", code)
	return b.String()
}
