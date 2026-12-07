//nolint:wrapcheck // database/sql compares driver errors such as driver.ErrSkip itself, so the wrapper returns them as they are.
package sqlreset

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
)

// connector hands out wrappers of the one physical connection.
type connector struct {
	t *Tx
	d driver.Driver
}

func (c connector) Driver() driver.Driver { return c.d }

func (c connector) Connect(context.Context) (driver.Conn, error) {
	t := c.t
	if !t.inUse.CompareAndSwap(false, true) {
		return nil, errSecond
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	err := t.usable()
	if err == nil && !t.valid() {
		err = t.escape(driver.ErrBadConn)
	}
	if err != nil {
		t.inUse.Store(false)
		return nil, err
	}
	return &conn{t}, nil
}

// conn is a wrapper of the physical connection. Closing it keeps that one.
type conn struct{ t *Tx }

var (
	_ driver.ConnPrepareContext = (*conn)(nil)
	_ driver.ConnBeginTx        = (*conn)(nil)
	_ driver.QueryerContext     = (*conn)(nil)
	_ driver.ExecerContext      = (*conn)(nil)
	_ driver.SessionResetter    = (*conn)(nil)
	_ driver.Validator          = (*conn)(nil)
	_ driver.Pinger             = (*conn)(nil)
	_ driver.NamedValueChecker  = (*conn)(nil)
	_ driver.StmtExecContext    = (*stmt)(nil)
	_ driver.StmtQueryContext   = (*stmt)(nil)
	_ driver.NamedValueChecker  = (*stmt)(nil)
	_ driver.ColumnConverter    = (*stmt)(nil) //nolint:staticcheck // forwarded
)

func (c *conn) Close() error {
	c.t.inUse.Store(false)
	return nil
}

// ResetSession keeps the outer transaction. Without it and IsValid,
// database/sql closes the connection after a canceled transaction.
func (c *conn) ResetSession(context.Context) error { return nil }

func (c *conn) IsValid() bool {
	c.t.mu.Lock()
	defer c.t.mu.Unlock()
	return c.t.done || c.t.valid()
}

func (c *conn) Ping(ctx context.Context) error {
	t := c.t
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.usable(); err != nil {
		return err
	}
	p, ok := t.raw.(driver.Pinger)
	if !ok {
		return t.checkLost(nil)
	}
	if err := p.Ping(ctx); err != nil {
		return t.checkLost(err)
	}
	return nil
}

func (c *conn) CheckNamedValue(nv *driver.NamedValue) error {
	c.t.mu.Lock()
	defer c.t.mu.Unlock()
	if n, ok := c.t.raw.(driver.NamedValueChecker); ok {
		return n.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

func (c *conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

// BeginTx makes a savepoint. It does not start a transaction of the driver.
func (c *conn) BeginTx(_ context.Context, o driver.TxOptions) (driver.Tx, error) {
	if o.ReadOnly || o.Isolation != 0 {
		return nil, errOpts
	}
	t := c.t
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.usable(); err != nil {
		return nil, err
	}
	if len(t.open) > 0 {
		return nil, errBusy
	}
	// Only a sql.Conn allows this.
	if t.appTx {
		return nil, errTx
	}
	name, err := t.savepoint() //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
	if err != nil {
		return nil, err
	}
	t.appTx = true
	return &appTx{t, name}, nil
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	e, ok := c.t.raw.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	return c.t.exec(func() (driver.Result, error) { return e.ExecContext(ctx, query, args) }) //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q, ok := c.t.raw.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	return c.t.query(func() (driver.Rows, error) { return q.QueryContext(ctx, query, args) }) //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
}

func (c *conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

func (c *conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	t := c.t
	t.mu.Lock()
	defer t.mu.Unlock()
	guard, err := t.guard() //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
	if err != nil {
		return nil, err
	}
	var s driver.Stmt
	if p, ok := t.raw.(driver.ConnPrepareContext); ok {
		s, err = p.PrepareContext(ctx, query)
	} else if err = ctx.Err(); err == nil {
		s, err = t.raw.Prepare(query)
	}
	// A driver can return a typed nil statement with an error, so test err.
	prepared := err == nil
	if err = t.finish(guard, err); err != nil { //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
		if prepared && t.lost == nil {
			err = errors.Join(err, s.Close())
		}
		return nil, err
	}
	return &stmt{t, s}, nil
}

// exec runs a statement without rows inside a guard.
func (t *Tx) exec(run func() (driver.Result, error)) (driver.Result, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	guard, err := t.guard()
	if err != nil {
		return nil, err
	}
	res, err := run()
	if err = t.finish(guard, err); err != nil {
		return nil, err
	}
	return res, nil
}

// query runs a statement with rows. Its guard ends when the rows close.
func (t *Tx) query(run func() (driver.Rows, error)) (driver.Rows, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	guard, err := t.guard()
	if err != nil {
		return nil, err
	}
	r, err := run()
	if err != nil {
		return nil, t.finish(guard, err)
	}
	w := &rows{t: t, r: r, guard: guard}
	t.open[w] = struct{}{}
	return wrapRows(w), nil
}

// appTx is a transaction of the application: a savepoint.
type appTx struct {
	t    *Tx
	name string
}

func (a *appTx) Commit() error   { return a.end("commit", a.t.release) }
func (a *appTx) Rollback() error { return a.end("rollback", a.t.undo) }

func (a *appTx) end(op string, end func(string) error) error {
	t := a.t
	t.mu.Lock()
	defer t.mu.Unlock()
	t.appTx = false
	if err := t.usable(); err != nil {
		return err
	}
	err := end(a.name)
	if err == nil {
		return nil
	}
	// A commit can fail after a failed statement (PostgreSQL). Return to the
	// savepoint, and escape only if that fails too.
	if undoErr := t.undo(a.name); undoErr != nil {
		return errors.Join(err, t.escape(undoErr))
	}
	return fmt.Errorf("sqlreset: %s: %w", op, err)
}

type stmt struct {
	t *Tx
	s driver.Stmt
}

func (s *stmt) Close() error {
	s.t.mu.Lock()
	defer s.t.mu.Unlock()
	if s.t.usable() != nil {
		return nil // never reach the database again
	}
	return s.s.Close()
}

func (s *stmt) NumInput() int {
	s.t.mu.Lock()
	defer s.t.mu.Unlock()
	return s.s.NumInput()
}

// CheckNamedValue makes the choice that database/sql makes: the checker of the
// statement, else the one of the connection.
func (s *stmt) CheckNamedValue(nv *driver.NamedValue) error {
	s.t.mu.Lock()
	defer s.t.mu.Unlock()
	if n, ok := s.s.(driver.NamedValueChecker); ok {
		return n.CheckNamedValue(nv)
	}
	if n, ok := s.t.raw.(driver.NamedValueChecker); ok {
		return n.CheckNamedValue(nv)
	}
	return driver.ErrSkip
}

func (s *stmt) ColumnConverter(i int) driver.ValueConverter {
	s.t.mu.Lock()
	defer s.t.mu.Unlock()
	if c, ok := s.s.(driver.ColumnConverter); ok { //nolint:staticcheck // forwarded
		return c.ColumnConverter(i)
	}
	return driver.DefaultParameterConverter
}

func (s *stmt) Exec(v []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), named(v))
}

func (s *stmt) Query(v []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), named(v))
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	return s.t.exec(func() (driver.Result, error) { //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
		if e, ok := s.s.(driver.StmtExecContext); ok {
			return e.ExecContext(ctx, args)
		}
		v, err := values(ctx, args)
		if err != nil {
			return nil, err
		}
		return s.s.Exec(v) //nolint:staticcheck // the driver has no other form
	})
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	return s.t.query(func() (driver.Rows, error) { //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
		if q, ok := s.s.(driver.StmtQueryContext); ok {
			return q.QueryContext(ctx, args)
		}
		v, err := values(ctx, args)
		if err != nil {
			return nil, err
		}
		return s.s.Query(v) //nolint:staticcheck // the driver has no other form
	})
}

func named(v []driver.Value) []driver.NamedValue {
	n := make([]driver.NamedValue, len(v))
	for i := range v {
		n[i] = driver.NamedValue{Ordinal: i + 1, Value: v[i]}
	}
	return n
}

// values does for a statement without context methods what database/sql does.
func values(ctx context.Context, args []driver.NamedValue) ([]driver.Value, error) {
	v := make([]driver.Value, len(args))
	for i, a := range args {
		if a.Name != "" {
			return nil, errNamed
		}
		v[i] = a.Value
	}
	return v, ctx.Err()
}
