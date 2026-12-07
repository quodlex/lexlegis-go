package dbtest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// HK-7, database criterion. The page criterion is in the main module.
func TestResetLimitsDatabase(t *testing.T) {
	d := postgres()
	plain(t, d, "DROP TABLE IF EXISTS reset_limits", "CREATE TABLE reset_limits (id SERIAL PRIMARY KEY)")
	file := filepath.Join(t.TempDir(), "effects")
	// Given fails unless the variable, the file and the second connection all
	// still hold what earlier runs did.
	got := runLaws(t, "reset_limits", "LAW_DSN="+d.dsn, "LAW_FILE="+file)["leftovers"]
	if got.State != report.Passed || got.Runs != 5 {
		t.Errorf("%q %d %q %q", got.State, got.Runs, got.Message, got.Cause)
	}
	//nolint:gosec // G304: the test reads the file that it named.
	data, err := os.ReadFile(file)
	must(t, err)
	if rows := outside(t, d, "reset_limits"); rows != 5 || len(data) != 5 {
		t.Error("rows", rows, "file", len(data))
	}
}
