package dbtest_test

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go/internal/report"
	"github.com/quodlex/lexlegis-go/sqlreset"
	_ "modernc.org/sqlite"
)

type database struct{ name, driver, dsn string }

// The defaults are the servers of compose.yaml. A server that cannot be reached
// fails the test. Nothing skips.
func postgres() database {
	return database{"postgres", "pgx", cmp.Or(os.Getenv("DBTEST_POSTGRES"), "postgres://postgres:pw@postgres:5432/postgres?sslmode=disable&connect_timeout=10")}
}

func mysqlDB() database {
	return database{"mysql", "mysql", cmp.Or(os.Getenv("DBTEST_MYSQL"), "root:pw@tcp(mysql:3306)/t?timeout=10s")}
}

func sqliteDB(t *testing.T) database {
	t.Helper()
	return database{"sqlite", "sqlite", filepath.Join(t.TempDir(), "db")}
}

// databases lists the databases that a test runs on, one subtest for each.
func databases(t *testing.T) []database {
	t.Helper()
	return []database{postgres(), mysqlDB(), sqliteDB(t)}
}

func must(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}

// closeIt closes c at the end of a test. A second Close of a database, rows or
// statement is allowed, so a test can also close one in the middle.
func closeIt(tb testing.TB, c io.Closer) {
	tb.Helper()
	if err := c.Close(); err != nil {
		tb.Error(err)
	}
}

// ignore logs an error that the test expects and does not judge.
func ignore(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Log("ignored:", err)
	}
}

// plain runs statements on a handle without the adapter.
func plain(t *testing.T, d database, queries ...string) {
	t.Helper()
	db, err := sql.Open(d.driver, d.dsn)
	must(t, err)
	defer closeIt(t, db)
	for _, q := range queries {
		_, err = db.ExecContext(t.Context(), q)
		must(t, err)
	}
}

// newTables makes the empty table item.
func newTables(t *testing.T, d database) {
	t.Helper()
	plain(t, d, "DROP TABLE IF EXISTS item", "DROP TABLE IF EXISTS extra",
		"CREATE TABLE item (id INT PRIMARY KEY, name VARCHAR(40))")
}

// begin starts a run on an open transaction of d, without new tables.
func begin(t *testing.T, d database) (*sqlreset.Tx, *sql.DB) {
	t.Helper()
	tx, err := sqlreset.Begin(t.Context(), d.driver, d.dsn)
	must(t, err)
	t.Cleanup(func() { ignore(t, tx.Rollback()) }) // a test can have rolled back already
	return tx, tx.DB()
}

func start(t *testing.T, d database) (*sqlreset.Tx, *sql.DB) {
	t.Helper()
	newTables(t, d)
	return begin(t, d)
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// count is the number of rows of item.
func count(t *testing.T, q queryer) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var n int
	must(t, q.QueryRowContext(ctx, "SELECT COUNT(*) FROM item").Scan(&n))
	return n
}

// outside is the number of rows that another handle sees.
func outside(t *testing.T, d database, table string) int {
	t.Helper()
	db, err := sql.Open(d.driver, d.dsn)
	must(t, err)
	defer closeIt(t, db)
	var n int
	must(t, db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM "+table).Scan(&n))
	return n
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// insert adds a row. The tests check the text and the type of the error as the
// adapter gave it, so insert does not wrap it.
//
//nolint:wrapcheck // see the comment above.
func insert(ctx context.Context, e execer, id string) error {
	_, err := e.ExecContext(ctx, "INSERT INTO item VALUES ("+id+",'a')")
	return err
}

// restored rolls back and checks that no row remains.
func restored(t *testing.T, tx *sqlreset.Tx, d database) {
	t.Helper()
	must(t, tx.Rollback())
	if n := outside(t, d, "item"); n != 0 {
		t.Error("rows remain:", n)
	}
}

func ownError(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil || !strings.HasPrefix(err.Error(), "sqlreset: ") {
		t.Errorf("error %v, want one that starts with sqlreset:", err)
		return
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error %q does not hold %q", err, p)
		}
	}
}

// cleanEnv is the environment of the test without LEXLEGIS_ variables.
func cleanEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(e, "LEXLEGIS_") })
}

// runLaws runs go test on testdata/<name>/laws in a child process and returns
// the records by law name.
func runLaws(t *testing.T, name string, env ...string) map[string]report.Record {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "./laws/")
	cmd.Dir = filepath.Join("testdata", name)
	cmd.Env = slices.Concat(cleanEnv(), []string{"LEXLEGIS_SEED=1", "LEXLEGIS_REPORT_DIR=" + dir}, env)
	out, err := cmd.CombinedOutput()
	if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("fixture %s:\n%s", name, out)
		}
	})
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	must(t, err)
	records := map[string]report.Record{}
	for _, f := range files {
		if filepath.Base(f) == "stop" { // written after a hook failure
			continue
		}
		record, err := report.Read(f)
		must(t, err)
		records[record.Law] = record
	}
	return records
}

// exitsWith2 runs the lexlegis command in testdata/<name>. Standard error must
// hold each part, so that a fixture that was not found cannot pass.
func exitsWith2(t *testing.T, name string, parts ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "tool", "lexlegis")
	cmd.Dir = filepath.Join("testdata", name)
	cmd.Env = cleanEnv()
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 2 {
		t.Errorf("%s: %v, want exit code 2", name, err)
	}
	for _, p := range parts {
		if !strings.Contains(stderr.String(), p) {
			t.Errorf("%s: standard error does not hold %q:\n%s", name, p, stderr.String())
		}
	}
}
