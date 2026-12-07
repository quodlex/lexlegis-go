package dbtest_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	"modernc.org/sqlite"
)

// DB-4.

const dup = "INSERT INTO item VALUES (1,'a')"

// driverError says if err holds the error type of the driver.
func driverError(err error) bool {
	var p *pgconn.PgError
	var m *mysql.MySQLError
	var s *sqlite.Error
	return errors.As(err, &p) || errors.As(err, &m) || errors.As(err, &s)
}

func TestGuardForms(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, insert(t.Context(), db, "1"))
			check := func(form string, err error) {
				t.Helper()
				if !driverError(err) {
					t.Errorf("%s: error %v (%T), want a driver error", form, err, err)
				}
				if n := count(t, db); n != 1 {
					t.Error(form, "rows", n)
				}
			}
			_, err := db.ExecContext(t.Context(), dup)
			check("exec", err)
			r, err := db.QueryContext(t.Context(), dup)
			if err == nil {
				defer func() { closeIt(t, r) }()
				for r.Next() {
				}
				err = r.Err()
			}
			check("query", err)
			var v int
			check("query row", db.QueryRowContext(t.Context(), "SELECT nope FROM item").Scan(&v))
			_, err = db.PrepareContext(t.Context(), "SELECT nope FROM item") //nolint:sqlclosecheck // the statement fails, so there is nothing to close.
			check("prepare", err)
			s, err := db.PrepareContext(t.Context(), dup)
			must(t, err)
			defer func() { closeIt(t, s) }()
			_, err = s.ExecContext(t.Context())
			check("prepared exec", err)
			must(t, s.Close())
			restored(t, tx, d)
		})
	}
}

func TestGuardRows(t *testing.T) {
	// Each query fails while its rows are read.
	bad := map[string]string{
		"postgres": "SELECT 1/(3-g) FROM generate_series(1,5) g",
		"mysql":    "SELECT IF(n=2,(SELECT 1 UNION SELECT 2),n) FROM (SELECT 1 n UNION ALL SELECT 2) q",
		"sqlite":   "SELECT abs(n) FROM (SELECT 1 n UNION ALL SELECT -9223372036854775808)",
	}
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			want := 1
			must(t, insert(t.Context(), db, "1"))
			if d.name != "mysql" { // a writing query with rows
				var id int
				must(t, db.QueryRowContext(t.Context(), "INSERT INTO item VALUES (2,'a') RETURNING id").Scan(&id))
				want = 2
			}

			readFails(t, db, bad[d.name])
			if n := count(t, db); n != want {
				t.Error("rows", n)
			}

			open, err := db.QueryContext(t.Context(), "SELECT id FROM item")
			must(t, err)
			defer func() { closeIt(t, open) }()
			timesOut(t, db, "with open rows:")
			must(t, open.Close())
			must(t, open.Err())
			count(t, db)

			app, err := db.BeginTx(t.Context(), nil)
			must(t, err)
			timesOut(t, db, "with an open transaction:")
			must(t, app.Rollback())
			restored(t, tx, d)
		})
	}
}

// readFails checks that the query fails while its rows are read.
func readFails(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	r, err := db.QueryContext(t.Context(), query)
	if err == nil {
		for r.Next() {
		}
		defer func() { ignore(t, r.Close()) }()
		err = r.Err()
	}
	if err == nil {
		t.Fatal("no read error")
	}
}

// timesOut checks that a statement on db waits until its context ends.
func timesOut(t *testing.T, db *sql.DB, what string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, execErr := db.ExecContext(ctx, "SELECT 1"); !errors.Is(execErr, context.DeadlineExceeded) {
		t.Error(what, execErr)
	}
}

func TestGuardConnWithOpenRows(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, insert(t.Context(), db, "1"))
			c, err := db.Conn(t.Context())
			must(t, err)
			r, err := c.QueryContext(t.Context(), "SELECT id FROM item")
			must(t, err)
			defer func() { closeIt(t, r) }()
			_, err = c.ExecContext(t.Context(), "SELECT 1")
			ownError(t, err, "rows are still open")
			_, err = c.BeginTx(t.Context(), nil)
			ownError(t, err, "rows are still open")
			must(t, r.Close())
			must(t, r.Err())
			_, err = c.ExecContext(t.Context(), "SELECT 1")
			must(t, err)
			must(t, c.Close())
			restored(t, tx, d)
		})
	}
}

// A canceled SQLite read keeps the connection usable. Canceled statements that
// close the connection are in escape_integration_test.go.
func TestGuardCanceledRead(t *testing.T) {
	d := sqliteDB(t)
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	var v sql.NullInt64
	err := db.QueryRowContext(ctx, slowRead).Scan(&v)
	if err == nil {
		t.Fatal("the statement was not canceled")
	}
	must(t, insert(t.Context(), db, "2"))
	if n := count(t, db); n != 2 {
		t.Error("rows", n)
	}
	restored(t, tx, d)
}

const slowRead = "WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c WHERE x<30000000) SELECT COUNT(*) FROM c"
