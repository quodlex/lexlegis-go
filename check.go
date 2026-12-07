package lexlegis

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
)

// C records the verifications of one call of Law.Check. A verification is a call
// of Verify, Errorf, Fail or FailNow. C is safe for concurrent use.
type C struct {
	lines    []string
	mu       sync.Mutex
	verified bool
	failed   bool
}

// Verify records a verification, and a failure if ok is false.
//
//nolint:goprintffuncname // Verify is the name in the specification, and a new name needs an ADR.
func (c *C) Verify(ok bool, format string, args ...any) {
	if ok {
		c.record(false, "")
		return
	}
	c.record(true, fmt.Sprintf(format, args...))
}

// Errorf records a failure with a message.
func (c *C) Errorf(format string, args ...any) { c.record(true, fmt.Sprintf(format, args...)) }

// Fail records a failure.
func (c *C) Fail() { c.record(true, "") }

// FailNow records a failure and stops the check. Call it only from the
// goroutine of the check.
func (c *C) FailNow() {
	c.Fail()
	runtime.Goexit()
}

// Log adds a line to the failure message. It is not a verification.
func (c *C) Log(args ...any) {
	line := strings.TrimSuffix(fmt.Sprintln(args...), "\n") // outside the lock: a String method can use c
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = append(c.lines, line)
}

// Helper exists so that assertion packages accept C.
func (c *C) Helper() {
	// Empty on purpose: C reports no source lines, so there is no call stack to adjust.
}

func (c *C) record(failed bool, line string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.verified = true
	c.failed = c.failed || failed
	if line != "" {
		c.lines = append(c.lines, line)
	}
}

// outcome returns what the check recorded. message is for a failed check only.
func (c *C) outcome() (verified, failed bool, message string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	message = strings.Join(c.lines, "\n")
	if message == "" {
		message = "check failed"
	}
	return c.verified, c.failed, message
}
