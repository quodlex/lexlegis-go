package dbtest_test

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// DB-1

func TestRollbackRows(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			newTables(t, d)
			plain(t, d, "INSERT INTO item VALUES (1,'before')")
			tx, db := begin(t, d)
			if tx.DB() != db {
				t.Error("DB gave another handle")
			}
			must(t, insert(t.Context(), db, "2"))
			_, err := db.ExecContext(t.Context(), "UPDATE item SET name='changed' WHERE id=1")
			must(t, err)
			_, err = db.ExecContext(t.Context(), "DELETE FROM item WHERE id=1")
			must(t, err)
			if n := count(t, db); n != 1 {
				t.Error("later step sees", n)
			}
			must(t, tx.Rollback())
			if n := outside(t, d, "item WHERE id=1 AND name='before'"); n != 1 {
				t.Error("row not restored")
			}
			if n := outside(t, d, "item"); n != 1 {
				t.Error("rows", n)
			}
		})
	}
}

// The laws check in Given that no earlier run left a row.
func TestRollbackAfterEachOutcome(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			newTables(t, d)
			records := runLaws(t, "sqlreset", "LAW_DRIVER="+d.driver, "LAW_DSN="+d.dsn, "LAW_SET=rollback")
			for law, want := range map[string][2]string{
				"pass":     {report.Passed, ""},
				"rejected": {report.Passed, ""},
				"check":    {report.Failed, "check"},
				"error":    {report.Failed, "error"},
				"panic":    {report.Failed, "error"},
			} {
				got := records[law]
				if got.State != want[0] || got.Reason != want[1] {
					t.Errorf("%s: %q %q %q %q", law, got.State, got.Reason, got.Message, got.Cause)
				}
			}
			if n := outside(t, d, "item"); n != 0 {
				t.Error("rows remain:", n)
			}
		})
	}
}

// Search, repeat, shrink and replay runs see no earlier row.
func TestRollbackShrinkAndReplay(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			newTables(t, d)
			run := func() report.Record {
				return runLaws(t, "sqlreset", "LAW_DRIVER="+d.driver, "LAW_DSN="+d.dsn, "LAW_SET=shrink")["shrink"]
			}
			first, replay := run(), run()
			// Search, repeat and at least one candidate.
			if first.State != report.Failed || first.Reason != "check" || first.Message != "3 rows" ||
				len(first.Steps) != 3 || first.Runs < 3 {
				t.Errorf("%+v", first)
			}
			if !reflect.DeepEqual(first, replay) {
				t.Errorf("the replay differs: %+v", replay)
			}
			if n := outside(t, d, "item"); n != 0 {
				t.Error("rows remain:", n)
			}
		})
	}
}

func TestRollbackPoolSettings(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, insert(t.Context(), db, "1"))
			db.SetMaxIdleConns(0)
			must(t, insert(t.Context(), db, "2"))
			db.SetMaxIdleConns(2)
			db.SetConnMaxLifetime(time.Nanosecond)
			time.Sleep(time.Millisecond)
			must(t, insert(t.Context(), db, "3"))
			db.SetConnMaxLifetime(0)
			db.SetConnMaxIdleTime(time.Nanosecond)
			time.Sleep(time.Millisecond)
			if n := count(t, db); n != 3 {
				t.Error("earlier writes not visible:", n)
			}
			db.SetConnMaxIdleTime(0)

			db.SetMaxOpenConns(2)
			held, err := db.Conn(t.Context())
			must(t, err)
			_, err = db.ExecContext(t.Context(), "SELECT 1")
			ownError(t, err, "in use")
			must(t, held.Close())
			must(t, insert(t.Context(), db, "4"))
			restored(t, tx, d)
		})
	}
}

// A running statement holds the lock of the adapter. A second use must not wait.
func TestRollbackSecondUseDoesNotWait(t *testing.T) {
	d := postgres()
	tx, db := start(t, d)
	db.SetMaxOpenConns(2)
	done := make(chan error)
	go func() { _, err := db.ExecContext(t.Context(), "SELECT pg_sleep(2)"); done <- err }()
	time.Sleep(300 * time.Millisecond)
	began := time.Now()
	_, err := db.ExecContext(t.Context(), "SELECT 1")
	ownError(t, err, "in use")
	if time.Since(began) > time.Second {
		t.Error("waited")
	}
	must(t, <-done)
	restored(t, tx, d)
}

func TestRollbackClosedHandle(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, insert(t.Context(), db, "1"))
			must(t, db.Close())
			if err := insert(t.Context(), db, "2"); err == nil || err.Error() != "sql: database is closed" {
				t.Error(err)
			}
			if tx.DB() != db {
				t.Error("DB gave another handle")
			}
			restored(t, tx, d)
		})
	}
}

func TestRollbackTwoDatabases(t *testing.T) {
	one, two := postgres(), sqliteDB(t)
	first, firstDB := start(t, one)
	second, secondDB := start(t, two)
	must(t, insert(t.Context(), secondDB, "1"))
	killPostgres(t, one, firstDB)
	err := errors.Join(first.Rollback(), second.Rollback())
	ownError(t, err, "rows can remain")
	if n := outside(t, two, "item"); n != 0 {
		t.Error("the other rollback did not happen")
	}
}

// killPostgres ends the server connection of db.
func killPostgres(t *testing.T, d database, db *sql.DB) {
	t.Helper()
	var id int
	must(t, db.QueryRowContext(t.Context(), "SELECT pg_backend_pid()").Scan(&id))
	other, err := sql.Open(d.driver, d.dsn)
	must(t, err)
	defer closeIt(t, other)
	_, err = other.ExecContext(t.Context(), "SELECT pg_terminate_backend($1, 5000)", id)
	must(t, err)
}
