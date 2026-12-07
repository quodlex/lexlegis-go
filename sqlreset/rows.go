//nolint:wrapcheck // database/sql compares driver errors such as io.EOF itself, so the wrapper returns them as they are.
package sqlreset

import (
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
)

// rows wraps driver rows. It is in Tx.open until it closes.
type rows struct {
	t      *Tx
	r      driver.Rows
	guard  string
	failed error // the first read error
	cols   []string
}

var (
	_ driver.RowsNextResultSet              = (*rows)(nil)
	_ driver.RowsColumnTypeScanType         = (*rows)(nil)
	_ driver.RowsColumnTypeDatabaseTypeName = (*rows)(nil)
	_ driver.RowsColumnTypeLength           = (*rows)(nil)
	_ driver.RowsColumnTypeNullable         = (*rows)(nil)
	_ driver.RowsColumnTypePrecisionScale   = (*rows)(nil)
)

// Columns and the column type methods read driver state, so they lock too.
func (r *rows) Columns() []string {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if r.t.usable() == nil {
		r.cols = r.r.Columns()
	}
	return r.cols
}

func (r *rows) Next(dest []driver.Value) error {
	return r.atEnd(r.read(func() error { return r.r.Next(dest) }))
}

func (r *rows) Close() error {
	t := r.t
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.open[r]; !ok {
		return nil
	}
	delete(t.open, r)
	closeErr := r.r.Close()
	if t.lost != nil {
		return t.lost
	}
	err := t.finish(r.guard, errors.Join(r.failed, closeErr))
	// Without a read or close error, err is a failed release of the guard.
	if t.lost != nil || r.failed == nil && closeErr == nil {
		return err
	}
	return closeErr
}

func (r *rows) HasNextResultSet() bool {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	n, ok := r.r.(driver.RowsNextResultSet)
	_, open := r.t.open[r]
	return ok && open && r.t.usable() == nil && n.HasNextResultSet()
}

func (r *rows) NextResultSet() error {
	n, ok := r.r.(driver.RowsNextResultSet)
	if !ok {
		return io.EOF
	}
	return r.read(n.NextResultSet)
}

// The defaults below are what database/sql reports for rows without the method.

func (r *rows) ColumnTypeScanType(i int) reflect.Type {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if c, ok := r.r.(driver.RowsColumnTypeScanType); ok {
		return c.ColumnTypeScanType(i)
	}
	return reflect.TypeFor[any]()
}

func (r *rows) ColumnTypeDatabaseTypeName(i int) string {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if c, ok := r.r.(driver.RowsColumnTypeDatabaseTypeName); ok {
		return c.ColumnTypeDatabaseTypeName(i)
	}
	return ""
}

func (r *rows) ColumnTypeLength(i int) (int64, bool) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if c, ok := r.r.(driver.RowsColumnTypeLength); ok {
		return c.ColumnTypeLength(i)
	}
	return 0, false
}

func (r *rows) ColumnTypeNullable(i int) (nullable, ok bool) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if c, ok := r.r.(driver.RowsColumnTypeNullable); ok {
		return c.ColumnTypeNullable(i)
	}
	return false, false
}

func (r *rows) ColumnTypePrecisionScale(i int) (precision, scale int64, ok bool) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if c, ok := r.r.(driver.RowsColumnTypePrecisionScale); ok {
		return c.ColumnTypePrecisionScale(i)
	}
	return 0, 0, false
}

// read makes one reading call on the driver rows.
func (r *rows) read(call func() error) error {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if err := r.t.usable(); err != nil {
		return err
	}
	err := call()
	if err != nil && err != io.EOF { //nolint:errorlint // database/sql compares io.EOF itself, so the wrapper does too.
		r.failed = err
	}
	return err
}

// atEnd ends the guard at the last row of the last result set. database/sql
// drops the error of Close there, so only this lets Rows.Err report an escape.
func (r *rows) atEnd(err error) error {
	if err != io.EOF || r.HasNextResultSet() { //nolint:errorlint // database/sql compares io.EOF itself, so the wrapper does too.
		return err
	}
	if closeErr := r.Close(); closeErr != nil {
		return closeErr
	}
	return io.EOF
}
