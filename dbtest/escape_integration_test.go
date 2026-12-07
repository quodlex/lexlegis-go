package dbtest_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/quodlex/lexlegis-go/internal/report"
	"github.com/quodlex/lexlegis-go/sqlreset"
	"modernc.org/sqlite"
)

// DB-5

const escaped = "the outer transaction ended or was lost; rows can remain"

func escapes(t *testing.T, tx *sqlreset.Tx, label ...any) {
	t.Helper()
	if err := tx.Rollback(); err == nil || !strings.Contains(err.Error(), escaped) {
		t.Error(append(label, "rollback error:", err)...)
	}
}

// refused checks that the handle lets nothing reach the database any more.
func refused(t *testing.T, db *sql.DB) {
	t.Helper()
	ownError(t, insert(t.Context(), db, "90"))
	_, err := db.QueryContext(t.Context(), "SELECT 1") //nolint:rowserrcheck,sqlclosecheck // the handle refuses, so there are no rows.
	ownError(t, err)
	_, err = db.PrepareContext(t.Context(), "SELECT 1") //nolint:sqlclosecheck // the handle refuses, so there is no statement.
	ownError(t, err)
	_, err = db.BeginTx(t.Context(), nil)
	ownError(t, err)
}

// run sends one statement in the named form.
//
//nolint:wrapcheck // the tests check the text and the type of the error as the adapter gave it.
func run(t *testing.T, db *sql.DB, app *sql.Tx, form, query string) error {
	t.Helper()
	switch form {
	case "query":
		r, err := db.QueryContext(t.Context(), query)
		if err != nil {
			return err
		}
		r.Next()
		ignore(t, r.Err())
		return r.Close() //nolint:sqlclosecheck // the helper gives the error of Close to its caller.
	case "prepared":
		s, err := db.PrepareContext(t.Context(), query)
		if err != nil {
			return err
		}
		defer func() { ignore(t, s.Close()) }()
		_, err = s.ExecContext(t.Context())
		return err
	case "transaction":
		_, err := app.ExecContext(t.Context(), query)
		return err
	}
	_, err := db.ExecContext(t.Context(), query)
	return err
}

// escapeStatement sends the queries in the named form, then checks the escape.
func escapeStatement(t *testing.T, d database, name, form string, queries []string) {
	t.Helper()
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	var app *sql.Tx
	var err error
	if form == "transaction" {
		app, err = db.BeginTx(t.Context(), nil)
		must(t, err)
	}
	for _, q := range queries {
		ignore(t, run(t, db, app, form, q)) // detection can come later
	}
	if app != nil {
		ignore(t, app.Commit())
	}
	ignore(t, insert(t.Context(), db, "2"))
	escapes(t, tx, name, form)
}

func TestEscapeStatements(t *testing.T) {
	cases := map[string]map[string][]string{
		"all":   {"commit": {"COMMIT"}, "rollback": {"ROLLBACK"}},
		"mysql": {"table change": {"CREATE TABLE extra (a INT)"}},
		"sqlite": {
			"raise":       {"CREATE TRIGGER tr BEFORE INSERT ON item WHEN NEW.id=7 BEGIN SELECT RAISE(ROLLBACK,'no'); END", "INSERT INTO item VALUES (7,'a')"},
			"on conflict": {"INSERT OR ROLLBACK INTO item VALUES (1,'a')"},
		},
	}
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			for _, set := range []string{"all", d.name} {
				for name, queries := range cases[set] {
					for _, form := range []string{"exec", "query", "prepared", "transaction"} {
						escapeStatement(t, d, name, form, queries)
					}
				}
			}
			escapeCommitThenBegin(t, d)
		})
	}
}

// escapeCommitThenBegin sends COMMIT, then BEGIN, with no guard between them.
func escapeCommitThenBegin(t *testing.T, d database) {
	t.Helper()
	tx, db := start(t, d)
	app, err := db.BeginTx(t.Context(), nil)
	must(t, err)
	_, err = app.ExecContext(t.Context(), "COMMIT")
	ignore(t, err)
	_, err = app.ExecContext(t.Context(), "BEGIN")
	ignore(t, err)
	ignore(t, app.Rollback())
	escapes(t, tx, "commit and begin")
}

func TestEscapeStopsLaterCalls(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			// SQLite and PostgreSQL see it at once. MySQL sees it at the release.
			err := run(t, db, nil, "exec", "COMMIT")
			ownError(t, err, escaped)
			refused(t, db)
			escapes(t, tx)
			if n := outside(t, d, "item"); n != 0 {
				t.Error("a later write reached the database:", n)
			}
		})
	}
}

func TestEscapeKeepsDriverError(t *testing.T) {
	d := sqliteDB(t)
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	_, err := db.ExecContext(t.Context(), "INSERT OR ROLLBACK INTO item VALUES (1,'a')")
	var driverErr *sqlite.Error
	if !errors.As(err, &driverErr) || !strings.Contains(err.Error(), escaped) {
		t.Error(err)
	}
	refused(t, db)
	escapes(t, tx)
}

func TestEscapeSeenThroughRowsErr(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			r, err := db.QueryContext(t.Context(), "COMMIT")
			must(t, err)
			defer func() { ignore(t, r.Close()) }()
			for r.Next() {
			}
			ownError(t, r.Err(), escaped)
			escapes(t, tx)
		})
	}
}

