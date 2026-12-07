// The two examples of ADR 0002. They must compile.
package lexlegis_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

var errInvalidAmount = errors.New("invalid amount")

type Wallet struct{ balance int }

func (w *Wallet) Deposit(n int) error  { w.balance += n; return nil }
func (w *Wallet) Withdraw(n int) error { w.balance -= n; return nil }

type BalanceNeverNegativeLaw struct{ wallet *Wallet }

func (l *BalanceNeverNegativeLaw) Given() error {
	l.wallet = &Wallet{balance: 100}
	return nil
}

func (l *BalanceNeverNegativeLaw) Actions() []lexlegis.ActionDef {
	amount := lexlegis.Inputs{lexlegis.In("amount", gen.Int(-10, 200))}
	return []lexlegis.ActionDef{
		lexlegis.Action("deposit", amount, l.wallet.Deposit),
		lexlegis.Action("withdraw", amount, l.wallet.Withdraw),
	}
}

func (l *BalanceNeverNegativeLaw) Check(c *lexlegis.C) {
	balance := l.wallet.balance
	c.Verify(balance >= 0, "balance is %d", balance)
}

func (l *BalanceNeverNegativeLaw) Rejections() []error {
	return []error{errInvalidAmount}
}

func exampleRun(t *testing.T) {
	t.Helper()
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}

type shop struct{}

func (s *shop) Cancel(string) error { return nil }

func exampleCancel(l *struct {
	open     bool
	orderIDs []string
	shop     *shop
}) lexlegis.ActionDef {
	return lexlegis.Action("cancel",
		lexlegis.Inputs{lexlegis.In("id", gen.Choice(func() []string { return l.orderIDs }))},
		l.shop.Cancel,
	).When(func() bool { return l.open })
}

var (
	_              = exampleRun
	_              = exampleCancel
	_ lexlegis.Law = (*BalanceNeverNegativeLaw)(nil)
	_              = lexlegis.RejectAs[*customError]
)

type customError struct{}

func (*customError) Error() string { return "custom" }
