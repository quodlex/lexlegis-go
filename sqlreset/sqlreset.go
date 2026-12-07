// Package sqlreset rolls back what one run of a law writes through database/sql.
//
// Call Begin in BeforeRun and Rollback in AfterRun, and give the handle of DB to
// the application. A transaction of the application becomes a savepoint, so
// nothing is committed. Use a disposable database, never a production one.
//
// A Tx is not for concurrent use by several runs. It owns one connection.
package sqlreset

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	outerSavepoint = "lexlegis_outer"
	controlTimeout = 10 * time.Second
)

var (
	errEscape = errors.New("sqlreset: the outer transaction ended or was lost; rows can remain")
	errDone   = errors.New("sqlreset: the handle was used after Rollback")
	errSecond = errors.New("sqlreset: the one connection is in use")
	errBusy   = errors.New("sqlreset: rows are still open on this connection")
	errTx     = errors.New("sqlreset: begin: a transaction is already open on this connection")
	errOpts   = errors.New("sqlreset: begin: isolation levels and read-only transactions are not supported")
	errNamed  = errors.New("sqlreset: the driver does not support named parameters")
)

// Tx is one outer transaction on one physical connection.
type Tx struct {
	raw   driver.Conn
	outer driver.Tx
	owner io.Closer // the driver connector, if it must be closed
	lost  error     // set once the run escaped
	db    *sql.DB
	open  map[*rows]struct{}
	names int
	mu    sync.Mutex  // held for each call into the driver connection, statements and rows
	inUse atomic.Bool // a wrapper connection is open; not under mu, so a second use never waits
	done  bool
	appTx bool
}

// Begin opens one connection and starts a transaction on it. The driver must be
// registered, as for sql.Open. ctx limits only Begin.
func Begin(ctx context.Context, driverName, dsn string) (*Tx, error) {
	t, err := begin(ctx, driverName, dsn)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil && !errors.Is(err, ctxErr) {
			err = errors.Join(ctxErr, err)
		}
		return nil, fmt.Errorf("sqlreset: begin: %w", err)
	}
	return t, nil
}

