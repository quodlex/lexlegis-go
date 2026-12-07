package lexlegis

// Law is a rule with the setup and the actions that test it.
type Law interface {
	Given() error
	Actions() []ActionDef
	Check(c *C)
}

// The optional methods of a law.
type (
	rejecter  interface{ Rejections() []error }
	runLimit  interface{ Runs() int }
	stepLimit interface{ MaxActions() int }
	beforeRun interface{ BeforeRun() error }
	afterRun  interface{ AfterRun() error }
)
