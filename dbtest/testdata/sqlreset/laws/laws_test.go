package laws_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/sqlreset"
	"modernc.org/sqlite"
)

// base is a law on the empty table item. LAW_DRIVER and LAW_DSN name it.
type base struct{ tx *sqlreset.Tx }

func (l *base) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), os.Getenv("LAW_DRIVER"), os.Getenv("LAW_DSN"))
	return err
}

func (l *base) AfterRun() error { return l.tx.Rollback() }

func (l *base) Given() error {
	var n int
	if err := l.tx.DB().QueryRow("SELECT COUNT(*) FROM item").Scan(&n); err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("an earlier run left %d rows", n)
	}
	return nil
}

func (l *base) Check(c *lexlegis.C) { c.Verify(true, "") }
func (*base) Runs() int             { return 5 }
func (*base) MaxActions() int       { return 1 }

func (l *base) exec(query string) error {
	_, err := l.tx.DB().Exec(query)
	return err
}

// write inserts one row in an application transaction and commits it.
func (l *base) write() error {
	app, err := l.tx.DB().Begin()
	if err != nil {
		return err
	}
	if _, err := app.Exec("INSERT INTO item VALUES (1,'a')"); err != nil {
		return errors.Join(err, app.Rollback())
	}
	return app.Commit()
}

func one(f func() error) []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act", nil, f)}
}

type PassLaw struct{ base }

func (l *PassLaw) Actions() []lexlegis.ActionDef { return one(l.write) }

type CheckLaw struct {
	base
	wrote bool
}

func (l *CheckLaw) Actions() []lexlegis.ActionDef {
	return one(func() error { l.wrote = true; return l.write() })
}
func (l *CheckLaw) Check(c *lexlegis.C) { c.Verify(!l.wrote, "wrote") }

type ErrorLaw struct{ base }

func (l *ErrorLaw) Actions() []lexlegis.ActionDef {
	return one(func() error { return errors.Join(l.write(), errors.New("broken")) })
}

type PanicLaw struct{ base }

func (l *PanicLaw) Actions() []lexlegis.ActionDef {
	return one(func() error {
		if err := l.write(); err != nil {
			return err
		}
		panic("broken")
	})
}

// RejectedLaw returns the driver error of a duplicate key, which it accepts.
// The first call of a run is accepted and a later one is rejected.
type RejectedLaw struct{ base }

func (l *RejectedLaw) Actions() []lexlegis.ActionDef {
	return one(func() error { return l.exec("INSERT INTO item VALUES (1,'a')") })
}

func (*RejectedLaw) Runs() int       { return 20 }
func (*RejectedLaw) MaxActions() int { return 5 }

func (*RejectedLaw) Rejections() []error {
	return []error{lexlegis.RejectAs[*pgconn.PgError](), lexlegis.RejectAs[*mysql.MySQLError](), lexlegis.RejectAs[*sqlite.Error]()}
}

type RawCommitLaw struct{ base }

func (l *RawCommitLaw) Actions() []lexlegis.ActionDef {
	return one(func() error { _ = l.exec("COMMIT"); return nil })
}

// RejectedEscapeLaw accepts the SQLite error that also ends the transaction.
type RejectedEscapeLaw struct{ base }

func (l *RejectedEscapeLaw) Actions() []lexlegis.ActionDef {
	return one(func() error {
		if err := l.exec("INSERT INTO item VALUES (1,'a')"); err != nil {
			return err
		}
		return l.exec("INSERT OR ROLLBACK INTO item VALUES (1,'a')")
	})
}

func (*RejectedEscapeLaw) Rejections() []error { return []error{lexlegis.RejectAs[*sqlite.Error]()} }

// ShrinkLaw fails on the third row of a run. An earlier row is a hook failure,
// so that no repeat or candidate can hide it.
type ShrinkLaw struct {
	base
	rows int
}

func (l *ShrinkLaw) BeforeRun() error {
	if err := l.base.BeforeRun(); err != nil {
		return err
	}
	return l.base.Given()
}

func (l *ShrinkLaw) Actions() []lexlegis.ActionDef {
	return one(func() error {
		l.rows++
		return l.exec(fmt.Sprintf("INSERT INTO item VALUES (%d,'a')", l.rows))
	})
}
func (l *ShrinkLaw) Check(c *lexlegis.C) { c.Verify(l.rows < 3, "%d rows", l.rows) }
func (*ShrinkLaw) MaxActions() int       { return 8 }

func TestShrink(t *testing.T) {
	only(t, "shrink")
	lexlegis.Run(t, func() *ShrinkLaw { return &ShrinkLaw{} })
}

func only(t *testing.T, set string) {
	// Each case of this file has its own hook failure, so none stops the next.
	_ = os.Remove(filepath.Join(os.Getenv("LEXLEGIS_REPORT_DIR"), "stop"))
	if os.Getenv("LAW_SET") != set {
		t.Skip("another set")
	}
}

func TestPass(t *testing.T) {
	if os.Getenv("LAW_SET") == "escape" {
		t.Skip("another set")
	}
	lexlegis.Run(t, func() *PassLaw { return &PassLaw{} })
}

func TestCheck(t *testing.T) {
	only(t, "rollback")
	lexlegis.Run(t, func() *CheckLaw { return &CheckLaw{} })
}

func TestError(t *testing.T) {
	only(t, "rollback")
	lexlegis.Run(t, func() *ErrorLaw { return &ErrorLaw{} })
}

func TestPanic(t *testing.T) {
	only(t, "rollback")
	lexlegis.Run(t, func() *PanicLaw { return &PanicLaw{} })
}

func TestRejected(t *testing.T) {
	only(t, "rollback")
	lexlegis.Run(t, func() *RejectedLaw { return &RejectedLaw{} })
}

func TestRawCommit(t *testing.T) {
	only(t, "escape")
	lexlegis.Run(t, func() *RawCommitLaw { return &RawCommitLaw{} })
}

func TestRejectedEscape(t *testing.T) {
	only(t, "escape")
	lexlegis.Run(t, func() *RejectedEscapeLaw { return &RejectedEscapeLaw{} })
}
