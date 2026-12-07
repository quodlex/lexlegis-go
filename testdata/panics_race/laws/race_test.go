package laws_test

import (
	"sync"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type DataRaceLaw struct{ n int }

func (*DataRaceLaw) Given() error { return nil }
func (l *DataRaceLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("race", nil, func() {
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { l.n++ })
		}
		wg.Wait()
	})}
}
func (*DataRaceLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestDataRaceLaw(t *testing.T) { lexlegis.Run(t, func() *DataRaceLaw { return &DataRaceLaw{} }) }
