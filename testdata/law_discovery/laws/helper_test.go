package laws_test

import "github.com/quodlex/lexlegis-go"

// NoTestLaw is a law that no Test function runs.
type NoTestLaw struct{}

func (*NoTestLaw) Given() error                  { panic("ran") }
func (*NoTestLaw) Actions() []lexlegis.ActionDef { return nil }
func (*NoTestLaw) Check(*lexlegis.C)             {}

var _ lexlegis.Law = (*NoTestLaw)(nil)
