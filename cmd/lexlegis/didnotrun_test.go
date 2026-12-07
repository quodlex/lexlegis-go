package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// RP-3 and the behavior cases No laws and Partial run.
func TestDidNotRun(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, fixture string
		env, args     []string
		stderr        []string
	}{
		{"missing laws", "missing", nil, nil, []string{"no law found under laws/"}},
		{"no laws", "nolaws", nil, nil, []string{"no law found under laws/"}},
		{"unknown --law", "pass", nil, []string{"--law=nope"}, []string{"no law that ran has the name nope. Known names: a_passes"}},
		{"configuration error", "partial", nil, nil, []string{"law b_broken did not run: lexlegis: configuration error: "}},
		{"invalid seed", "pass", []string{"LEXLEGIS_SEED=x"}, nil, []string{"law a_passes did not run", "LEXLEGIS_SEED"}},
		{"hook failure", "hookfail", nil, nil, []string{"law hostile did not run", "hook failure"}},
		{"skip in a law", "skiplaw", nil, nil, []string{"law skip did not run", "skipped", "test TestSkipLaw in package "}},
		{"started", "crash", nil, []string{"--timeout=3s"}, []string{
			"law exit, seed 1: the test process ended", "law fatal, seed 1", "law goroutine, seed 1", "law timeout, seed 1",
		}},
		{"build failure", "buildfail", nil, nil, []string{"a build failed", "not a number"}},
		{"skipped test", "skipped", nil, nil, []string{"test TestPlain in package ", "was skipped"}},
		{"unexplained failure", "unexplained", nil, nil, []string{"test TestPlain in package ", "no failed law explains it", "plain failure output"}},
		{"later exit", "later", nil, nil, []string{"test TestLaterExit in package ", "test TestLaterPanic in package "}},
		{"no pass line", "testmain", nil, nil, []string{"laws/exit passed without a PASS line", "laws/returns passed without a PASS line"}},
		{"record error", "recorderror", nil, nil, []string{"test TestBrokenRecordLaw", "had a record error"}},
		{"record error in a second Run", "secondrun", nil, nil, []string{"test TestBoth", "had a record error"}},
		{"damaged record", "damaged", nil, nil, []string{"cannot read the record law-"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := lexlegis(t, c.fixture, c.env, c.args...)
			r.exit(t, 2)
			holds(t, "stderr", r.stderr, c.stderr...)
			holds(t, "stdout", r.stdout, "Incomplete: other laws can be missing. Exit 2.")
			lacks(t, "stdout", r.stdout, "No failure was found")
		})
	}
}

// A package with no test file gives no cause, and a subtest can explain its
// parent.
func TestExplained(t *testing.T) {
	lexlegis(t, "pass", nil).exit(t, 0)
	lexlegis(t, "subtest", nil).exit(t, 1)
}

func TestGoCannotStart(t *testing.T) {
	r := lexlegis(t, "pass", []string{"PATH="})
	// exec.LookPath reads the PATH of the command.
	r.exit(t, 2)
	holds(t, "stderr", r.stderr, "go test cannot start")
}

func TestPartialRunAndNoLaws(t *testing.T) {
	for fixture, parts := range map[string][]string{
		"partial": {"FAILED a_fails (check), seed 1", "DID NOT RUN b_broken", "2 laws: 0 passed, 1 failed, 1 did not run."},
		"nolaws":  {"0 laws: 0 passed, 0 failed, 0 did not run."},
	} {
		path := jsonFile(t)
		r := lexlegis(t, fixture, nil, "--json="+path)
		r.exit(t, 2)
		holds(t, "stdout", r.stdout, parts...)
		noFile(t, path)
	}
}

// The text keeps what the reset PRD requires after a hook failure: the hook
// failure first, then the reason, message, steps and seed.
func TestHookFailureContent(t *testing.T) {
	r := lexlegis(t, "hookfail", nil, "--law=hostile")
	r.exit(t, 2)
	rest := r.stdout
	for _, p := range []string{"DID NOT RUN hostile, seed 1", "hook failure: law hostile, AfterRun",
		"failure before the stop (check)", "bad", `1. act\x1b(`, "replay: LEXLEGIS_SEED=1"} {
		i := strings.Index(rest, p)
		if i < 0 {
			t.Fatalf("stdout does not hold %q in order", p)
		}
		rest = rest[i:]
	}
}

// SIGQUIT is Ctrl-\ on a terminal. It must also end the test binaries.
func TestInterrupt(t *testing.T) {
	for _, signal := range []os.Signal{os.Interrupt, syscall.SIGQUIT} {
		t.Run(signal.String(), func(t *testing.T) {
			tmp, goTmp := t.TempDir(), t.TempDir()
			cmd := newCommand("marker", []string{"TMPDIR=" + tmp, "GOTMPDIR=" + goTmp, "SLEEP=1m"})
			var stderr strings.Builder
			cmd.Stderr = &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			// Wait until a law runs: its record exists in the report directory.
			waitForRecord(t, tmp)
			start := time.Now()
			if err := cmd.Process.Signal(signal); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				if _, ok := errors.AsType[*exec.ExitError](err); !ok {
					t.Fatal(err)
				}
			}
			if code := cmd.ProcessState.ExitCode(); code != 2 || time.Since(start) > 30*time.Second {
				t.Errorf("exit %d after %v", code, time.Since(start))
			}
			holds(t, "stderr", stderr.String(), "interrupted")
			noProcess(t, goTmp)
		})
	}
}

// noProcess checks that no test binary under dir survives. It needs /proc, so it
// checks nothing on a system without it.
func noProcess(t *testing.T, dir string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		files, err := filepath.Glob("/proc/[0-9]*/cmdline")
		if err != nil {
			t.Fatal(err)
		}
		var alive []string
		for _, file := range files {
			// A process can end between the list and the read.
			if line, err := os.ReadFile(file); err == nil && strings.HasPrefix(string(line), dir) { //nolint:gosec // G304: the files come from a glob of /proc.
				alive = append(alive, string(line))
			}
		}
		if len(alive) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("still running: %q", alive)
		}
	}
}

func waitForRecord(t *testing.T, tmp string) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Minute); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		files, err := filepath.Glob(filepath.Join(tmp, "lexlegis-*", "law-*.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) > 0 {
			return
		}
	}
	t.Fatal("no law started")
}
