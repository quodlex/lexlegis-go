package dbtest_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// HK-1, database criterion. The law writes its own reset with database/sql.
func TestResetHooksDatabase(t *testing.T) {
	d := postgres()
	plain(t, d, "DROP TABLE IF EXISTS reset_hooks", "CREATE TABLE reset_hooks (id INT PRIMARY KEY)")
	got := runLaws(t, "reset_hooks", "LAW_DSN="+d.dsn)["rows"]
	// Given fails if a run sees an earlier row.
	if got.State != report.Passed || got.Runs != 20 {
		t.Errorf("%q %d %q %q", got.State, got.Runs, got.Message, got.Cause)
	}
	if n := outside(t, d, "reset_hooks"); n != 0 {
		t.Error("rows remain:", n)
	}
}
