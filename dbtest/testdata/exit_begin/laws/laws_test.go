package laws_test

import (
	"context"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/sqlreset"
	_ "modernc.org/sqlite"
)

// BeginFailsLaw cannot reach its server.
type BeginFailsLaw struct{ tx *sqlreset.Tx }

func (l *BeginFailsLaw) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), "pgx", "postgres://u:secretpw@nohost.invalid/x")
	return err
}
func (l *BeginFailsLaw) AfterRun() error { return l.tx.Rollback() }
func (*BeginFailsLaw) Given() error      { return nil }
func (l *BeginFailsLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act", nil, func() {})}
}
func (*BeginFailsLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestBeginFailsLaw(t *testing.T) {
	lexlegis.Run(t, func() *BeginFailsLaw { return &BeginFailsLaw{} })
}