func begin(ctx context.Context, driverName, dsn string) (_ *Tx, err error) {
	// database/sql has no other way to get a registered driver by name.
	probe, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	d := probe.Driver()
	if err = probe.Close(); err != nil {
		return nil, fmt.Errorf("close the probe: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return nil, fmt.Errorf("context: %w", err)
	}

	t := &Tx{open: map[*rows]struct{}{}}
	defer func() {
		if err != nil {
			err = errors.Join(err, t.close())
		}
	}()
	// A driver can return a typed nil connection with an error, so t.raw is set
	// only on success.
	var raw driver.Conn
	if dc, ok := d.(driver.DriverContext); ok {
		var c driver.Connector
		if c, err = dc.OpenConnector(dsn); err != nil {
			return nil, fmt.Errorf("open the connector: %w", err)
		}
		if owner, ok := c.(io.Closer); ok {
			t.owner = owner
		}
		if raw, err = c.Connect(ctx); err != nil {
			return nil, fmt.Errorf("connect: %w", err)
		}
	} else if raw, err = d.Open(dsn); err != nil {
		return nil, fmt.Errorf("open the connection: %w", err)
	}
	t.raw = raw
	if err = ctx.Err(); err != nil {
		return nil, fmt.Errorf("context: %w", err)
	}

	if b, ok := t.raw.(driver.ConnBeginTx); ok {
		// A driver can keep this context for the final rollback (pgx does), so
		// it must outlive ctx. ctx cancels it only while the transaction starts.
		txCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		stop := context.AfterFunc(ctx, cancel)
		t.outer, err = b.BeginTx(txCtx, driver.TxOptions{})
		stop()
	} else {
		t.outer, err = t.raw.Begin() //nolint:staticcheck // the only form that a driver without ConnBeginTx has
	}
	if err != nil {
		return nil, fmt.Errorf("begin the transaction: %w", err)
	}
	if err = ctx.Err(); err != nil {
		return nil, fmt.Errorf("context: %w", err)
	}
	if err = t.control("SAVEPOINT " + outerSavepoint); err != nil { //nolint:contextcheck // control ignores the application context on purpose: a canceled statement is not an escape.
		return nil, err
	}
	t.db = sql.OpenDB(connector{t, d})
	t.db.SetMaxOpenConns(1)
	return t, nil
}

// DB returns the handle of the run. It is the same handle on each call.
func (t *Tx) DB() *sql.DB { return t.db }

// Rollback undoes the run and closes the connection. It closes open rows and
// does not wait for them. An error means that rows can remain. It does nothing
// on a nil Tx and on a second call.
func (t *Tx) Rollback() error {
	if t == nil {
		return nil
	}
	first, err := t.rollback()
	if first {
		// Outside mu: Close calls back into the wrapper connection.
		err = errors.Join(err, t.db.Close())
	}
	return err
}

func (t *Tx) rollback() (first bool, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done {
		return false, nil
	}
	t.done = true
	var rowsErr error
	for r := range t.open {
		rowsErr = errors.Join(rowsErr, r.r.Close())
	}
	t.open = nil

	var spErr error
	if t.lost == nil {
		spErr = t.control("ROLLBACK TO SAVEPOINT " + outerSavepoint)
	}
	txErr := t.outer.Rollback()
	switch {
	case t.lost != nil:
		err = t.lost
	case (spErr != nil || txErr != nil) && rowsErr != nil:
		err = fmt.Errorf("sqlreset: rollback: connection still busy: %w", errors.Join(rowsErr, spErr, txErr))
	case spErr != nil:
		err = fmt.Errorf("sqlreset: rollback: %w: %w", errEscape, errors.Join(spErr, txErr))
	case txErr != nil:
		err = fmt.Errorf("sqlreset: rollback: %w", txErr)
	}
	// After a good rollback a failed close loses nothing.
	if closeErr := t.close(); closeErr != nil && err != nil {
		err = errors.Join(err, closeErr)
	}
	return true, err
}

// close closes the physical connection and its connector.
func (t *Tx) close() error {
	var err error
	if t.raw != nil {
		err = t.raw.Close()
	}
	if t.owner != nil {
		err = errors.Join(err, t.owner.Close())
	}
	return err
}

// The methods below need mu, or a Tx that no other goroutine has yet.

// control runs a statement of the adapter. It never uses the context of an
// application statement, so a canceled statement is not seen as an escape.
func (t *Tx) control(query string) error {
	ctx, cancel := context.WithTimeout(context.Background(), controlTimeout)
	defer cancel()
	if e, ok := t.raw.(driver.ExecerContext); ok {
		if _, err := e.ExecContext(ctx, query, nil); !errors.Is(err, driver.ErrSkip) {
			if err != nil {
				return fmt.Errorf("exec: %w", err)
			}
			return nil
		}
	}
	s, err := t.raw.Prepare(query)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	_, err = s.Exec(nil) //nolint:staticcheck // the only form every driver has
	return errors.Join(err, s.Close())
}

func (t *Tx) usable() error {
	if t.done {
		return errDone
	}
	return t.lost
}

func (t *Tx) valid() bool {
	v, ok := t.raw.(driver.Validator)
	return !ok || v.IsValid()
}

// escape marks the run as escaped. Each later call fails.
func (t *Tx) escape(cause error) error {
	if t.lost == nil {
		t.lost = fmt.Errorf("%w: %w", errEscape, cause)
	}
	return t.lost
}

// checkLost marks the run as escaped if err shows a lost connection.
func (t *Tx) checkLost(err error) error {
	if errors.Is(err, driver.ErrBadConn) || !t.valid() {
		return errors.Join(err, t.escape(driver.ErrBadConn))
	}
	return err
}

func (t *Tx) nextName() string {
	t.names++
	return "lexlegis_" + strconv.Itoa(t.names)
}

func (t *Tx) savepoint() (string, error) {
	name := t.nextName()
	if err := t.control("SAVEPOINT " + name); err != nil {
		return "", t.escape(err)
	}
	return name, nil
}

func (t *Tx) release(name string) error { return t.control("RELEASE SAVEPOINT " + name) }

// undo returns to a savepoint and removes it.
func (t *Tx) undo(name string) error {
	if err := t.control("ROLLBACK TO SAVEPOINT " + name); err != nil {
		return err
	}
	return t.release(name)
}

// guard puts a savepoint before one statement. Inside an application
// transaction there is none, and the name is "".
func (t *Tx) guard() (string, error) {
	if err := t.usable(); err != nil {
		return "", err
	}
	if t.appTx {
		return "", nil
	}
	if len(t.open) > 0 {
		return "", errBusy
	}
	return t.savepoint()
}

// finish ends the guard of a statement that returned err. The driver error stays
// in the chain of the result.
func (t *Tx) finish(guard string, err error) error {
	if guard == "" {
		if err == nil && t.valid() {
			return nil
		}
		return t.checkLost(err)
	}
	var guardErr error
	if err == nil || errors.Is(err, driver.ErrSkip) {
		if guardErr = t.release(guard); guardErr == nil {
			return err
		}
		if t.undo(guard) == nil {
			return fmt.Errorf("sqlreset: release guard: %w", guardErr)
		}
	} else if guardErr = t.undo(guard); guardErr == nil {
		return err
	}
	return errors.Join(err, t.escape(guardErr))
}
