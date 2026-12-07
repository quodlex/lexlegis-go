//go:build go1.27

//nolint:wrapcheck // the shim passes driver errors through unchanged, as a transparent wrapper must.
package dbtest_test

import (
	"database/sql"
	"database/sql/driver"
	"slices"
	"sync/atomic"
	"testing"

	"modernc.org/sqlite"
)

// DB-6, column scanner. No tested driver has one, so the shim adds it to SQLite.

// The shim counts its calls in these variables, and the test reads them. The
// registered driver cannot hold them, because database/sql registers it once.
var nextRows, scans atomic.Int64 //nolint:gochecknoglobals // see the comment above.

type scanDriver struct{ sqlite.Driver }

func (d *scanDriver) Open(name string) (driver.Conn, error) {
	c, err := d.Driver.Open(name)
	if err != nil {
		return nil, err
	}
	return scanConn{c}, nil
}

type scanConn struct{ driver.Conn }

func (c scanConn) Prepare(q string) (driver.Stmt, error) {
	s, err := c.Conn.Prepare(q)
	if err != nil {
		return nil, err
	}
	return scanStmt{s}, nil
}

type scanStmt struct{ driver.Stmt }

func (s scanStmt) Query(a []driver.Value) (driver.Rows, error) {
	r, err := s.Stmt.Query(a) //nolint:staticcheck // base interface
	if err != nil {
		return nil, err
	}
	return &scanned{Rows: r}, nil
}

type scanned struct {
	driver.Rows

	row []driver.Value
}

func (r *scanned) NextRow() error {
	nextRows.Add(1)
	r.row = make([]driver.Value, len(r.Columns()))
	return r.Next(r.row)
}

func (r *scanned) ScanColumn(c driver.ScanContext, i int, dest any) error {
	scans.Add(1)
	return sql.ConvertAssign(c, dest, r.row[i])
}

func TestDriverColumnScanner(t *testing.T) {
	if !slices.Contains(sql.Drivers(), "scanner") {
		sql.Register("scanner", &scanDriver{})
	}
	d := sqliteDB(t)
	d.driver = "scanner"
	tx, db := start(t, d)
	must(t, insert(t.Context(), db, "1"))
	nextRows.Store(0)
	scans.Store(0)
	var id int
	var name string
	must(t, db.QueryRowContext(t.Context(), "SELECT id, name FROM item").Scan(&id, &name))
	if id != 1 || name != "a" || nextRows.Load() != 1 || scans.Load() != 2 {
		t.Error(id, name, nextRows.Load(), scans.Load())
	}
	// All rows: the guard ends at the last row.
	r, err := db.QueryContext(t.Context(), "SELECT id FROM item")
	must(t, err)
	defer func() { closeIt(t, r) }()
	for r.Next() {
	}
	must(t, r.Err())
	must(t, insert(t.Context(), db, "2"))
	restored(t, tx, d)
}
