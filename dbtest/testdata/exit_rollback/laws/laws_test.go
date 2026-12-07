package laws_test

import (
	"cmp"
	"context"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/sqlreset"
	_ "modernc.org/sqlite"
)

// RollbackFailsLaw ends its own server connection, so Rollback fails.
type RollbackFailsLaw struct{ tx *sqlreset.Tx }

func (l *RollbackFailsLaw) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), "pgx", cmp.Or(os.Getenv("DBTEST_POSTGRES"), "postgres://postgres:pw@postgres:5432/postgres?sslmode=disable"))
	return err
}
func (l *RollbackFailsLaw) AfterRun() error { return l.tx.Rollback() }
func (*RollbackFailsLaw) Given() error      { return nil }
func (l *RollbackFailsLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act", nil, func() { _, _ = l.tx.DB().Exec("SELECT pg_terminate_backend(pg_backend_pid())") })}
}
func (*RollbackFailsLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestRollbackFailsLaw(t *testing.T) {
	lexlegis.Run(t, func() *RollbackFailsLaw { return &RollbackFailsLaw{} })
}
