package lexlegis_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	protectionGuide = "doc/guide/law-protection.md"
	exampleOwners   = "doc/guide/protection/CODEOWNERS"
	exampleWorkflow = "doc/guide/protection/laws.yml"
	approvers       = "@your-org/law-approvers"
)

func readFile(tb testing.TB, file string) string {
	tb.Helper()
	//nolint:gosec // G304: a test reads the files that it names.
	data, err := os.ReadFile(file)
	if err != nil {
		tb.Fatal(err)
	}
	return string(data)
}

func writeFile(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

const (
	greenLaw = `package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type APassesLaw struct{}

func (*APassesLaw) Given() error { return nil }
func (*APassesLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (*APassesLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestAPassesLaw(t *testing.T) {
	lexlegis.Run(t, func() *APassesLaw { return &APassesLaw{} })
}
`
	// failingLaw fails while fake.Broken of the module is true.
	failingLaw = `package laws_test

import (
	"testing"

	"example.com/project/fake"
	"github.com/quodlex/lexlegis-go"
)

type BFailsLaw struct{}

func (*BFailsLaw) Given() error { return nil }
func (*BFailsLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (*BFailsLaw) Check(c *lexlegis.C) { c.Verify(!fake.Broken, "broken") }

func TestBFailsLaw(t *testing.T) {
	lexlegis.Run(t, func() *BFailsLaw { return &BFailsLaw{} })
}
`
)

// project makes a temporary module that uses this module and its command.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/project\n\ngo 1.26\n\n"+
		"require github.com/quodlex/lexlegis-go v0.0.0\n\n"+
		"tool github.com/quodlex/lexlegis-go/cmd/lexlegis\n\n"+
		"replace github.com/quodlex/lexlegis-go => "+root+"\n")
	for name, text := range files {
		writeFile(t, filepath.Join(dir, name), text)
	}
	return dir
}

// lawJob runs the command line of the example workflow in dir. It runs only the
// line that the test knows, never other text of the file.
func lawJob(t *testing.T, dir string) (code int, stdout string) {
	t.Helper()
	var lines []string
	for line := range strings.Lines(readFile(t, exampleWorkflow)) {
		if _, command, ok := strings.Cut(line, "run:"); ok {
			lines = append(lines, strings.TrimSpace(command))
		}
	}
	if !slices.Equal(lines, []string{"go tool lexlegis"}) {
		t.Fatalf("command lines of the workflow: %q", lines)
	}
	cmd := testCommand(t, "go", "tool", "lexlegis")
	cmd.Dir = dir
	cmd.Env = cleanEnv("LEXLEGIS_SEED=1")
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	t.Logf("exit %d\n%s%s", cmd.ProcessState.ExitCode(), out.String(), errOut.String())
	return cmd.ProcessState.ExitCode(), out.String()
}

// LP-3.
func TestLawJob(t *testing.T) {
	if code, _ := lawJob(t, project(t, map[string]string{"laws/a_test.go": greenLaw})); code != 0 {
		t.Error("passing law: exit", code)
	}
	wallet := readFile(t, "cmd/lexlegis/testdata/wallet/laws/wallet_test.go")
	code, out := lawJob(t, project(t, map[string]string{"laws/wallet_test.go": wallet}))
	if code != 1 || !strings.Contains(out, "FAILED balance_never_negative (check)") {
		t.Error("faulty wallet: exit", code, out)
	}
	if code, _ := lawJob(t, project(t, map[string]string{"laws/doc.go": "package laws\n"})); code != 2 {
		t.Error("no law: exit", code)
	}

	workflow := readFile(t, exampleWorkflow)
	for _, p := range []string{
		"on:\n  pull_request:\n    branches: [main]\n",
		"permissions:\n  contents: read\n\n",
		"jobs:\n  laws:\n    runs-on: ",
		"uses: actions/checkout@v7\n        with:\n          persist-credentials: false\n",
		"uses: actions/setup-go@v7\n        with:\n          go-version-file: go.mod\n",
		"- run: go tool lexlegis\n",
	} {
		if !strings.Contains(workflow, p) {
			t.Errorf("the workflow does not hold %q", p)
		}
	}
	// One job, and no way to skip it or to narrow the search.
	if _, jobs, _ := strings.Cut(workflow, "jobs:\n"); strings.Count("\n"+jobs, "\n  ")-strings.Count("\n"+jobs, "\n   ") != 1 {
		t.Error("the workflow has more than one job")
	}
	for _, p := range []string{"matrix", "paths", "if:", "continue-on-error", "|| true", "--law", "GOFLAGS", "LEXLEGIS_SEED", "secrets", "write"} {
		if strings.Contains(workflow, p) {
			t.Errorf("the workflow holds %q", p)
		}
	}
	guideStates(t, protectionGuide,
		"The required check is `laws`.",
		"go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis",
		"Keep the command in the workflow file",
		"Add the services that the laws need, such as a disposable database.",
		"CI uses the command `go tool lexlegis`, not plain `go test`.",
		"Plain `go test` does not detect duplicate law names and gives other exit codes.",
		"Exit code 1 can also mean that `go tool` could not build the command. The job still blocks the merge",
		"A project with a merge queue must also run the job for the queue (not verified).",
		"Use test data only.",
		"[`report.md`](report.md)",
	)
}

