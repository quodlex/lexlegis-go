// The wallet case with its balance in a table. FIXED=1 removes the bug.
package laws_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
	"github.com/quodlex/lexlegis-go/sqlreset"
	_ "modernc.org/sqlite"
)

var errInvalid = errors.New("invalid amount")

type BalanceNeverNegativeLaw struct{ tx *sqlreset.Tx }

func (l *BalanceNeverNegativeLaw) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), os.Getenv("LAW_DRIVER"), os.Getenv("LAW_DSN"))
	return err
}

func (l *BalanceNeverNegativeLaw) AfterRun() error { return l.tx.Rollback() }

func (l *BalanceNeverNegativeLaw) balance() (n int, err error) {
	err = l.tx.DB().QueryRow("SELECT balance FROM wallet").Scan(&n)
	return n, err
}

// Given fails if an earlier run left its balance.
func (l *BalanceNeverNegativeLaw) Given() error {
	n, err := l.balance()
	if err == nil && n != 100 {
		err = fmt.Errorf("the balance starts at %d", n)
	}
	return err
}

// add changes the balance if the amount is positive and not above limit.
func (l *BalanceNeverNegativeLaw) add(amount, sign int, limit func(balance int) int) error {
	balance, err := l.balance()
	if err != nil {
		return err
	}
	if amount <= 0 || amount > limit(balance) {
		return errInvalid
	}
	_, err = l.tx.DB().Exec(fmt.Sprintf("UPDATE wallet SET balance = %d", balance+sign*amount))
	return err
}

func (l *BalanceNeverNegativeLaw) Actions() []lexlegis.ActionDef {
	amount := lexlegis.Inputs{lexlegis.In("amount", gen.Int(-10, 200))}
	return []lexlegis.ActionDef{
		lexlegis.Action("deposit", amount, func(n int) error {
			return l.add(n, 1, func(int) int { return n })
		}),
		lexlegis.Action("withdraw", amount, func(n int) error {
			return l.add(n, -1, func(balance int) int {
				if os.Getenv("FIXED") != "" {
					return balance
				}
				return balance + 1 // the bug
			})
		}),
	}
}

func (l *BalanceNeverNegativeLaw) Check(c *lexlegis.C) {
	n, err := l.balance()
	c.Verify(err == nil && n >= 0, "balance is %d %v", n, err)
}

func (*BalanceNeverNegativeLaw) Rejections() []error { return []error{errInvalid} }

func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
