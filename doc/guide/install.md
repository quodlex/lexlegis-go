# Install lexlegis and get a first result

These steps start from an empty module. You need Go 1.26 or later. The module has no release yet, so step 2 works only after the first release or with a `replace` line that points to a copy of the repository. To add that line, run `go mod edit -replace=github.com/quodlex/lexlegis-go=<path to the copy>` after step 1.

## 1. Make a module

```sh
go mod init example.com/wallet
```

In a module that you have, skip this step.

## 2. Add the command

```sh
go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis
```

This also adds the module that your laws import.

## 3. Write a law

Save this file as `laws/wallet_test.go`. The wallet has a fault: `withdraw` lets the balance go to -1. In a real project, the law imports your application.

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

[`laws.md`](laws.md) explains each part.

## 4. Run the laws

Run the command at the module root:

```sh
go tool lexlegis
```

The law fails, and the exit code is 1. The report shows the calls that break the rule. The last one is a `withdraw` that leaves a balance of -1. [`report.md`](report.md) explains the report.

## 5. Fix the fault

Replace this line:

```go
if amount <= 0 || amount > w.balance+1 {
```

with this line:

```go
if amount <= 0 || amount > w.balance {
```

## 6. Run the laws again

```sh
go tool lexlegis
```

The law passes, and the exit code is 0. A pass is not proof. It means only that the search found no failure.

## Next

- In CI, run `go tool lexlegis`, not plain `go test`.
- A report can hold secrets or personal data. Use test data only.
- [`law-protection.md`](law-protection.md) shows how to stop unapproved changes to your laws.
