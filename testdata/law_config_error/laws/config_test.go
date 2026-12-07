package laws_test

import (
	"fmt"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type BalanceNeverNegativeLaw struct{ _ int }

func (*BalanceNeverNegativeLaw) Given() error { fmt.Println("event: given"); return nil }
func (*BalanceNeverNegativeLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("deposit", nil, func() { fmt.Println("event: action") }),
		lexlegis.Action("withdraw", lexlegis.Inputs{lexlegis.In("amount", gen.Int(1, 0))},
			func(int) { fmt.Println("event: action") }),
	}
}
func (*BalanceNeverNegativeLaw) Check(*lexlegis.C) { fmt.Println("event: check") }

type EarlyLaw struct{ BalanceNeverNegativeLaw }

func (*EarlyLaw) Runs() int        { return 0 }
func (*EarlyLaw) BeforeRun() error { fmt.Println("event: hook"); return nil }
func (*EarlyLaw) AfterRun() error  { fmt.Println("event: hook"); return nil }

func TestEarlyLaw(t *testing.T) {
	lexlegis.Run(t, func() *EarlyLaw { return &EarlyLaw{} })
}

func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
