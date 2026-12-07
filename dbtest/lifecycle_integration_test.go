package dbtest_test

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/quodlex/lexlegis-go/internal/report"
	"github.com/quodlex/lexlegis-go/sqlreset"
)

// DB-2

func TestLifecycleBeginFails(t *testing.T) {
	// The other connection holds the write lock, so BEGIN IMMEDIATE fails.
	locked := sqliteDB(t)
	newTables(t, locked)
	holder, db := begin(t, locked)
	must(t, insert(t.Context(), db, "1"))
	defer func() { must(t, holder.Rollback()) }()

	for name, d := range map[string]database{
		"unknown driver":         {driver: "nope", dsn: "password=secretpw"},
		"postgres unreachable":   {driver: "pgx", dsn: "postgres://u:secretpw@nohost.invalid/x"}, //nolint:gosec // G101: a made-up password that the test looks for in the error.
		"mysql unreachable":      {driver: "mysql", dsn: "root:secretpw@tcp(nohost.invalid:3306)/t"},
		"sqlite bad path":        {driver: "sqlite", dsn: "/no/such/dir/secretpw.db"},
		"transaction not begun":  {driver: "sqlite", dsn: "file:" + locked.dsn + "?_txlock=immediate"},
		"transaction, base form": {driver: "bare", dsn: "/no/such/dir/secretpw.db"},
	} {
		tx, err := sqlreset.Begin(t.Context(), d.driver, d.dsn)
		if tx != nil {
			t.Error(name, "gave a Tx")
		}
		ownError(t, err)
		if err != nil && strings.Contains(err.Error(), "secretpw@") {
			t.Error(name, "shows the data source name:", err)
		}
	}
}

// openFiles counts the file descriptors of this process on path.
func openFiles(t *testing.T, path string) (n int) {
	t.Helper()
	path, err := filepath.EvalSymlinks(path)
	must(t, err)
	fds, err := os.ReadDir("/proc/self/fd")
	must(t, err)
	for _, fd := range fds {
		if target, err := os.Readlink("/proc/self/fd/" + fd.Name()); err == nil && target == path {
			n++
		}
	}
	return n
}

// An open SQLite connection holds its file open, so the count shows a leak.
func TestLifecycleFailedBeginCloses(t *testing.T) {
	d := sqliteDB(t)
	newTables(t, d)

	// SQLite delays the close of a file while this process holds a lock on it,
	// so count after the holder ended.
	holder, db := begin(t, d)
	must(t, insert(t.Context(), db, "1"))
	if openFiles(t, d.dsn) == 0 {
		t.Fatal("the count does not see an open connection")
	}
	if _, err := sqlreset.Begin(t.Context(), d.driver, "file:"+d.dsn+"?_txlock=immediate"); err == nil {
		t.Fatal("the transaction began")
	}
	must(t, holder.Rollback())
	if n := openFiles(t, d.dsn); n != 0 {
		t.Error("after a failed transaction, open files:", n)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	opened := false
	duringOpen = func() { opened = true; cancel() }
	defer func() { duringOpen = func() {} }()
	tx, err := sqlreset.Begin(ctx, "lateopen", d.dsn)
	if tx != nil || !opened || !errors.Is(err, context.Canceled) {
		t.Error(tx, opened, err)
	}
	ownError(t, err)
	if n := openFiles(t, d.dsn); n != 0 {
		t.Error("after a late Open, open files:", n)
	}
}

func TestLifecycleBeginContext(t *testing.T) {
	// A server that accepts and never answers.
	silent, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	must(t, err)
	defer closeIt(t, silent)
	for _, d := range []database{
		{driver: "pgx", dsn: "postgres://u@" + silent.Addr().String() + "/x?sslmode=disable"},
		{driver: "mysql", dsn: "u@tcp(" + silent.Addr().String() + ")/x"},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		tx, err := sqlreset.Begin(ctx, d.driver, d.dsn)
		cancel()
		if tx != nil || !errors.Is(err, context.DeadlineExceeded) {
			t.Error(d.driver, tx, err)
		}
		ownError(t, err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, err := sqlreset.Begin(canceled, d.driver, d.dsn)
			if tx != nil || !errors.Is(err, context.Canceled) {
				t.Error(tx, err)
			}
		})
	}
}

func TestLifecycleCancelAfterBegin(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			newTables(t, d)
			ctx, cancel := context.WithCancel(t.Context())
			tx, err := sqlreset.Begin(ctx, d.driver, d.dsn)
			must(t, err)
			cancel()
			time.Sleep(50 * time.Millisecond)
			must(t, insert(t.Context(), tx.DB(), "1"))
			restored(t, tx, d)
		})
	}
}

