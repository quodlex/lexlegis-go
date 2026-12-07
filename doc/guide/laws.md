# Write laws

A law is a rule that must always hold, with the setup and the actions that test it. This guide shows how to declare one. [`execution.md`](execution.md) shows how the library runs it.

## The law and its factory

A law is a pointer to a named struct that is not generic. It has these methods:

| Method | Purpose |
| --- | --- |
| `Given() error` | Creates the starting state |
| `Actions() []lexlegis.ActionDef` | Returns the calls that the library can make |
| `Check(c *lexlegis.C)` | Checks the rule |

Put one law in one `Test` function:

```go
func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
```

The function that returns the law is the factory. The library calls it once for each run, and once more before the first run to read the limits. The factory must have no side effect. It must return a new value in each call.

Keep state in the fields of the struct. An embedded struct can hold shared methods.

## Actions

`lexlegis.Action(name, inputs, call)` declares one action. `call` is a function that is not variadic. It has one parameter for each input, in order. It returns nothing or one `error`. The library converts no value. For example, `gen.Int` does not fit an `int64` parameter.

The generators are `gen.Int(min, max)`, `gen.Bool()`, `gen.String()` and `gen.Choice(values)`.

`Actions()` is called once in each run, after `Given`. A method value such as `l.wallet.Deposit` binds its receiver at that moment. If an action replaces `l.wallet` during a run, later steps still call the old object while `Check` reads the new one. This can give a false pass. In such a law, use a function literal:

```go
lexlegis.Action("deposit", amount, func(n int) error { return l.wallet.Deposit(n) })
```

The action names, the input names, the value types, the integer ranges and the lengths of fixed lists must be the same in every run.

## Conditions and computed lists

`When(func() bool)` makes an action available only while the function returns true. Use it at most once for each action.

`gen.Choice` with a `func() []T` computes the list during a run. It can offer values that `Given` or an earlier action stored. While the list is empty, the action is not available.

A condition and a list function must have no side effect and must be cheap, because the library calls them before each step. A list function must return a stable order. If you build the list from a map, sort it. Otherwise a seed does not repeat a sequence. An action must take such values as inputs. It must not pick them with its own random source.

## Names

The law name is the type name without a final `Law`, in lower snake case. `BalanceNeverNegativeLaw` becomes `balance_never_negative`. `HTTPRetryLaw` becomes `http_retry`. A final `Test` stays in the name.

## Optional methods

The names and signatures must be exactly these:

| Method | Default |
| --- | --- |
| `Rejections() []error` | No rejections |
| `Runs() int` | 500 |
| `MaxActions() int` | 20 |
| `BeforeRun() error` | Does nothing |
| `AfterRun() error` | Does nothing |

[`execution.md`](execution.md#hooks) says when the library calls `BeforeRun` and `AfterRun`.

A wrong signature is a configuration error. So is a method of an embedded type that Go does not promote to the law. For example, two embedded types that both have `BeforeRun` hide each other. To fix this, declare the method on the law type. If a field of the law type hides the method, rename the field.

The library cannot detect a misspelled name such as `MaxAction`. It also does not detect a field of a function type with one of these names when no method has that name.

## Where laws live

Put laws in `_test.go` files under `laws/` at the project root, and run `go test -count=1 ./laws/...`.

Go skips some files without an error. In each of these cases the law does not run and the exit code can be 0:

- A law type has no `Test` function.
- A build tag excludes the file.
- A file name suffix for another system excludes the file, such as `_windows_test.go`.
- The file name starts with `_` or `.`.
- The directory is named `testdata`, or its name starts with `_` or `.`.
- The directory is inside a directory named `vendor`. Files directly in `vendor` do run.
- The directory is a symbolic link.
- The directory has its own `go.mod`.
- A `TestMain` exits with 0 and does not call `m.Run`.

Only approval of changes to `laws/` guards these cases.
