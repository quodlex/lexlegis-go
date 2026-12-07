package lexlegis

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/gen"
)

func TestRandomChooser(t *testing.T) {
	actions, err := validate("l", []ActionDef{
		Action("a", nil, func() {}),
		Action("b", nil, func() {}),
		Action("c", inputs(gen.Int(1, 1), gen.Choice([]string{"x"})), func(int, string) {}),
	})
	if err != nil {
		t.Fatal(err)
	}
	available := make([]candidate, 0, len(actions))
	for i, a := range actions {
		lists, _ := a.available(new(string))
		available = append(available, candidate{index: i, lists: lists})
	}
	choose := randomChooser(rand.NewPCG(1, 0))
	var count [3]int
	for range 30000 {
		pick, args, _ := choose(actions, available)
		count[pick]++
		if pick == 2 && (args[0].n != 1 || args[1].value(available[2].lists[1]).String() != "x") {
			t.Fatal("arguments out of order")
		}
	}
	for _, n := range count {
		if n < 9500 || n > 10500 {
			t.Errorf("counts %v, want about 10000 each", count)
		}
	}
}

// The values of a seed are fixed. A change of them needs a release note.
func TestFixedDrawSequence(t *testing.T) {
	actions, err := validate("l", []ActionDef{
		Action("a", inputs(gen.Int(-100, 100), gen.Bool()), func(int, bool) {}),
		Action("b", inputs(gen.String(), gen.Choice([]string{"x", "y", "z"})), func(string, string) {}),
	})
	if err != nil {
		t.Fatal(err)
	}
	available := make([]candidate, 0, len(actions))
	for i, a := range actions {
		lists, _ := a.available(new(string))
		available = append(available, candidate{index: i, lists: lists})
	}
	choose := randomChooser(rand.NewPCG(1, 0))
	got := make([]string, 0, 6)
	for range 6 {
		pick, args, _ := choose(actions, available)
		var step strings.Builder
		step.WriteString(actions[pick].name)
		for i, a := range args {
			fmt.Fprintf(&step, " %#v", a.value(available[pick].lists[i]).Interface())
		}
		got = append(got, step.String())
	}
	want := []string{
		`b "nAOmjJDkN()éE2SQ(=j" "y"`, `b "R'&m\r4d*$vT\x1bQ-&ZQ|\"F" "z"`, `b "2H2>s\x00F'" "x"`,
		"a 39 false", "a 79 false", `b "]?ueVYo;fa*>\n!#b7k7rX.F|^KpkF" "z"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("%#v", got)
	}
}
