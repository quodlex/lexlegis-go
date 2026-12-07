package lexlegis

import "fmt"

// callHook calls one hook in its own goroutine. It returns how the hook failed,
// or "".
func callHook(t testingT, hook func() error) string {
	failed, skipped := t.Failed(), t.Skipped()
	var text string
	o := isolate(func() {
		// errorText calls project code, so it runs here too.
		if err := hook(); err != nil {
			text = errorText(err)
		}
	})
	switch {
	case o.panicValue != nil:
		return fmt.Sprintf("panic: %v", o.panicValue)
	case !skipped && t.Skipped():
		return "skipped the outer test"
	case text != "":
		return text
	case !failed && t.Failed():
		return "marked the outer test as failed"
	case !o.returned:
		return "called runtime.Goexit"
	}
	return ""
}
