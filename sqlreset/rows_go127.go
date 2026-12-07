//go:build go1.27

//nolint:wrapcheck // database/sql compares driver errors such as io.EOF itself, so the wrapper returns them as they are.
package sqlreset

import "database/sql/driver"

// scanRows exists only for driver rows with a column scanner, because the
// interface changes how database/sql reads rows.
type scanRows struct {
	*rows

	s driver.RowsColumnScanner
}

func (r scanRows) NextRow() error { return r.atEnd(r.read(r.s.NextRow)) }

func (r scanRows) ScanColumn(c driver.ScanContext, i int, dest any) error {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	if err := r.t.usable(); err != nil {
		return err
	}
	return r.s.ScanColumn(c, i, dest)
}

func wrapRows(r *rows) driver.Rows {
	if s, ok := r.r.(driver.RowsColumnScanner); ok {
		return scanRows{r, s}
	}
	return r
}