func TestLifecycleRollbackTwice(t *testing.T) {
	var none *sqlreset.Tx
	must(t, none.Rollback())
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, tx.Rollback())
			must(t, tx.Rollback())
			if insert(t.Context(), db, "1") == nil {
				t.Error("the handle works after Rollback")
			}
		})
	}
}

// Rollback does not wait for open rows or an application transaction.
func TestLifecycleOpenAtRollback(t *testing.T) {
	big := map[string]string{
		"postgres": "SELECT g FROM generate_series(1,100000) g",
		"mysql":    "WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c WHERE x<1000) SELECT a.x FROM c a, c b",
		"sqlite":   "WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c WHERE x<100000) SELECT x FROM c",
	}
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			for _, form := range []string{"rows", "prepared rows", "transaction", "reading"} {
				if form == "transaction" {
					openTransactionAtRollback(t, d)
				} else {
					openRowsAtRollback(t, d, form, big[d.name])
				}
			}
		})
	}
}

// openTransactionAtRollback rolls back while an application transaction has open rows.
func openTransactionAtRollback(t *testing.T, d database) {
	t.Helper()
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	app, err := db.BeginTx(t.Context(), nil)
	must(t, err)
	must(t, insert(t.Context(), app, "2"))
	open, err := app.QueryContext(t.Context(), "SELECT id FROM item")
	must(t, err)
	defer func() { ignore(t, open.Close()) }()
	open.Next()
	restored(t, tx, d)
	if open.Next() || app.Commit() == nil {
		t.Error("rows or transaction still work")
	}
	ignore(t, open.Err())
}

// openRowsAtRollback rolls back while rows are open, in the given form.
func openRowsAtRollback(t *testing.T, d database, form, query string) {
	t.Helper()
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	run := func() (*sql.Rows, error) { return db.QueryContext(t.Context(), query) }
	if form == "prepared rows" {
		s, err := db.PrepareContext(t.Context(), query)
		must(t, err)
		defer func() { ignore(t, s.Close()) }()
		run = func() (*sql.Rows, error) { return s.QueryContext(t.Context()) }
	}
	open, err := run()
	must(t, err)
	defer func() { ignore(t, open.Close()) }()
	open.Next()
	done := make(chan struct{})
	if form == "reading" {
		go func() {
			defer close(done)
			for open.Next() {
			}
		}()
	}
	restored(t, tx, d)
	if form == "reading" {
		<-done
		return
	}
	for open.Next() { // rows that database/sql already holds
	}
	if open.Err() == nil {
		t.Error(form, "no error after Rollback")
	}
}

func TestLifecycleCloseOfRowsFails(t *testing.T) {
	d := postgres()
	d.driver = "badclose"
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	open, err := db.QueryContext(t.Context(), "SELECT g FROM generate_series(1,100000) g")
	must(t, err)
	defer func() { ignore(t, open.Close()) }()
	open.Next()
	ignore(t, open.Err())
	err = tx.Rollback()
	ownError(t, err, "sqlreset: rollback: connection still busy")
	if err != nil && strings.Contains(err.Error(), "outer transaction") {
		t.Error("reported as an escape:", err)
	}
	must(t, tx.Rollback())
	if n := outside(t, postgres(), "item"); n != 0 {
		t.Error("rows remain:", n)
	}
}

func TestLifecycleRollbackFails(t *testing.T) {
	d := postgres()
	tx, db := start(t, d)
	killPostgres(t, d, db)
	ownError(t, tx.Rollback(), "sqlreset: rollback: ")
	if insert(t.Context(), db, "1") == nil {
		t.Error("the handle works after Rollback")
	}
}

// A law whose Begin fails has a hook failure, and its AfterRun calls Rollback
// on a nil Tx.
func TestLifecycleLaw(t *testing.T) {
	records := runLaws(t, "sqlreset", "LAW_DRIVER=pgx", "LAW_DSN=postgres://u:secretpw@nohost.invalid/x", "LAW_SET=begin")
	got := records["pass"]
	if got.State != report.DidNotRun || !strings.Contains(got.Cause, "sqlreset: begin: ") ||
		strings.Contains(got.Cause, "secretpw") || strings.Contains(got.Cause, "AfterRun") {
		t.Errorf("%q %q", got.State, got.Cause)
	}
}

func TestLifecycleExitCode(t *testing.T) {
	exitsWith2(t, "exit_begin", "law begin_fails did not run", "sqlreset: begin: ")
	exitsWith2(t, "exit_rollback", "law rollback_fails did not run", "hook failure: law rollback_fails, AfterRun", "sqlreset: ")
}
