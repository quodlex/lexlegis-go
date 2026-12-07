package lexlegis

import (
	"errors"
	"runtime"
	"testing"
)

func TestCallHook(t *testing.T) {
	for _, c := range []struct {
		hook func() error
		want string
	}{
		{func() error { return nil }, ""},
		{func() error { return errors.New("closed") }, "*errors.errorString: closed"},
		{func() error { panic("boom") }, "panic: boom"},
		{func() error { runtime.Goexit(); return nil }, "called runtime.Goexit"},
	} {
		if got := callHook(&fakeT{}, c.hook); got != c.want {
			t.Errorf("%q, want %q", got, c.want)
		}
	}
}
