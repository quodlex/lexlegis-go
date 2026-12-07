package laws_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

// counter is a package variable, which no hook of this law restores.
var counter int

// LeftoversLaw rolls back its rows. Given fails unless the variable and the file
// still hold what earlier runs did.
type LeftoversLaw struct {
	file     string
	database *[]int
	size     int
}

var rows []int

func (l *LeftoversLaw) BeforeRun() error { l.size = len(*l.database); return nil }
func (l *LeftoversLaw) AfterRun() error  { *l.database = (*l.database)[:l.size]; return nil }

func (l *LeftoversLaw) Given() error {
	data, err := os.ReadFile(l.file)
	if err != nil {
		return err
	}
	if len(data) != counter || len(*l.database) != 0 {
		return fmt.Errorf("variable %d, file %d, rows %d", counter, len(data), len(*l.database))
	}
	return nil
}

func (l *LeftoversLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act", nil, func() error {
		*l.database = append(*l.database, 1)
		counter++
		f, err := os.OpenFile(l.file, os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = f.WriteString("x")
		return err
	})}
}
func (*LeftoversLaw) Check(c *lexlegis.C) { c.Verify(true, "") }
func (*LeftoversLaw) Runs() int           { return 5 }
func (*LeftoversLaw) MaxActions() int     { return 1 }

func TestLeftoversLaw(t *testing.T) {
	file := t.TempDir() + "/effects"
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	lexlegis.Run(t, func() *LeftoversLaw { return &LeftoversLaw{file: file, database: &rows} })
}
