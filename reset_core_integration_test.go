package lexlegis_test

import (
	"slices"
	"strings"
	"testing"
)

// HK-8.
func TestResetCore(t *testing.T) {
	out, err := testCommand(t, "go", "list", "-deps", "-f", "{{.ImportPath}} {{.Standard}}", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		path, standard, _ := strings.Cut(line, " ")
		if standard != "true" && !strings.HasPrefix(path, "github.com/quodlex/lexlegis-go") {
			t.Error("dependency outside the standard library:", path)
		}
		if path == "database/sql" {
			t.Error("the core imports database/sql")
		}
	}
	if slices.Contains(strings.Fields(readFile(t, "go.mod")), "require") {
		t.Error("go.mod has a require directive")
	}
	r := runFixture(t, "reset_core")
	r.exit(t, 0)
	r.passed(t, "memory")
}