func TestEscapeLostConnection(t *testing.T) {
	for _, d := range []database{postgres(), mysqlDB()} {
		for _, form := range []string{"exec", "transaction", "ping", "none"} {
			lostConnection(t, d, form)
		}
	}
}

// lostConnection kills the connection of the application, then uses it in the given form.
func lostConnection(t *testing.T, d database, form string) {
	t.Helper()
	tx, db := start(t, d)
	idQuery, kill := "SELECT pg_backend_pid()", "SELECT pg_terminate_backend(%d, 5000)"
	if d.name == "mysql" {
		idQuery, kill = "SELECT CONNECTION_ID()", "KILL %d"
	}
	var id int
	must(t, db.QueryRowContext(t.Context(), idQuery).Scan(&id))
	var app *sql.Tx
	var err error
	if form == "transaction" {
		app, err = db.BeginTx(t.Context(), nil)
		must(t, err)
	}
	plain(t, d, fmt.Sprintf(kill, id))
	time.Sleep(100 * time.Millisecond)
	useLostConnection(t, d, db, app, form)
	escapes(t, tx, d.name, form)
	if n := outside(t, d, "item"); n != 0 {
		t.Error(d.name, form, "rows", n)
	}
}

// useLostConnection checks that the lost connection fails in the given form.
func useLostConnection(t *testing.T, d database, db *sql.DB, app *sql.Tx, form string) {
	t.Helper()
	switch form {
	case "ping":
		if db.PingContext(t.Context()) == nil {
			t.Error(d.name, "ping of a lost connection")
		}
	case "none":
	default:
		if run(t, db, app, form, dup) == nil || app == nil && insert(t.Context(), db, "2") == nil {
			t.Error(d.name, form, "a statement worked")
		}
		if app != nil {
			ignore(t, app.Commit())
		}
		refused(t, db)
	}
}

func TestEscapeCanceledStatement(t *testing.T) {
	for _, c := range []struct {
		d     database
		query string
	}{
		{postgres(), "SELECT pg_sleep(5)"},
		{postgres(), "INSERT INTO item SELECT 5,'a' FROM pg_sleep(5)"},
		{mysqlDB(), "SELECT SLEEP(5)"},
		{mysqlDB(), "INSERT INTO item SELECT 5,SLEEP(5)"},
		{sqliteDB(t), "INSERT INTO item WITH RECURSIVE c(x) AS (SELECT 10 UNION ALL SELECT x+1 FROM c WHERE x<30000000) SELECT x,'a' FROM c"},
	} {
		tx, db := start(t, c.d)
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		_, err := db.ExecContext(ctx, c.query)
		cancel()
		if err == nil {
			t.Error(c.d.name, c.query, "not canceled")
		}
		refused(t, db)
		escapes(t, tx, c.d.name, c.query)
	}
}

func TestEscapeMySQLDeadlock(t *testing.T) {
	d := mysqlDB()
	for _, form := range []string{"exec", "transaction"} {
		newTables(t, d)
		plain(t, d, "INSERT INTO item VALUES (1,'a'),(2,'a')")
		other, err := sql.Open(d.driver, d.dsn)
		must(t, err)
		defer closeIt(t, other)
		heavy, err := other.BeginTx(t.Context(), nil)
		must(t, err)
		for id := 10; id < 40; id++ { // so that the heavy one is not the victim
			must(t, insert(t.Context(), heavy, strconv.Itoa(id)))
		}
		_, err = heavy.ExecContext(t.Context(), "UPDATE item SET name='o' WHERE id=2")
		must(t, err)

		tx, db := begin(t, d)
		var app *sql.Tx
		if form == "transaction" {
			app, err = db.BeginTx(t.Context(), nil)
			must(t, err)
		}
		must(t, run(t, db, app, form, "UPDATE item SET name='x' WHERE id=1"))
		done := make(chan error)
		go func() {
			time.Sleep(300 * time.Millisecond)
			_, err := heavy.ExecContext(t.Context(), "UPDATE item SET name='o' WHERE id=1")
			done <- err
		}()
		if run(t, db, app, form, "UPDATE item SET name='x' WHERE id=2") == nil {
			t.Error(form, "no deadlock")
		}
		must(t, <-done)
		must(t, heavy.Rollback())
		if app != nil {
			ignore(t, app.Commit())
		}
		escapes(t, tx, form)
	}
}

// An escaped law is not shown as passed, also if a rejection entry matches the
// error that showed the escape.
func TestEscapeLaw(t *testing.T) {
	d := sqliteDB(t)
	newTables(t, d)
	records := runLaws(t, "sqlreset", "LAW_DRIVER="+d.driver, "LAW_DSN="+d.dsn, "LAW_SET=escape")
	for _, law := range []string{"raw_commit", "rejected_escape"} {
		got := records[law]
		if got.State != report.DidNotRun || !strings.Contains(got.Cause, escaped) {
			t.Errorf("%s: %q %q %q", law, got.State, got.Message, got.Cause)
		}
	}
}

func TestEscapeExitCode(t *testing.T) {
	exitsWith2(t, "exit_escape", "law raw_commit did not run", escaped)
}
