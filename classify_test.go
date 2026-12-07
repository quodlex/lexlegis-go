package lexlegis

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

type nilPanicsError struct{ s string }

func (e *nilPanicsError) Error() string { return e.s }

func TestClassify(t *testing.T) {
	failed := &C{}
	failed.Errorf("bad")
	tests := []struct {
		name    string
		o       outcome
		check   *C
		skipped bool
		reason  string
		message string
	}{
		{"panic wins over a failure", outcome{panicValue: "boom"}, failed, false, "error", "check: panic: boom"},
		{"exit after a failure", outcome{}, failed, false, "check", "bad"},
		{"exit", outcome{}, &C{}, false, "error", "check: the code called runtime.Goexit, for example through FailNow or Fatal of the outer *testing.T"},
		{"skip", outcome{}, failed, true, "", ""},
	}
	for _, tt := range tests {
		f, err := classify(tt.o, "check", tt.check, tt.skipped)
		if tt.skipped {
			if f != nil || !errors.Is(err, errDidNotRun) {
				t.Errorf("%s: %v %v", tt.name, f, err)
			}
		} else if err != nil || f.reason != tt.reason || f.message != tt.message {
			t.Errorf("%s: %v %v", tt.name, f, err)
		}
	}
}

func TestErrorText(t *testing.T) {
	var p *nilPanicsError
	if got := errorText(p); got != "*lexlegis.nilPanicsError: <nil>" {
		t.Error(got)
	}
	if got := errorText(errors.New("boom")); got != "*errors.errorString: boom" {
		t.Error(got)
	}
}

func TestRejected(t *testing.T) {
	no := errors.New("no")
	path := &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}
	tests := []struct {
		err     error
		entries []error
		want    bool
	}{
		{no, nil, false},
		{no, []error{no}, true},
		{fmt.Errorf("w: %w", no), []error{no}, true},
		{errors.Join(errors.New("x"), no), []error{no}, true},
		{errors.New("no"), []error{no}, false},
		{path, []error{RejectAs[*fs.PathError]()}, true},
		{no, []error{RejectAs[*fs.PathError]()}, false},
	}
	for i, tt := range tests {
		if got := rejected(tt.err, tt.entries); got != tt.want {
			t.Errorf("case %d: %v", i, got)
		}
	}
}

func TestReadSeed(t *testing.T) {
	fresh := func() int64 { return 42 }
	for value, want := range map[string]int64{"0": 0, "007": 7, "9223372036854775807": 1<<63 - 1} {
		got, err := readSeed("l", func(string) (string, bool) { return value, true }, fresh)
		if err != nil || got != want {
			t.Errorf("%q: %d %v", value, got, err)
		}
	}
	if got, err := readSeed("l", func(string) (string, bool) { return "", false }, fresh); got != 42 || err != nil {
		t.Error(got, err)
	}
	for _, value := range []string{"", "-1", "+5", "9223372036854775808", "0x10", "-0", "1.5", "1_000", " 1", "1 ", "\u0661"} {
		_, err := readSeed("l", func(string) (string, bool) { return value, true }, fresh)
		wantError(t, err, []string{"LEXLEGIS_SEED"})
	}
}
