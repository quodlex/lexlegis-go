package lexlegis

import (
	"strings"
	"testing"
)

// baseLaw makes a type a Law.
type baseLaw struct{}

func (baseLaw) Given() error         { return nil }
func (baseLaw) Actions() []ActionDef { return nil }
func (baseLaw) Check(*C)             {}

// The types below are inspected by reflection, so no Go code reads their embedded
// fields or calls their methods.
//
//nolint:unused // see the comment above.
type (
	wrongRejections struct{ baseLaw }
	wrongRuns       struct{ baseLaw }
	wrongMax        struct{ baseLaw }
	wrongBefore     struct{ baseLaw }
	wrongAfter      struct{ baseLaw }

	valueRuns   struct{ baseLaw }
	pointerBase struct{}
	promoted    struct {
		baseLaw
		*pointerBase
	}
	allCorrect struct{ baseLaw }

	hookA     struct{}
	hookB     struct{}
	ambiguous struct {
		baseLaw
		hookA
		hookB
	}
	wrapA     struct{ hookA }
	wrapB     struct{ hookB }
	deeplyTwo struct {
		baseLaw
		wrapA
		wrapB
	}
	resolved struct {
		baseLaw
		hookA
		hookB
	}

	Loop struct {
		*Loop

		Name string
	}
	selfEmbed struct {
		baseLaw
		Loop
	}

	fieldOnly struct {
		baseLaw

		Runs int
	}
	runsBase   struct{}
	fieldHides struct {
		baseLaw
		runsBase

		Runs int
	}
	holder    struct{ Runs int }
	deepHides struct {
		baseLaw
		holder
		wrapRuns
	}
	wrapRuns     struct{ runsBase }
	hiddenInFace struct {
		baseLaw
		runLimit
		holder
	}
)

func (*wrongRejections) Rejections() error { return nil }
func (*wrongRuns) Runs() int64             { return 0 }
func (*wrongMax) MaxActions(int) int       { return 0 }
func (*wrongBefore) BeforeRun()            {}
func (wrongAfter) AfterRun() bool          { return false }

func (valueRuns) Runs() int             { return 1 }
func (*pointerBase) BeforeRun() error   { return nil }
func (*allCorrect) Rejections() []error { return nil }
func (*allCorrect) Runs() int           { return 1 }
func (*allCorrect) MaxActions() int     { return 1 }
func (*allCorrect) BeforeRun() error    { return nil }
func (*allCorrect) AfterRun() error     { return nil }

func (hookA) BeforeRun() error     { return nil } //nolint:unused // inspected by reflection.
func (*hookB) BeforeRun() error    { return nil } //nolint:unused // inspected by reflection.
func (*resolved) BeforeRun() error { return nil }
func (runsBase) Runs() int         { return 1 } //nolint:unused // inspected by reflection.

func TestInspectLawOptionalMethods(t *testing.T) {
	tests := []struct {
		name    string
		inspect func() (string, error)
		want    []string // parts of the message, none: no error
	}{
		{"wrong Rejections", inspectLaw[*wrongRejections], []string{"wrong_rejections", "Rejections() []error"}},
		{"wrong Runs", inspectLaw[*wrongRuns], []string{"Runs() int"}},
		{"wrong MaxActions", inspectLaw[*wrongMax], []string{"MaxActions() int"}},
		{"wrong BeforeRun", inspectLaw[*wrongBefore], []string{"BeforeRun() error"}},
		{"wrong AfterRun", inspectLaw[*wrongAfter], []string{"AfterRun() error"}},
		{"value receiver", inspectLaw[*valueRuns], nil},
		{"promoted from an embedded pointer", inspectLaw[*promoted], nil},
		{"all five", inspectLaw[*allCorrect], nil},
		{"ambiguous", inspectLaw[*ambiguous], []string{"ambiguous", "BeforeRun", "on the law type"}},
		{"ambiguous deeper", inspectLaw[*deeplyTwo], []string{"deeply_two", "BeforeRun", "on the law type"}},
		{"resolved on the law", inspectLaw[*resolved], nil},
		{"embeds itself", inspectLaw[*selfEmbed], nil},
		{"field without a method", inspectLaw[*fieldOnly], nil},
		{"own field hides", inspectLaw[*fieldHides], []string{"Runs", "rename the field"}},
		{"embedded field makes ambiguous", inspectLaw[*deepHides], []string{"Runs", "on the law type"}},
		{"embedded interface is hidden", inspectLaw[*hiddenInFace], []string{"Runs", "on the law type"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.inspect()
			wantError(t, err, tt.want)
		})
	}
}

// wantError checks a configuration error that holds each part, or no error
// if there is no part.
func wantError(t *testing.T, err error, parts []string) {
	t.Helper()
	if len(parts) == 0 {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("no error, want one with %q", parts)
	}
	if !strings.HasPrefix(err.Error(), "lexlegis: configuration error: ") {
		t.Errorf("message %q has no prefix", err)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("message %q does not hold %q", err, p)
		}
	}
}
