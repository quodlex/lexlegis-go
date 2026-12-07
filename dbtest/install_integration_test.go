package dbtest_test

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// DB-8. CI runs this module on Go 1.26 and 1.27.

func TestInstallNoRequirement(t *testing.T) {
	data, err := os.ReadFile("../go.mod")
	must(t, err)
	if strings.Contains(string(data), "require") {
		t.Error("the main module requires a module")
	}
}

func TestInstallImports(t *testing.T) {
	files, err := filepath.Glob("../sqlreset/*.go")
	must(t, err)
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		must(t, err)
		checked++
		for _, i := range parsed.Imports {
			path := strings.Trim(i.Path.Value, `"`)
			// A standard library path has no dot in its first element.
			if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
				t.Error(f, "imports", path)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no source file")
	}
}

func TestInstallUnreachableServerFails(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "-run", "^TestRollbackRows$", ".")
	cmd.Env = slices.Concat(os.Environ(), []string{
		"DBTEST_POSTGRES=postgres://u@127.0.0.1:1/x?sslmode=disable",
		"DBTEST_MYSQL=u@tcp(127.0.0.1:1)/x",
	})
	out, err := cmd.CombinedOutput()
	if err == nil || strings.Contains(string(out), "SKIP") ||
		!strings.Contains(string(out), "--- FAIL: TestRollbackRows/postgres") ||
		!strings.Contains(string(out), "--- FAIL: TestRollbackRows/mysql") {
		t.Errorf("%v\n%s", err, out)
	}
}

// DB-8: the wallet law on a table, on each database.
func TestInstallWallet(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			plain(t, d, "DROP TABLE IF EXISTS wallet", "CREATE TABLE wallet (balance INT)", "INSERT INTO wallet VALUES (100)")
			env := []string{"LAW_DRIVER=" + d.driver, "LAW_DSN=" + d.dsn}
			got := runLaws(t, "wallet", env...)["balance_never_negative"]
			if got.State != report.Failed || got.Reason != "check" || !strings.HasPrefix(got.Message, "balance is -1") {
				t.Errorf("faulty: %q %q %q %q", got.State, got.Reason, got.Message, got.Cause)
			}
			got = runLaws(t, "wallet", slices.Concat(env, []string{"FIXED=1"})...)["balance_never_negative"]
			if got.State != report.Passed {
				t.Errorf("fixed: %q %q %q", got.State, got.Message, got.Cause)
			}
			if n := outside(t, d, "wallet WHERE balance = 100"); n != 1 {
				t.Error("the balance changed")
			}
		})
	}
}
