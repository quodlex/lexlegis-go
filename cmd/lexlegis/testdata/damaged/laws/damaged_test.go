package laws_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type base struct{}

func (base) Given() error { return nil }
func (base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (base) Check(c *lexlegis.C) { c.Verify(true, "") }
func (base) Runs() int           { return 3 }
func (base) MaxActions() int     { return 2 }

type APassesLaw struct{ base }

func TestAPassesLaw(t *testing.T) {
	lexlegis.Run(t, func() *APassesLaw { return &APassesLaw{} })
}

// TestDamage writes over the record of the law before it.
func TestDamage(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(os.Getenv("LEXLEGIS_REPORT_DIR"), "law-*.json"))
	for _, f := range files {
		if err := os.WriteFile(f, []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
