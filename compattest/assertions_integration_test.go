package compattest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	// The fixture imports these. The imports here keep them in go.mod.
	_ "github.com/quodlex/lexlegis-go"
	_ "github.com/stretchr/testify/assert"  //nolint:testifylint // the import keeps the module in go.mod for the fixture.
	_ "github.com/stretchr/testify/require" //nolint:testifylint // the import keeps the module in go.mod for the fixture.
	_ "gotest.tools/v3/assert"
)

// EX-9. The library lets no other module read its record types, so this test
// reads the go test output.
func TestAssertionPackages(t *testing.T) {
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "./laws/...")
	cmd.Dir = filepath.Join("testdata", "assertions")
	env := slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(e, "LEXLEGIS_") })
	cmd.Env = slices.Concat(env, []string{"LEXLEGIS_SEED=1"})
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("go test passed, want failing laws")
	}
	output := string(out)
	check := func(law string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if !regexp.MustCompile(strings.ReplaceAll(p, "LAW", law)).MatchString(output) {
				t.Errorf("law %s: output does not hold %q", law, p)
			}
		}
	}
	for _, law := range []string{"passing_assert", "passing_require", "passing_gotest"} {
		check(law, `FAILED LAW \(vacuous\)`)
	}
	for _, law := range []string{"wrapped", "after_require"} {
		check(law, "law LAW passed")
	}
	for _, law := range []string{"failing_assert", "failing_require", "failing_gotest"} {
		check(law, `FAILED LAW \(check\)`)
	}
	check("", "assert total", "require total", "gotest total")
	if t.Failed() {
		t.Log(output)
	}
}
