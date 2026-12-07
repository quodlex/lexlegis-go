package dbtest_test

import (
	"os"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// DB-7, the guide.
func TestLimitsGuide(t *testing.T) {
	data, err := os.ReadFile("../doc/guide/database.md")
	must(t, err)
	text := strings.Join(strings.Fields(string(data)), " ")
	for _, p := range []string{
		"(reset.md)", "errors.Join", "sqlreset.Begin(", "`Rollback`", "`DB`",
		"PostgreSQL 18.7", "MySQL 8.4.13", "v5.13.0", "v1.11.0", "v1.64.0",
		"Use a disposable database, never a production one.",
		"Nothing is committed. Faults of isolation, of deferred checks at commit and of after-commit work stay hidden.",
		"Application transactions are savepoints. Isolation levels and read-only transactions return an error.",
		"Without a context deadline it hangs.",
		"table changes and similar statements commit implicitly",
		"PostgreSQL sequences and MySQL `AUTO_INCREMENT` values are not reset", "also with `AUTOINCREMENT`",
		"`now()` and `CURRENT_TIMESTAMP` return the start time of the transaction", "`created_at`",
		"such as MyISAM or MEMORY, are not rolled back",
		"Raw transaction and savepoint statements are not supported.",
		"`ON CONFLICT ROLLBACK` and `RAISE(ROLLBACK)`", "later statements can commit before the adapter sees the escape",
		"`sql.Conn.Raw`", "`DB.Driver()`",
		"returns a `sqlreset:` error instead of waiting",
		"Do not close the handle from `DB` before the run ends.",
		"Writes through any other handle or connection stay.", "busy error",
		"closes the connection with `pgx` and `go-sql-driver/mysql`", "A canceled write on SQLite ends the whole transaction.",
		"Each run opens a new connection. The cost is not measured.",
		"A SQLite in-memory database is empty in each run, so `Given` must create its tables.",
		"Native `pgx` is not covered.", "Only these drivers and databases are supported.",
		"After a process crash, the adapter does not run `Rollback`.",
		"`CREATE INDEX CONCURRENTLY` and `VACUUM`",
		"`PRAGMA foreign_keys`", "Set them in the data source name.",
	} {
		if !strings.Contains(text, p) {
			t.Errorf("the guide does not state %q", p)
		}
	}
}

func passedLaws(t *testing.T, d database, laws ...string) {
	t.Helper()
	records := runLaws(t, "limits", "LAW_DRIVER="+d.driver, "LAW_DSN="+d.dsn)
	for _, law := range laws {
		if got := records[law]; got.State != report.Passed {
			t.Errorf("%s: %q %q %q", law, got.State, got.Message, got.Cause)
		}
	}
}

// DB-7: the effects that the page says remain.
func TestLimitsPostgres(t *testing.T) {
	d := postgres()
	plain(t, d, "DROP SEQUENCE IF EXISTS limits_seq", "CREATE SEQUENCE limits_seq",
		"DROP TABLE IF EXISTS limits_other", "CREATE TABLE limits_other (id INT)")
	// One run each, after the one law value that only reads the declarations.
	passedLaws(t, d, "outside", "now")
	if n := outside(t, d, "limits_other"); n != 1 {
		t.Error("rows of the second handle:", n)
	}
	if n := outside(t, d, "limits_seq WHERE is_called AND last_value = 1"); n != 1 {
		t.Error("the sequence value went back")
	}
}

func TestLimitsMyisam(t *testing.T) {
	d := mysqlDB()
	plain(t, d, "DROP TABLE IF EXISTS limits_myisam", "CREATE TABLE limits_myisam (id INT) ENGINE=MyISAM")
	passedLaws(t, d, "myisam")
	if n := outside(t, d, "limits_myisam"); n != 1 {
		t.Error("rows of the MyISAM table:", n)
	}
}
