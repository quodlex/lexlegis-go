package dbtest_test

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
)

// DB-6. The column scanner is in driver_go127_integration_test.go.

type ids []int32

func columnTypes(t *testing.T, db *sql.DB) string {
	t.Helper()
	r, err := db.QueryContext(t.Context(), "SELECT id, name FROM item WHERE 1=0")
	must(t, err)
	defer func() { closeIt(t, r) }()
	columns, err := r.ColumnTypes()
	must(t, err)
	must(t, r.Err())
	var s strings.Builder
	for _, c := range columns {
		length, lengthOK := c.Length()
		nullable, nullableOK := c.Nullable()
		precision, scale, decimalOK := c.DecimalSize()
		fmt.Fprint(&s, c.Name(), c.DatabaseTypeName(), c.ScanType(), length, lengthOK, nullable, nullableOK, precision, scale, decimalOK, "; ")
	}
	return s.String()
}

func TestDriverColumnTypes(t *testing.T) {
	for _, d := range databases(t) {
		t.Run(d.name, func(t *testing.T) {
			newTables(t, d)
			native, err := sql.Open(d.driver, d.dsn)
			must(t, err)
			defer closeIt(t, native)
			want := columnTypes(t, native)
			tx, db := begin(t, d)
			if got := columnTypes(t, db); got != want {
				t.Errorf("%s, want %s", got, want)
			}
			restored(t, tx, d)
		})
	}
}

// pgx checks argument types on the connection only.
func TestDriverArgumentTypes(t *testing.T) {
	d := postgres()
	tx, db := start(t, d)
	var n int
	must(t, db.QueryRowContext(t.Context(), "SELECT cardinality($1::int[])", ids{1, 2}).Scan(&n))
	s, err := db.PrepareContext(t.Context(), "SELECT cardinality($1::int[])")
	must(t, err)
	defer func() { closeIt(t, s) }()
	must(t, s.QueryRowContext(t.Context(), []int32{1, 2, 3}).Scan(&n))
	if n != 3 {
		t.Error(n)
	}
	must(t, s.QueryRowContext(t.Context(), ids{1}).Scan(&n))
	restored(t, tx, d)
}

func TestDriverNextResultSet(t *testing.T) {
	d := mysqlDB()
	config, err := mysql.ParseDSN(d.dsn)
	must(t, err)
	config.MultiStatements = true
	d.dsn = config.FormatDSN()
	tx, db := start(t, d)
	r, err := db.QueryContext(t.Context(), "SELECT 1; SELECT 2")
	must(t, err)
	defer func() { closeIt(t, r) }()
	var got []int
	for more := true; more; more = r.NextResultSet() {
		for r.Next() {
			var v int
			must(t, r.Scan(&v))
			got = append(got, v)
		}
	}
	must(t, r.Err())
	must(t, r.Close())
	if !slices.Equal(got, []int{1, 2}) {
		t.Error(got)
	}
	restored(t, tx, d)
}

// A driver with only the base interfaces.
func TestDriverWithoutOptionalFeatures(t *testing.T) {
	d := sqliteDB(t)
	d.driver = "bare"
	tx, db := start(t, d)
	_, err := db.ExecContext(t.Context(), "INSERT INTO item VALUES (?,?)", 1, "a")
	must(t, err)
	var name string
	must(t, db.QueryRowContext(t.Context(), "SELECT name FROM item WHERE id=?", 1).Scan(&name))
	s, err := db.PrepareContext(t.Context(), "SELECT name FROM item")
	must(t, err)
	defer func() { closeIt(t, s) }()
	must(t, s.QueryRowContext(t.Context()).Scan(&name))
	must(t, s.Close())
	if _, execErr := db.ExecContext(t.Context(), dup); execErr == nil {
		t.Error("no duplicate key error")
	}
	app, err := db.BeginTx(t.Context(), nil)
	must(t, err)
	must(t, app.Commit())
	if got := columnTypes(t, db); got == "" {
		t.Error("no column types")
	}
	if n := count(t, db); n != 1 {
		t.Error(n)
	}
	restored(t, tx, d)
}
