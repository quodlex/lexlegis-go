package dbtest_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// DB-9.

func TestContextPrepared(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			canceled, cancel := context.WithCancel(t.Context())
			cancel()
			tx, db := start(t, d)
			s, err := db.PrepareContext(t.Context(), "SELECT 1")
			must(t, err)
			defer func() { closeIt(t, s) }()
			_, execErr := s.ExecContext(canceled)
			_, queryErr := s.QueryContext(canceled) //nolint:rowserrcheck,sqlclosecheck // the context is canceled, so there are no rows.
			if !errors.Is(execErr, context.Canceled) || !errors.Is(queryErr, context.Canceled) {
				t.Error(execErr, queryErr)
			}
			must(t, insert(t.Context(), db, "1"))
			restored(t, tx, d)
		})
	}
}

// The driver gets the context of a running prepared statement.
func TestContextPreparedWhileRunning(t *testing.T) {
	for d, query := range map[database]string{postgres(): "SELECT pg_sleep(20)", sqliteDB(t): slowRead} {
		_, db := start(t, d)
		s, err := db.PrepareContext(t.Context(), query)
		must(t, err)
		defer func() { closeIt(t, s) }()
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		began := time.Now()
		var v any
		err = s.QueryRowContext(ctx).Scan(&v)
		cancel()
		if err == nil || time.Since(began) > 10*time.Second {
			t.Error(d.name, err, time.Since(began))
		}
	}
}

func TestContextNamedArgument(t *testing.T) {
	d := sqliteDB(t)
	tx, db := start(t, d)
	var v int
	must(t, db.QueryRowContext(t.Context(), "SELECT :a", sql.Named("a", 3)).Scan(&v))
	s, err := db.PrepareContext(t.Context(), "SELECT :a")
	must(t, err)
	defer func() { closeIt(t, s) }()
	must(t, s.QueryRowContext(t.Context(), sql.Named("a", 4)).Scan(&v))
	if v != 4 {
		t.Error(v)
	}
	restored(t, tx, d)
}

// The error comes from the adapter, not from database/sql.
func TestContextIsolationLevel(t *testing.T) {
	d := sqliteDB(t)
	d.driver = "bare"
	tx, db := start(t, d)
	_, err := db.BeginTx(t.Context(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	ownError(t, err, "not supported")
	restored(t, tx, d)
}

// A lost connection is in escape_integration_test.go.
func TestContextPing(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			tx, db := start(t, d)
			must(t, db.PingContext(t.Context()))
			restored(t, tx, d)
		})
	}
	d := sqliteDB(t)
	d.driver = "nopinger"
	tx, db := start(t, d)
	must(t, db.PingContext(t.Context()))
	must(t, insert(t.Context(), db, "1"))
	restored(t, tx, d)
}

func TestContextWithoutOptionalInterfaces(t *testing.T) {
	d := sqliteDB(t)
	d.driver = "bare"
	tx, db := start(t, d)
	must(t, db.PingContext(t.Context()))
	_, err := db.ExecContext(t.Context(), "INSERT INTO item VALUES (?,?)", 1, "a")
	must(t, err)
	_, err = db.ExecContext(t.Context(), "SELECT ?", sql.Named("a", 1))
	if err == nil {
		t.Error("named argument on a driver without it")
	}
	if n := count(t, db); n != 1 {
		t.Error(n)
	}
	restored(t, tx, d)
}

// With arguments and interpolateParams=false, the MySQL driver skips the direct
// call, and database/sql prepares the statement.
func TestContextSkippedDirectCall(t *testing.T) {
	d := mysqlDB()
	tx, db := start(t, d)
	const query = "INSERT INTO item VALUES (?,?)"
	_, err := db.ExecContext(t.Context(), query, 1, "a")
	must(t, err)
	if _, err := db.ExecContext(t.Context(), query, 1, "a"); !driverError(err) {
		t.Error(err)
	}
	var n int
	must(t, db.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM item WHERE id=?", 1).Scan(&n))
	if n != 1 {
		t.Error("ran", n, "times")
	}
	restored(t, tx, d)
}
