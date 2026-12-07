package laws_test

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
)

var written int // a package variable: no hook restores it

// LeftoversLaw rolls back its transaction, and its action also has three
// effects that the rollback does not undo.
type LeftoversLaw struct {
	db *sql.DB
	tx *sql.Tx
}

func (l *LeftoversLaw) BeforeRun() (err error) {
	if l.db, err = sql.Open("pgx", os.Getenv("LAW_DSN")); err != nil {
		return err
	}
	l.tx, err = l.db.Begin()
	return err
}

func (l *LeftoversLaw) AfterRun() error { return errors.Join(l.tx.Rollback(), l.db.Close()) }

// Given checks that the effects of all earlier runs remain.
func (l *LeftoversLaw) Given() error {
	data, err := os.ReadFile(os.Getenv("LAW_FILE"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var rows int
	if err := l.db.QueryRow("SELECT COUNT(*) FROM reset_limits").Scan(&rows); err != nil {
		return err
	}
	if len(data) != written || rows != written {
		return fmt.Errorf("variable %d, file %d, rows %d", written, len(data), rows)
	}
	return nil
}

func (l *LeftoversLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("leave", nil, func() error {
		written++
		f, err := os.OpenFile(os.Getenv("LAW_FILE"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		_, err = f.WriteString("x")
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
		// db, not tx: a second connection, which commits at once.
		_, err = l.db.Exec("INSERT INTO reset_limits DEFAULT VALUES")
		return err
	})}
}

func (l *LeftoversLaw) Check(c *lexlegis.C) { c.Verify(true, "") }
func (*LeftoversLaw) Runs() int             { return 5 }
func (*LeftoversLaw) MaxActions() int       { return 1 }

func TestLeftovers(t *testing.T) { lexlegis.Run(t, func() *LeftoversLaw { return &LeftoversLaw{} }) }
