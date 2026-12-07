package laws_test

import (
	"context"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/sqlreset"
	_ "modernc.org/sqlite"
)

// RawCommitLaw ends the outer transaction.
type RawCommitLaw struct{ tx *sqlreset.Tx }

func (l *RawCommitLaw) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), "sqlite", ":memory:")
	return err
}
func (l *RawCommitLaw) AfterRun() error { return l.tx.Rollback() }
func (*RawCommitLaw) Given() error      { return nil }
func (l *RawCommitLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act", nil, func() { _, _ = l.tx.DB().Exec("COMMIT") })}
}
func (*RawCommitLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestRawCommitLaw(t *testing.T) {
	lexlegis.Run(t, func() *RawCommitLaw { return &RawCommitLaw{} })
}
