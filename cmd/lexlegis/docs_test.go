package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// blocks returns the fenced code blocks of a language in a document.
func blocks(t *testing.T, file, language string) (found []string) {
	t.Helper()
	parts := strings.Split(readRoot(t, file), "\n```"+language+"\n")
	for _, p := range parts[1:] {
		block, _, ok := strings.Cut(p, "\n```\n")
		if !ok {
			t.Fatalf("%s: a block without an end", file)
		}
		found = append(found, block+"\n")
	}
	return found
}

func states(t *testing.T, file string, parts ...string) {
	t.Helper()
	holds(t, file, strings.Join(strings.Fields(readRoot(t, file)), " "), parts...)
}

// RP-12. The steps of the install guide, in an empty module with a local
// replace in place of the release.
func TestInstallGuide(t *testing.T) {
	const guide = "doc/guide/install.md"
	commands := []string{
		"go mod init example.com/wallet\n",
		"go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis\n",
		"go tool lexlegis\n",
		"go tool lexlegis\n",
	}
	// Only the commands that the test knows run, never other text of the guide.
	if got := blocks(t, guide, "sh"); !slices.Equal(got, commands) {
		t.Fatalf("commands of the guide: %q", got)
	}
	code := blocks(t, guide, "go")
	if len(code) != 3 {
		t.Fatalf("%d Go blocks", len(code))
	}
	law, faulty, fixed := code[0], strings.TrimSpace(code[1]), strings.TrimSpace(code[2])
	if strings.Count(law, faulty) != 1 {
		t.Fatalf("the law does not hold %q once", faulty)
	}

	library, err := filepath.Abs(moduleRoot)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	// extra holds arguments that can contain spaces.
	run := func(want int, command string, extra ...string) string {
		t.Helper()
		args := append(strings.Fields(command), extra...)
		cmd := exec.CommandContext(t.Context(), args[0], args[1:]...) //nolint:gosec // G204: the commands are the ones that the guide shows, and the test checks them first.
		cmd.Dir = dir
		cmd.Env = append(slices.DeleteFunc(os.Environ(), func(e string) bool {
			return strings.HasPrefix(e, "LEXLEGIS_") || strings.HasPrefix(e, "GOFLAGS=")
		}), "GOPROXY=off", "GOWORK=off")
		out, err := cmd.CombinedOutput()
		if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
			t.Fatal(err)
		}
		if got := cmd.ProcessState.ExitCode(); got != want {
			t.Fatalf("%s: exit %d, want %d\n%s", command, got, want, out)
		}
		return string(out)
	}
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "laws", "wallet_test.go"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	run(0, commands[0])
	run(0, "go mod edit", "-replace=github.com/quodlex/lexlegis-go="+library)
	run(0, commands[1])
	if err := os.Mkdir(filepath.Join(dir, "laws"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(law)
	holds(t, "output", run(1, commands[2]), "FAILED balance_never_negative (check)", "balance is -1")
	write(strings.Replace(law, faulty, fixed, 1))
	holds(t, "output", run(0, commands[3]), "PASSED balance_never_negative")
}

// RP-12. The examples of the report guide are what the command gives for the
// wallet fixture.
func TestReportGuideExamples(t *testing.T) {
	const guide = "doc/guide/report.md"
	path := jsonFile(t)
	r := lexlegis(t, "wallet", []string{"LEXLEGIS_SEED=48213"}, "--json="+path)
	r.exit(t, 1)
	data := readFile(t, path)
	if got := blocks(t, guide, "text"); !slices.Equal(got, []string{r.stdout}) {
		t.Errorf("the text example differs from:\n%s", r.stdout)
	}
	if got := blocks(t, guide, "json"); !slices.Equal(got, []string{string(data)}) {
		t.Errorf("the JSON example differs from:\n%s", data)
	}
}

// RP-12 and RP-6.
func TestDocuments(t *testing.T) {
	states(t, "README.md",
		"searches for a sequence of calls that breaks a rule",
		"A pass is not proof.",
		"go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis",
		"go tool lexlegis",
		"CI (continuous integration) must use this command",
		"A report can hold secrets or personal data.",
		"(doc/guide/install.md)", "(doc/guide/report.md)",
	)
	if got, want := blocks(t, "README.md", "go"), blocks(t, "doc/guide/install.md", "go"); len(got) != 1 || len(want) == 0 || got[0] != want[0] {
		t.Error("the wallet example of README.md differs from the install guide")
	}

	states(t, "doc/guide/report.md",
		"A report can hold secrets or personal data.",
		"--json=<file>", "--law=<name>", "--timeout=<duration>",
		"| 0 |", "| 1 |", "| 2 |",
		"## The text report", "## The JSON file",
		"larger than 2^53. A JSON reader must keep it as an integer",
		"`MarshalJSON` and `MarshalText`", "shows as `{}`", "stay raw",
		"does not detect two laws with one name",
		// Language limits and the documented limits, with their exit codes.
		"The test process ends before the library can report",
		"Laws run without the command",
		"skips a law with no signal",
		"never gives the law to the library",
		"The code is 1, not 2. No `FAILED` block appears",
		"on a test that was already failed",
		"Other laws are not stopped.",
		"imitates or changes the output or the filters of the test runner",
		"The code can be 1 and not 2",
		"fails outside any test after all its tests ended",
	)

	index := readRoot(t, "doc/documentation_index.md")
	guides, err := filepath.Glob(filepath.Join(moduleRoot, "doc", "guide", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"install", "report", "laws", "execution", "replay", "reset", "database", "law-protection"} {
		if !slices.ContainsFunc(guides, func(g string) bool { return filepath.Base(g) == name+".md" }) {
			t.Errorf("no guide %s.md", name)
		}
	}
	documents := append(slices.Clone(guides), filepath.Join(moduleRoot, "README.md"))
	for _, file := range documents {
		rel, err := filepath.Rel(moduleRoot, file)
		if err != nil {
			t.Fatal(err)
		}
		// go run turns exit code 2 into 1.
		lacks(t, rel, readRoot(t, rel), "go run")
		if name, ok := strings.CutPrefix(filepath.ToSlash(rel), "doc/"); ok {
			holds(t, "the index", index, "("+name+")")
		}
	}
}
