# Roll back database rows with `sqlreset`

The package `github.com/quodlex/lexlegis-go/sqlreset` undoes what one run writes through `database/sql`. It is optional. Use a disposable database, never a production one. You prepare its tables.

```go
type StockLaw struct {
	tx   *sqlreset.Tx
	shop *shop.Shop
}

func (l *StockLaw) BeforeRun() (err error) {
	l.tx, err = sqlreset.Begin(context.Background(), "pgx", testDSN)
	return err
}

func (l *StockLaw) AfterRun() error { return l.tx.Rollback() }

func (l *StockLaw) Given() error {
	l.shop = shop.New(l.tx.DB())
	return nil
}
```

Import your driver as you do for `sql.Open`. `Begin` starts an outer transaction, `DB` returns the handle for the application and `Rollback` undoes the run. `Rollback` is safe on a nil `*Tx` and safe to call twice.

With two databases, call `Rollback` on both and join the errors:

```go
func (l *TwoLaw) AfterRun() error { return errors.Join(l.orders.Rollback(), l.stock.Rollback()) }
```

## Tested versions

| Database | Driver |
| --- | --- |
| PostgreSQL 18.7 | `github.com/jackc/pgx/v5/stdlib` v5.13.0 |
| MySQL 8.4.13 | `github.com/go-sql-driver/mysql` v1.11.0 |
| SQLite | `modernc.org/sqlite` v1.64.0 |

They are tested on Go 1.26 and 1.27. Only these drivers and databases are supported. Native `pgx` is not covered.

## What the adapter does not undo

[`reset.md`](reset.md) lists the effects outside the database.

- Nothing is committed. Faults of isolation, of deferred checks at commit and of after-commit work stay hidden.
- Application transactions are savepoints. Isolation levels and read-only transactions return an error.
- With the default open limit of one, a statement while an application transaction or rows are open waits for the connection. Without a context deadline it hangs.
- On MySQL, table changes and similar statements commit implicitly. Keep them out of laws.
- PostgreSQL sequences and MySQL `AUTO_INCREMENT` values are not reset. Do not depend on ID values there. SQLite counters roll back, also with `AUTOINCREMENT`.
- On PostgreSQL, `now()` and `CURRENT_TIMESTAMP` return the start time of the transaction. Each run is one outer transaction, so every step of a run sees the same time, also after an application commit. A law about expiry or about order by a column such as `created_at` can pass or fail only because of the adapter.
- On MySQL, tables without transactions, such as MyISAM or MEMORY, are not rolled back. The adapter does not detect this, so a run can leave rows and still pass. Use transactional tables only.
- Raw transaction and savepoint statements are not supported.
- Some server errors end the whole transaction, not only the statement, such as a MySQL deadlock or SQLite `ON CONFLICT ROLLBACK` and `RAISE(ROLLBACK)`. The law then stops as an escape. An escape means that the outer transaction ended before `Rollback`. Inside an application transaction, later statements can commit before the adapter sees the escape.
- Code that reaches the native driver connection through `sql.Conn.Raw`, or that asserts the type of `DB.Driver()`, does not work. It gets the types of the adapter.
- With a raised open limit, a second use of the connection returns a `sqlreset:` error instead of waiting.
- Do not close the handle from `DB` before the run ends. Later statements of the run fail.
- Writes through any other handle or connection stay. Another connection can also block on locks of the outer transaction, which on SQLite can give a busy error.
- A canceled or timed out statement closes the connection with `pgx` and `go-sql-driver/mysql`. A canceled write on SQLite ends the whole transaction. The law then stops as an escape.
- Each run opens a new connection. The cost is not measured.
- A SQLite in-memory database is empty in each run, so `Given` must create its tables.
- After a process crash, the adapter does not run `Rollback`. The server ends the transaction when the connection closes.
- A statement that the database refuses inside a transaction fails, such as `CREATE INDEX CONCURRENTLY` and `VACUUM` on PostgreSQL, or `VACUUM` on SQLite.
- Some SQLite pragmas, such as `PRAGMA foreign_keys`, do nothing inside a transaction and give no error. A law can pass or fail only because of this. Set them in the data source name.
