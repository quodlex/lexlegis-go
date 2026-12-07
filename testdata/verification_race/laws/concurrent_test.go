package laws_test

import (
	"sync"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type ConcurrentLaw struct{}

func (*ConcurrentLaw) Given() error { return nil }
func (*ConcurrentLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*ConcurrentLaw) Check(c *lexlegis.C) {
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			c.Helper()
			c.Log("worker", i)
			c.Verify(true, "")
		})
	}
	wg.Wait()
}
func (*ConcurrentLaw) Runs() int { return 20 }

func TestConcurrentLaw(t *testing.T) {
	lexlegis.Run(t, func() *ConcurrentLaw { return &ConcurrentLaw{} })
}
