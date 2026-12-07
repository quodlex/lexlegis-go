package lexlegis

import "testing"

type logsItself struct{ c *C }

func (l logsItself) String() string {
	l.c.Log("inner")
	return "outer"
}

// A String method of a logged value can use the same C.
func TestLogFormatsWithoutTheLock(t *testing.T) {
	c := &C{}
	c.Log(logsItself{c})
	if _, _, message := c.outcome(); message != "inner\nouter" {
		t.Errorf("message %q", message)
	}
}
