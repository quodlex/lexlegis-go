package laws_test

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
)

// RowsLaw resets with a transaction of its own, written by hand.
type RowsLaw struct {
	db *sql.DB
	tx *sql.Tx
}

func (l *RowsLaw) BeforeRun() (err error) {
	if l.db, err = sql.Open("pgx", os.Getenv("LAW_DSN")); err != nil {
		return err
	}
	l.tx, err = l.db.Begin()
	return err
}

func (l *RowsLaw) AfterRun() error {
	var err error
	if l.tx != nil {
		err = l.tx.Rollback()
	}
	if l.db != nil {
		err = errors.Join(err, l.db.Close())
	}
	return err
}

func (l *RowsLaw) Given() error {
	var n int
	if err := l.tx.QueryRow("SELECT COUNT(*) FROM reset_hooks").Scan(&n); err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("an earlier run left %d rows", n)
	}
	return nil
}

func (l *RowsLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("write", nil, func() error {
		_, err := l.tx.Exec("INSERT INTO reset_hooks VALUES (1)")
		return err
	})}
}

func (l *RowsLaw) Check(c *lexlegis.C) { c.Verify(true, "") }
func (*RowsLaw) Runs() int             { return 20 }
func (*RowsLaw) MaxActions() int       { return 1 }

func TestRows(t *testing.T) { lexlegis.Run(t, func() *RowsLaw { return &RowsLaw{} }) }
