//nolint:wrapcheck // the shim passes driver errors through unchanged, as a transparent wrapper must.
package dbtest_test

// The shim wraps a real driver, and every statement still reaches a real
// database. It only hides optional interfaces, makes the close of rows fail or ends a
// context during Open.
// The column scanner is in driver_go127_integration_test.go.

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"modernc.org/sqlite"
)

func TestMain(m *testing.M) {
	sql.Register("bare", bare{&sqlite.Driver{}})
	sql.Register("lateopen", lateOpen{&sqlite.Driver{}})
	sql.Register("nopinger", noPinger{&sqlite.Driver{}})
	sql.Register("badclose", badClose{stdlib.GetDefaultDriver()})
	sql.Register("quietclose", quietClose{badClose{stdlib.GetDefaultDriver()}})
	m.Run()
}

// lateOpen has no DriverContext. Its context ends while Open runs.
type lateOpen struct{ d driver.Driver }

// duringOpen is the hook that a test sets. database/sql registers a driver by name
// once for the process, so the registered driver reads the hook from here.
var duringOpen = func() {} //nolint:gochecknoglobals // see the comment above.

func (l lateOpen) Open(name string) (driver.Conn, error) {
	duringOpen()
	return l.d.Open(name)
}

// bare exposes only the base interfaces.
type bare struct{ d driver.Driver }

func (b bare) Open(name string) (driver.Conn, error) {
	c, err := b.d.Open(name)
	if err != nil {
		return nil, err
	}
	return bareConn{c}, nil
}

type bareConn struct{ c driver.Conn }

func (c bareConn) Close() error              { return c.c.Close() }
func (c bareConn) Begin() (driver.Tx, error) { return c.c.Begin() } //nolint:staticcheck // base interface
func (c bareConn) Prepare(q string) (driver.Stmt, error) {
	s, err := c.c.Prepare(q)
	if err != nil {
		return nil, err
	}
	return bareStmt{s}, nil
}

type bareStmt struct{ s driver.Stmt }

func (s bareStmt) Close() error  { return s.s.Close() }
func (s bareStmt) NumInput() int { return s.s.NumInput() }
func (s bareStmt) Exec(a []driver.Value) (driver.Result, error) {
	return s.s.Exec(a) //nolint:staticcheck // base interface
}
func (s bareStmt) Query(a []driver.Value) (driver.Rows, error) {
	r, err := s.s.Query(a) //nolint:staticcheck // base interface
	if err != nil {
		return nil, err
	}
	return struct{ driver.Rows }{r}, nil
}

// noPinger hides Pinger and nothing that a ping needs.
type noPinger struct{ d driver.Driver }

func (n noPinger) Open(name string) (driver.Conn, error) {
	c, err := n.d.Open(name)
	if err != nil {
		return nil, err
	}
	return struct{ driver.Conn }{c}, nil
}

// badClose makes the close of rows fail and leaves the real rows open.
type badClose struct{ d driver.Driver }

func (b badClose) Open(name string) (driver.Conn, error) {
	c, err := b.d.Open(name)
	if err != nil {
		return nil, err
	}
	conn, ok := c.(*stdlib.Conn)
	if !ok {
		return nil, fmt.Errorf("shim: %T is not a *stdlib.Conn", c)
	}
	return badConn{conn}, nil
}

type badConn struct{ *stdlib.Conn }

func (c badConn) QueryContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	r, err := c.Conn.QueryContext(ctx, q, a)
	if err != nil {
		return nil, err
	}
	return badRows{r}, nil
}

type badRows struct{ driver.Rows }

func (badRows) Close() error { return errors.New("shim: close failed") }

// quietClose closes the real rows and drops their error.
type quietClose struct{ badClose }

func (q quietClose) Open(name string) (driver.Conn, error) {
	c, err := q.d.Open(name)
	if err != nil {
		return nil, err
	}
	conn, ok := c.(*stdlib.Conn)
	if !ok {
		return nil, fmt.Errorf("shim: %T is not a *stdlib.Conn", c)
	}
	return quietConn{conn}, nil
}

type quietConn struct{ *stdlib.Conn }

func (c quietConn) QueryContext(ctx context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	r, err := c.Conn.QueryContext(ctx, q, a)
	if err != nil {
		return nil, err
	}
	return quietRows{r}, nil
}

type quietRows struct{ driver.Rows }

func (r quietRows) Close() error {
	_ = r.Rows.Close() //nolint:errcheck // the shim drops the error on purpose.
	return nil
}
