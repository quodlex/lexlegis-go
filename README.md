# lexlegis for Go

lexlegis is a Go module that searches for a sequence of calls that breaks a rule of your application. You write a law: a rule that must always hold, with the setup and the actions that test it. The library runs many random sequences of the actions and checks the rule after each step. If the rule breaks, it makes the sequence smaller and shows it with a seed that repeats it.

**A pass is not proof.** It means only that the search found no failure.

The latest release installs with the command below ([`install.md`](doc/guide/install.md)). The version is below 1.0, so the API can still change between minor versions. It uses the [MIT licence](LICENSE). It needs Go 1.26 or later.

## Installation

In the root of your module:

```sh
go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis
```

[`doc/guide/install.md`](doc/guide/install.md) shows each step from an empty module to a first result.

## Example: a wallet

A wallet must never have a balance below zero. This one has a fault. Save the file as `laws/wallet_test.go`:

```go
package laws_test

import (
	"errors"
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
	if amount <= 0 || amount > w.balance+1 {
		return errInvalid
	}
	w.balance -= amount
	return nil
}

type BalanceNeverNegativeLaw struct{ wallet *wallet }

func (l *BalanceNeverNegativeLaw) Given() error {
	l.wallet = &wallet{balance: 100}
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
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
```

## Run the laws

```sh
go tool lexlegis
```

The faulty wallet gives exit code 1 and a report with the calls that break the rule. Exit code 0 means that all laws passed. Exit code 2 means that laws did not run.

**CI (continuous integration) must use this command**, not plain `go test`. Plain `go test` cannot give these exit codes, does not detect duplicate law names and writes no JSON report.

**A report can hold secrets or personal data.** It shows inputs and messages, also in CI logs. Use test data only. Actions and hooks have real effects, so use disposable databases and services.

## Guides

| Guide | Content |
| --- | --- |
| [`install.md`](doc/guide/install.md) | From an empty module to a first result |
| [`laws.md`](doc/guide/laws.md) | Declare laws |
| [`execution.md`](doc/guide/execution.md) | How a law runs |
| [`replay.md`](doc/guide/replay.md) | Seeds, replay and shrinking |
| [`report.md`](doc/guide/report.md) | The command, reports, exit codes and limits |
| [`reset.md`](doc/guide/reset.md) | Reset state between runs |
| [`database.md`](doc/guide/database.md) | Roll back database rows with `sqlreset` |
| [`law-protection.md`](doc/guide/law-protection.md) | Protect laws from unapproved changes |

All documents are in the [documentation index](doc/documentation_index.md).