// owners applies the matching rules of LP-1. They are not verified against a
// host. An unknown pattern form fails the test.
func owners(t *testing.T, file, path string) (got []string) {
	t.Helper()
	for line := range strings.Lines(file) {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		pattern := fields[0]
		anchored, ok := strings.CutPrefix(pattern, "/")
		if pattern != "*" && (!ok || anchored == "" || strings.ContainsAny(anchored, `*?[]!\`)) {
			t.Fatalf("unknown pattern form %q", pattern)
		}
		if pattern == "*" || anchored == path || strings.HasSuffix(anchored, "/") && strings.HasPrefix(path, anchored) {
			got = fields[1:]
		}
	}
	return got
}

// protectionFixture is the project of LP-1 and LP-2.
func protectionFixture(t *testing.T) (dir string, present, absent []string) {
	t.Helper()
	files := map[string]string{
		"go.sum":                     "",
		"laws/a_test.go":             greenLaw,
		"laws/support/support.go":    "package support\n",
		".github/workflows/laws.yml": readFile(t, exampleWorkflow),
		".github/CODEOWNERS":         readFile(t, exampleOwners),
	}
	present = make([]string, 1, 1+len(files))
	present[0] = "go.mod"
	for name := range files {
		present = append(present, name)
	}
	return project(t, files), present, []string{"go.work", "go.work.sum", "vendor/modules.txt"}
}

func allOwned(t *testing.T, file string, paths []string) {
	t.Helper()
	for _, path := range paths {
		if got := owners(t, file, path); !slices.Equal(got, []string{approvers}) {
			t.Errorf("%s has the owners %q", path, got)
		}
	}
}

// LP-1.
func TestProtectedFiles(t *testing.T) {
	guideStates(t, protectionGuide,
		"| `/laws/` | The laws and their support code |",
		"| `/go.mod`, `/go.sum` | The `tool` line, the version of lexlegis and of each dependency, and `replace` lines |",
		"| `/go.work`, `/go.work.sum` | A workspace can replace the library or a package under test. Protect them also while they do not exist |",
		"| `/.github/` | The law job, other workflows that can report a check with the same name, and the code owners file |",
		"| Each script, Makefile or test configuration file that the law job uses | It changes what runs |",
		"| A committed `/vendor/` | It holds the code that the build uses |",
		"Add each other file that the law job or a law reads.",
		"Change them for another layout.",
	)
	dir, present, absent := protectionFixture(t)
	if code, _ := lawJob(t, dir); code != 0 {
		t.Fatal("the fixture law does not pass: exit", code)
	}
	allOwned(t, readFile(t, filepath.Join(dir, ".github/CODEOWNERS")), append(present, absent...))
}

// LP-2.
func TestCodeOwnersExample(t *testing.T) {
	guideStates(t, protectionGuide,
		// The six needs.
		"at the **end** of `.github/CODEOWNERS`", "Name approvers who have write access.",
		"Require a pull request, review from code owners and a passed law job. Keep force pushes off.",
		"select GitHub Actions as the expected source of `laws` (not verified)",
		"dismiss earlier approvals. Require approval of the most recent push",
		"Apply the rules to administrators and allow no bypass",
		"Give each coding agent an identity that is not an approver, has no administrator rights and does not use the token of a person.",
		"The approver is not the author. A person who pushed a commit to a change is also its author.",
		"A project with one person cannot meet this requirement.",
		// The needs without host terms.
		"## What the host must do, on any host", "A new change after an approval removes the approval.",
		"A host that cannot enforce these needs does not meet the specification.",
		"A local git hook does not meet the requirement",
		"This guide does not claim that the GitHub example meets the specification",
	)

	example := readFile(t, exampleOwners)
	var patterns []string
	for line := range strings.Lines(example) {
		if fields := strings.Fields(line); len(fields) > 0 && !strings.HasPrefix(fields[0], "#") {
			patterns = append(patterns, fields[0])
			if !slices.Equal(fields[1:], []string{approvers}) {
				t.Errorf("owners of %q", line)
			}
		}
	}
	want := []string{"/laws/", "/go.mod", "/go.sum", "/go.work", "/go.work.sum", "/.github/", "/vendor/"}
	if !slices.Equal(patterns, want) {
		t.Errorf("patterns %q, want %q", patterns, want)
	}
	for _, p := range []string{"at the end of", "Replace " + approvers} {
		if !strings.Contains(example, p) {
			t.Errorf("no comment says %q", p)
		}
	}
	allOwned(t, example, []string{".github/CODEOWNERS"})

	dir, present, absent := protectionFixture(t)
	allOwned(t, "* @someone-else\n"+example, append(present, absent...))
	if code, _ := lawJob(t, dir); code != 0 {
		t.Error("exit", code)
	}
	allOwned(t, readFile(t, filepath.Join(dir, ".github/CODEOWNERS")), present)
}

// LP-5.
func TestProtectionLimits(t *testing.T) {
	_, limits, ok := strings.Cut(readFile(t, protectionGuide), "\n## Limits\n")
	if !ok {
		t.Fatal("no Limits section")
	}
	limits, _, _ = strings.Cut(limits, "\n## ")
	for _, p := range []string{
		"An approval only shows that a person accepted the change. It does not show that the law is still strong.",
		"Code outside the protected files can change what a law tests.", "an error type that now matches a rejection", "lower the limits or replace a hook",
		"The code under test runs in the same process as the law.",
		"A removed `Test` function is invisible", "a law type that no `Test` function runs", "`go test` skips silently",
		"A `TestMain` or `init` that prints `PASS` and exits", "look for a `TestMain` under `laws/`",
		"A person who controls the host settings can remove the protection.",
		"approval from a person who pushed an earlier commit (not verified). The approver must check the commit list.",
		"An approved change to the law job can skip it or stop it from starting.", "count a skipped job as passed (not verified)",
		"The code owners file alone blocks nothing.",
		"each dependency change needs an approver",
		"A project can pin a commit hash.",
	} {
		if !strings.Contains(limits, p) {
			t.Errorf("Limits does not state %q", p)
		}
	}

	// The two limits that a test can show: exit code 1 becomes 0.
	for name, weaken := range map[string]func(t *testing.T, dir string){
		"removed law file": func(t *testing.T, dir string) {
			t.Helper()
			if err := os.Remove(filepath.Join(dir, "laws/b_test.go")); err != nil {
				t.Fatal(err)
			}
		},
		"changed fake": func(t *testing.T, dir string) {
			t.Helper()
			writeFile(t, filepath.Join(dir, "fake/fake.go"), "package fake\n\nconst Broken = false\n")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := project(t, map[string]string{
				"laws/a_test.go": greenLaw,
				"laws/b_test.go": failingLaw,
				"fake/fake.go":   "package fake\n\nconst Broken = true\n",
			})
			code, out := lawJob(t, dir)
			if code != 1 || !strings.Contains(out, "FAILED b_fails (check)") {
				t.Fatal("before the change: exit", code, out)
			}
			weaken(t, dir)
			if code, _ := lawJob(t, dir); code != 0 {
				t.Error("after the change: exit", code)
			}
		})
	}
}
