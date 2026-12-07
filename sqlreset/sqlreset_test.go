package sqlreset

import "testing"

// DB-3: each transaction uses a new savepoint name. The databases cannot show
// the names, so this checks them here. The other tests are in dbtest.
func TestSavepointNames(t *testing.T) {
	var tx Tx
	seen := map[string]bool{outerSavepoint: true}
	for range 100 {
		name := tx.nextName()
		if seen[name] {
			t.Fatal("repeated", name)
		}
		seen[name] = true
	}
}

func TestNilRollback(t *testing.T) {
	var tx *Tx
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
}
