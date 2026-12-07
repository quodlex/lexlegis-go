package main

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// moduleRoot is the repository root from this package.
const moduleRoot = "../.."

func readRoot(t *testing.T, file string) string {
	t.Helper()
	return string(readFile(t, filepath.Join(moduleRoot, file)))
}

// conformanceCases maps each conformance case of the specification to the tests
// of this repository that run it. CI cannot read the specification, so the list
// is here.
func conformanceCases() map[string][]string {
	return map[string][]string{
		"Wallet":                {"cmd/lexlegis/wallet_test.go TestWallet"},
		"Rejected action":       {"vacuous_actions_integration_test.go TestVacuousActions"},
		"No verification":       {"vacuous_checks_integration_test.go TestVacuousChecks"},
		"Late verification":     {"vacuous_checks_integration_test.go TestVacuousChecks"},
		"Unexpected error":      {"errors_integration_test.go TestErrors"},
		"Check after rejection": {"rejections_integration_test.go TestRejections"},
		"Condition":             {"law_condition_integration_test.go TestLawCondition"},
		"Hooks":                 {"reset_hooks_integration_test.go TestResetHooks", "cmd/lexlegis/reset_test.go TestResetHooks"},
		"Failed hook":           {"reset_failure_integration_test.go TestResetFailure", "cmd/lexlegis/reset_test.go TestResetFailedHook"},
		"Changed declaration":   {"law_identity_integration_test.go TestLawIdentity"},
		"No laws":               {"cmd/lexlegis/didnotrun_test.go TestPartialRunAndNoLaws"},
		"Partial run":           {"cmd/lexlegis/didnotrun_test.go TestPartialRunAndNoLaws"},
		"Selected law":          {"cmd/lexlegis/select_test.go TestSelect"},
		"Other file":            {"cmd/lexlegis/jsonpath_test.go TestJSONPath"},
		"Invalid seed":          {"seed_integration_test.go TestInvalidSeed", "cmd/lexlegis/seed_test.go TestInvalidSeed"},
	}
}

// RP-11. A text check: CI runs all tests of all modules on both Go versions.
func TestCI(t *testing.T) {
	cases := conformanceCases()
	if len(cases) != 15 { // the wallet case and the 14 behavior cases
		t.Errorf("%d cases", len(cases))
	}
	for name, tests := range cases {
		for _, test := range tests {
			file, function, _ := strings.Cut(test, " ")
			if !strings.Contains(readRoot(t, file), "\nfunc "+function+"(t *testing.T)") {
				t.Errorf("case %s: no %s in %s", name, function, file)
			}
		}
	}

	var modules []string
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && (d.Name() == "testdata" || d.Name() == ".git"):
			return filepath.SkipDir
		case d.Name() == "go.mod":
			dir, relErr := filepath.Rel(moduleRoot, filepath.Dir(path))
			if relErr != nil {
				return fmt.Errorf("path of %s: %w", path, relErr)
			}
			modules = append(modules, dir)
		}
		return nil
	})
	if err != nil || !slices.Equal(modules, []string{"compattest", "dbtest", "."}) {
		t.Errorf("modules %q, %v: add each one to CI and to this test", modules, err)
	}
	checkWorkflow(t)
}

// checkWorkflow checks the steps of the CI workflow.
func checkWorkflow(t *testing.T) {
	t.Helper()
	// A step in a comment does not run, so comment lines do not count.
	var live strings.Builder
	for line := range strings.Lines(readRoot(t, ".github/workflows/ci.yml")) {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			live.WriteString(line)
		}
	}
	workflow := live.String()
	for _, p := range []string{
		"on:\n  push:\n    branches: [main]\n  pull_request:\n",
		`go: ["1.26", "1.27"]` + "\n",
		"run: scripts/go.sh ${{ matrix.go }} . test ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} . test -race ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} compattest test ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} compattest test -race ./...\n",
		"GO_VERSION: ${{ matrix.go }}\n",
		"run: scripts/go.sh ${{ matrix.go }} . run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} compattest run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} dbtest run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} . run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} compattest run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...\n",
		"run: scripts/go.sh ${{ matrix.go }} dbtest run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...\n",
		"docker compose -f dbtest/compose.yaml run --rm go sh -c 'go vet ./... && go test ./... && go test -race ./...'\n",
	} {
		if !strings.Contains(workflow, p) {
			t.Errorf("the workflow does not hold %q", p)
		}
	}
	// No way to skip a job or a test, or to ignore a failure.
	for _, p := range []string{"if:", "continue-on-error", "|| true", "paths", "exclude", "-run=", "-skip", "-short"} {
		if strings.Contains(workflow, p) {
			t.Errorf("the workflow holds %q", p)
		}
	}
}
