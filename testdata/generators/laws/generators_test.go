package laws_test

import (
	"math"
	"slices"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type ids []*int

type seen struct {
	negative, positive, no, yes                   bool
	empty, ascii, outside, control, first, second bool
}

type GeneratorsLaw struct {
	t    *testing.T
	seen *seen
	a, b *int
}

func (*GeneratorsLaw) Given() error { return nil }
func (l *GeneratorsLaw) Actions() []lexlegis.ActionDef {
	list := ids{l.a, l.b}
	choice := gen.Choice(list)
	list[0], list[1] = nil, nil // the generator holds a copy
	return []lexlegis.ActionDef{lexlegis.Action("take", lexlegis.Inputs{
		lexlegis.In("small", gen.Int(-3, 9)),
		lexlegis.In("one", gen.Int(4, 4)),
		lexlegis.In("full", gen.Int(math.MinInt, math.MaxInt)),
		lexlegis.In("flag", gen.Bool()),
		lexlegis.In("text", gen.String()),
		lexlegis.In("id", choice),
	}, func(small, one, full int, flag bool, text string, id *int) {
		if small < -3 || small > 9 || one != 4 {
			l.t.Error("out of range", small, one)
		}
		s := l.seen
		s.negative = s.negative || full < 0 && full != math.MinInt
		s.positive = s.positive || full > 0 && full != math.MaxInt
		s.yes = s.yes || flag
		s.no = s.no || !flag
		if !utf8.ValidString(text) || utf8.RuneCountInString(text) > 32 {
			l.t.Errorf("bad string %q", text)
		}
		s.empty = s.empty || text == ""
		s.ascii = s.ascii || slices.ContainsFunc([]rune(text), func(r rune) bool { return r >= ' ' && r <= '~' })
		s.outside = s.outside || slices.ContainsFunc([]rune(text), func(r rune) bool { return r > unicode.MaxASCII })
		s.control = s.control || slices.ContainsFunc([]rune(text), unicode.IsControl)
		if id != l.a && id != l.b {
			l.t.Error("not an element of the list")
		}
		s.first = s.first || id == l.a
		s.second = s.second || id == l.b
	})}
}
func (*GeneratorsLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestGeneratorsLaw(t *testing.T) {
	var got seen
	a, b := new(int), new(int)
	lexlegis.Run(t, func() *GeneratorsLaw { return &GeneratorsLaw{t: t, seen: &got, a: a, b: b} })
	want := seen{true, true, true, true, true, true, true, true, true, true}
	if got != want {
		t.Errorf("seen %+v", got)
	}
}
