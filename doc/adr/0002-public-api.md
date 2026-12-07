# ADR: Public API of the core

## Status

ACCEPTED (2026-12-04)

## RACI

| Who | Role | RACI |
| --- | --- | --- |
| Project owner | Author and sole engineer | R, A |

## Context

The [specification](https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#shape) lists the parts of a law and their names. A library changes only the letter case and syntax that its language requires. The [architecture rules](../rules/architecture.md) require a small public API and an ADR (architecture decision record) for each change to it.

Go has no ordered map literal, no optional methods in an interface, no generic methods and no variadic type parameters. `go test` has no object that counts assertions.

## Decision

The module path is `github.com/quodlex/lexlegis-go`. The minimum Go version is 1.26.

The root package is `lexlegis`. The generators are in package `gen`.

```go
// Package lexlegis
type Law interface {
	Given() error
	Actions() []ActionDef
	Check(c *C)
}

func Run[L Law](t *testing.T, newLaw func() L)

func Action(name string, inputs Inputs, call any) ActionDef
func (a ActionDef) When(cond func() bool) ActionDef

type Inputs []Input
func In(name string, g gen.Generator) Input

func RejectAs[E error]() error

type C struct{ /* unexported */ }
func (c *C) Verify(ok bool, format string, args ...any)
func (c *C) Errorf(format string, args ...any)
func (c *C) Fail()
func (c *C) FailNow()
func (c *C) Log(args ...any)
func (c *C) Helper()

// Package gen
type Generator = draw.Generator // draw is internal/draw
func Int(min, max int) Generator
func Bool() Generator
func String() Generator
func Choice(values any) Generator // a slice []T, or a func() []T
```

A law can also have these methods. The library finds them with unexported interfaces, so they add no exported type.

| Method | Default |
| --- | --- |
| `Rejections() []error` | No rejections |
| `Runs() int` | 500 |
| `MaxActions() int` | 20 |
| `BeforeRun() error` | Does nothing |
| `AfterRun() error` | Does nothing |

### Rules

- `Run` calls `newLaw` once for each run. It also calls it once before the first run, to read `Runs` and `MaxActions`. This extra call is not a run. `newLaw` must have no side effect.
- The library takes the law type and name from the type argument `L` of `Run`. `L` must be a pointer to a named struct that is not generic. Anything else, also an interface type, is a configuration error before any factory call. So is a nil result of the factory, or the same pointer as in the previous run (when the struct size is not zero).
- A method with one of the five optional names and another signature is a configuration error. So is such a method of an embedded type that Go does not promote to the law, because it is ambiguous or hidden. Only methods count. Without these rules, a reset or a limit would disappear without notice.
- `call` is a function that is not variadic. It has one parameter for each input, in the order of `inputs`. Each parameter accepts the value type of its generator. It returns nothing or one `error`. The library checks this with reflection when it reads the declarations. A failed check is a configuration error.
- `inputs` is nil or empty for an action with no input.
- `gen.Choice` takes `any`, because the specification has one name for a fixed list and for a list that the law computes during a run. Another argument type is a configuration error.
- A generator never returns an error. The library reports a wrong range or an empty fixed list as a configuration error when it reads the declarations.
- A rejection is an error that matches an entry of `Rejections` with `errors.Is`. For an error type, the entry is `lexlegis.RejectAs[*MyError]()`, which matches with `errors.As`.
- The name of a law is its type name without a final `Law`, in lower snake case. A word starts at an upper case letter that follows a lower case letter or a digit. It also starts at the last letter of an upper case group that a lower case letter follows. An underscore stays as written, and the rule adds no second one next to it. `BalanceNeverNegativeLaw` gives `balance_never_negative`. `HTTPRetryLaw` gives `http_retry`. An empty result is a configuration error.
- One `Test` function calls `Run` for the law.

`Action` is the function, so the type of its result is `ActionDef`. `In`, `Inputs`, `ActionDef` and `C` are Go syntax for parts of the shape, not new parts.

### Example: the wallet law

`Wallet` and `ErrInvalidAmount` belong to the application. `Deposit` and `Withdraw` take an `int` and return an `error`.

```go
package laws_test

import (
	"testing"

	"example.com/shop/wallet"
	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type BalanceNeverNegativeLaw struct{ wallet *wallet.Wallet }

func (l *BalanceNeverNegativeLaw) Given() error {
	l.wallet = wallet.New(100)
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
	balance := l.wallet.Balance()
	c.Verify(balance >= 0, "balance is %d", balance)
}

func (l *BalanceNeverNegativeLaw) Rejections() []error {
	return []error{wallet.ErrInvalidAmount}
}

func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
```

A value from an earlier action uses a function:

```go
lexlegis.Action("cancel",
	lexlegis.Inputs{lexlegis.In("id", gen.Choice(func() []string { return l.orderIDs }))},
	l.shop.Cancel,
).When(func() bool { return l.open })
```

On 2026-12-04 a stub of these signatures and a form of both examples compiled and passed `go vet` in the `golang:1.26` image. The stub had no behaviour.

## Consequences

- The compiler does not check `call` or the argument of `gen.Choice`. A mistake appears when the law runs.
- A misspelled optional method, such as `MaxAction`, is not detected. The documentation must show the exact names.
- Two embedded types that both have `BeforeRun` hide each other in Go. The library finds this with reflection and reports a configuration error.
- The factory lets the developer pass dependencies to a law without a package variable.
- Custom generators are not possible in version 0.1.
