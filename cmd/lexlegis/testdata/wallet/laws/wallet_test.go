// The wallet case of the specification. FIXED=1 removes the bug. MARKER names
// a file that gets one line for each execution.
package laws_test

import (
	"errors"
	"os"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

var errInvalid = errors.New("invalid amount")

type wallet struct{ balance int }

func (w *wallet) deposit(amount int) error {
	if amount <= 0 {
		return errInvalid
	}
	w.balance += amount
	return nil
}

func (w *wallet) withdraw(amount int) error {
	limit := w.balance + 1 // the bug
	if os.Getenv("FIXED") != "" {
		limit = w.balance
	}
	if amount <= 0 || amount > limit {
		return errInvalid
	}
	w.balance -= amount
	return nil
}

type BalanceNeverNegativeLaw struct{ wallet *wallet }

func (l *BalanceNeverNegativeLaw) Given() error {
	l.wallet = &wallet{100}
	return nil
}

func (l *BalanceNeverNegativeLaw) Actions() []lexlegis.ActionDef {
	amount := lexlegis.Inputs{lexlegis.In("amount", gen.Int(-10, 200))}
	return []lexlegis.ActionDef{
		lexlegis.Action("deposit", amount, l.wallet.deposit),
		lexlegis.Action("withdraw", amount, l.wallet.withdraw),
	}
}

func (l *BalanceNeverNegativeLaw) Check(c *lexlegis.C) {
	c.Verify(l.wallet.balance >= 0, "balance is %d", l.wallet.balance)
}

func (*BalanceNeverNegativeLaw) Rejections() []error { return []error{errInvalid} }

func TestBalanceNeverNegativeLaw(t *testing.T) {
	if name := os.Getenv("MARKER"); name != "" {
		f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		f.WriteString("ran\n")
	}
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}

// A benchmark and a fuzz test, which GOFLAGS must not start.
func BenchmarkNothing(b *testing.B) {
	for b.Loop() {
	}
}

func FuzzNothing(f *testing.F) {
	f.Add(1)
	f.Fuzz(func(*testing.T, int) {})
}
