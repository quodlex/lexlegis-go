package laws_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/sqlreset"
)

type base struct{ tx *sqlreset.Tx }

func (l *base) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), os.Getenv("LAW_DRIVER"), os.Getenv("LAW_DSN"))
	return err
}
func (l *base) AfterRun() error   { return l.tx.Rollback() }
func (*base) Given() error        { return nil }
func (*base) Check(c *lexlegis.C) { c.Verify(true, "") }
func (*base) Runs() int           { return 1 }
func (*base) MaxActions() int     { return 1 }

func one(f func() error) []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act", nil, f)}
}

// OutsideLaw takes a sequence value and writes through a second handle.
type OutsideLaw struct{ base }

func (l *OutsideLaw) Actions() []lexlegis.ActionDef {
	return one(func() error {
		var n int
		if err := l.tx.DB().QueryRow("SELECT nextval('limits_seq')").Scan(&n); err != nil {
			return err
		}
		other, err := sql.Open("pgx", os.Getenv("LAW_DSN"))
		if err != nil {
			return err
		}
		defer other.Close()
		_, err = other.Exec("INSERT INTO limits_other VALUES (1)")
		return err
	})
}

// NowLaw reads now() on both sides of an application commit.
type NowLaw struct{ base }

func (l *NowLaw) Actions() []lexlegis.ActionDef {
	return one(func() error {
		var first, later time.Time
		if err := l.tx.DB().QueryRow("SELECT now()").Scan(&first); err != nil {
			return err
		}
		app, err := l.tx.DB().Begin()
		if err != nil {
			return err
		}
		if err := app.Commit(); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
		if err := l.tx.DB().QueryRow("SELECT now()").Scan(&later); err != nil {
			return err
		}
		if !first.Equal(later) {
			return fmt.Errorf("now() moved from %v to %v", first, later)
		}
		return nil
	})
}

// MyisamLaw writes to a table without transactions. It passes only if Rollback
// returns nil.
type MyisamLaw struct{ base }

func (l *MyisamLaw) Actions() []lexlegis.ActionDef {
	return one(func() error {
		_, err := l.tx.DB().Exec("INSERT INTO limits_myisam VALUES (1)")
		return err
	})
}

func only(t *testing.T, driver string) {
	if os.Getenv("LAW_DRIVER") != driver {
		t.Skip("another database")
	}
}

func TestOutsideLaw(t *testing.T) {
	only(t, "pgx")
	lexlegis.Run(t, func() *OutsideLaw { return &OutsideLaw{} })
}
func TestNowLaw(t *testing.T) {
	only(t, "pgx")
	lexlegis.Run(t, func() *NowLaw { return &NowLaw{} })
}
func TestMyisamLaw(t *testing.T) {
	only(t, "mysql")
	lexlegis.Run(t, func() *MyisamLaw { return &MyisamLaw{} })
}
