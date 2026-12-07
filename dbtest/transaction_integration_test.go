package dbtest_test

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// DB-3.

func TestTransactionCommitAndRollback(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			for _, id := range []string{"1", "2", "3"} { // several in sequence
				app, err := db.BeginTx(t.Context(), nil)
				must(t, err)
				must(t, insert(t.Context(), app, id))
				must(t, app.Commit())
			}
			app, err := db.BeginTx(t.Context(), nil)
			must(t, err)
			must(t, insert(t.Context(), app, "4"))
			must(t, app.Rollback())
			if n := count(t, db); n != 3 {
				t.Error("rows", n)
			}
			if n := outside(t, d, "item"); n != 0 {
				t.Error("a commit reached the database:", n)
			}
			restored(t, tx, d)
		})
	}
}

func TestTransactionCanceled(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, insert(t.Context(), db, "1"))
			ctx, cancel := context.WithCancel(t.Context())
			app, err := db.BeginTx(ctx, nil)
			must(t, err)
			must(t, insert(t.Context(), app, "2"))
			cancel()
			time.Sleep(100 * time.Millisecond)
			if n := count(t, db); n != 1 {
				t.Error("rows", n)
			}
			must(t, insert(t.Context(), db, "3"))
			restored(t, tx, d)
		})
	}
}

// A failed statement inside an application transaction, then a rollback or, on
// PostgreSQL, a commit.
func TestTransactionFailedStatement(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, insert(t.Context(), db, "1"))
			app, err := db.BeginTx(t.Context(), nil)
			must(t, err)
			if insert(t.Context(), app, "1") == nil {
				t.Fatal("no duplicate key error")
			}
			must(t, app.Rollback())
			must(t, insert(t.Context(), db, "2"))

			if d.name == "postgres" {
				app, err = db.BeginTx(t.Context(), nil)
				must(t, err)
				must(t, insert(t.Context(), app, "3"))
				if insert(t.Context(), app, "3") == nil {
					t.Fatal("no duplicate key error")
				}
				ownError(t, app.Commit(), "sqlreset: commit: ")
			}
			must(t, insert(t.Context(), db, "4"))
			if n := count(t, db); n != 3 {
				t.Error("rows", n)
			}
			restored(t, tx, d)
		})
	}
}

func TestTransactionOptions(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			for _, o := range []sql.TxOptions{{ReadOnly: true}, {Isolation: sql.LevelSerializable}} {
				_, err := db.BeginTx(t.Context(), &o)
				ownError(t, err, "not supported")
			}
			must(t, insert(t.Context(), db, "1"))
			restored(t, tx, d)
		})
	}
}

// database/sql allows two transactions on one sql.Conn. Their savepoints would
// nest, and ending the first one would look like an escape.
func TestTransactionSecondOnConn(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			c, err := db.Conn(t.Context())
			must(t, err)
			app, err := c.BeginTx(t.Context(), nil)
			must(t, err)
			_, err = c.BeginTx(t.Context(), nil)
			ownError(t, err, "already open")
			must(t, insert(t.Context(), app, "1"))
			must(t, app.Commit())
			must(t, c.Close())
			restored(t, tx, d)
		})
	}
}

// A driver that drops the error of Close: only the release of the guard shows
// that the statement failed and was undone.
func TestTransactionGuardReleaseOfRows(t *testing.T) {
	d := postgres()
	d.driver = "quietclose"
	tx, db := start(t, d)
	var n int
	err := db.QueryRowContext(t.Context(), "SELECT 1/(2-g) FROM generate_series(1,3) g").Scan(&n)
	ownError(t, err, "release guard")
	must(t, insert(t.Context(), db, "1"))
	restored(t, tx, d)
}
