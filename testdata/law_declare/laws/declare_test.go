package laws_test

import (
	"errors"
	"runtime"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

var errInvalidAmount = errors.New("invalid amount")

type wallet struct{ balance, slack int }

func (w *wallet) Deposit(n int) error {
	if n <= 0 {
		return errInvalidAmount
	}
	w.balance += n
	return nil
}

// Withdraw has the fault of the wallet case if slack is 1.
func (w *wallet) Withdraw(n int) error {
	if n <= 0 || n > w.balance+w.slack {
		return errInvalidAmount
	}
	w.balance -= n
	return nil
}

type walletLaw struct {
	slack  int
	wallet *wallet
}

func (l *walletLaw) Given() error {
	l.wallet = &wallet{balance: 100, slack: l.slack}
	return nil
}

func (l *walletLaw) Actions() []lexlegis.ActionDef {
	amount := lexlegis.Inputs{lexlegis.In("amount", gen.Int(-10, 200))}
	return []lexlegis.ActionDef{
		lexlegis.Action("deposit", amount, l.wallet.Deposit),
		lexlegis.Action("withdraw", amount, l.wallet.Withdraw),
	}
}

func (l *walletLaw) Check(c *lexlegis.C) {
	c.Verify(l.wallet.balance >= 0, "balance is %d", l.wallet.balance)
}

func (l *walletLaw) Rejections() []error { return []error{errInvalidAmount} }

type (
	BalanceNeverNegativeLaw struct{ walletLaw }
	CorrectedWalletLaw      struct{ walletLaw }
)

func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{walletLaw{slack: 1}} })
}

func TestCorrectedWalletLaw(t *testing.T) {
	lexlegis.Run(t, func() *CorrectedWalletLaw { return &CorrectedWalletLaw{} })
}

// ok is a law that passes.
type ok struct{}

func (ok) Given() error { return nil }
func (ok) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (ok) Check(c *lexlegis.C) { c.Verify(true, "") }

type (
	GeneratedInputLaw struct {
		ok
		got *[]int
	}
	NonPointerLaw struct{ ok }
	NilLaw        struct{ ok }
	ReusedLaw     struct {
		ok
		n int
	}
	SizeZeroLaw struct{}
	emptyBase   struct{ ok }
	EmbedsLaw   struct{ emptyBase }
	PanicsLaw   struct{ ok }
	ExitsLaw    struct{ ok }
	SkipsLaw    struct{ ok }
)

func (l *GeneratedInputLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("take",
		lexlegis.Inputs{lexlegis.In("n", gen.Int(1, 3))},
		func(n int) { *l.got = append(*l.got, n) })}
}

func (*SizeZeroLaw) Given() error                  { return nil }
func (*SizeZeroLaw) Actions() []lexlegis.ActionDef { return ok{}.Actions() }
func (*SizeZeroLaw) Check(c *lexlegis.C)           { c.Verify(true, "") }

func TestGeneratedInputLaw(t *testing.T) {
	var got []int
	lexlegis.Run(t, func() *GeneratedInputLaw { return &GeneratedInputLaw{got: &got} })
	seen := map[int]bool{}
	for _, n := range got {
		seen[n] = true
	}
	if len(got) != 500*20 || !seen[1] || !seen[2] || !seen[3] || len(seen) != 3 {
		t.Errorf("%d calls with values %v", len(got), seen)
	}
}

func TestInterfaceTypeArgument(t *testing.T) {
	lexlegis.Run(t, func() lexlegis.Law { t.Error("factory was used"); return nil })
}

func TestNonPointerLaw(t *testing.T) {
	lexlegis.Run(t, func() NonPointerLaw { t.Error("factory was used"); return NonPointerLaw{} })
}

func (*NonPointerLaw) unused() {}

func TestNilLaw(t *testing.T) {
	lexlegis.Run(t, func() *NilLaw { return nil })
}

func TestReusedLaw(t *testing.T) {
	one := &ReusedLaw{}
	lexlegis.Run(t, func() *ReusedLaw { return one })
}

func TestSizeZeroLaw(t *testing.T) {
	one := &SizeZeroLaw{}
	lexlegis.Run(t, func() *SizeZeroLaw { return one })
}

func TestEmbedsLaw(t *testing.T) {
	one := &EmbedsLaw{}
	lexlegis.Run(t, func() *EmbedsLaw { return one })
}

func TestPanicsLaw(t *testing.T) {
	lexlegis.Run(t, func() *PanicsLaw { panic("no law") })
}

func TestExitsLaw(t *testing.T) {
	lexlegis.Run(t, func() *ExitsLaw { runtime.Goexit(); return nil })
}

func TestSkipsLaw(t *testing.T) {
	lexlegis.Run(t, func() *SkipsLaw { t.SkipNow(); return nil })
}
