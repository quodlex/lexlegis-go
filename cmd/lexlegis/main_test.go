package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// command is the path of the built command. TestMain builds it once for all
// tests, which is why it is a variable.
var command string //nolint:gochecknoglobals // set once by TestMain before any test runs.

func TestMain(m *testing.M) {
	os.Exit(func() int {
		dir, err := os.MkdirTemp("", "lexlegis-test-*")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer func() {
			if err := os.RemoveAll(dir); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}()
		command = filepath.Join(dir, "lexlegis")
		build := []string{"build"}
		if os.Getenv("COVERAGE_DIR") != "" { // set by scripts/coverage.sh, which merges the counters of the command
			build = append(build, "-cover")
		}
		if out, err := exec.CommandContext(context.Background(), "go", append(build, "-o", command, ".")...).CombinedOutput(); err != nil { //nolint:gosec // G204: the arguments are constant.
			fmt.Fprintf(os.Stderr, "%v\n%s", err, out)
			return 1
		}
		return m.Run()
	}())
}

type result struct {
	code           int
	stdout, stderr string
}

// newCommand is the command in testdata/<name>, with seed 1 and no other
// lexlegis or fixture variable. env adds entries, the last one wins.
func newCommand(name string, env []string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(context.Background(), command, args...) //nolint:gosec // G204: command is the binary that TestMain built.
	cmd.Dir = filepath.Join("testdata", name)
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(e string) bool {
		return strings.HasPrefix(e, "LEXLEGIS_") || strings.HasPrefix(e, "GOFLAGS=")
	}), "LEXLEGIS_SEED=1")
	if dir := os.Getenv("COVERAGE_DIR"); dir != "" { // the command is built with -cover then
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+dir)
	}
	cmd.Env = append(cmd.Env, env...)
	return cmd
}

func lexlegis(t *testing.T, name string, env []string, args ...string) result {
	t.Helper()
	cmd := newCommand(name, env, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	r := result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("fixture %s %q, exit %d\nstdout:\n%s\nstderr:\n%s", name, args, r.code, r.stdout, r.stderr)
		}
	})
	return r
}

func (r result) exit(t *testing.T, want int) {
	t.Helper()
	if r.code != want {
		t.Errorf("exit code %d, want %d", r.code, want)
	}
}

func holds(t *testing.T, stream, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("%s does not hold %q", stream, p)
		}
	}
}

func lacks(t *testing.T, stream, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if strings.Contains(text, p) {
			t.Errorf("%s holds %q", stream, p)
		}
	}
}

// readFile reads a file that a test names.
func readFile(tb testing.TB, path string) []byte {
	tb.Helper()
	//nolint:gosec // G304: a test reads the files that it names.
	data, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

// jsonFile is a new path for --json.
func jsonFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "report.json")
}

func readJSON(t *testing.T, path string) jsonReport {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(readFile(t, path)))
	d.DisallowUnknownFields()
	var r jsonReport
	if err := d.Decode(&r); err != nil {
		t.Fatal(err)
	}
	return r
}

func noFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s exists: %v", path, err)
	}
}

func names(r jsonReport) string {
	names := make([]string, 0, len(r.Laws))
	for _, l := range r.Laws {
		names = append(names, l.Name+" "+l.Status)
	}
	return strings.Join(names, ", ")
}
