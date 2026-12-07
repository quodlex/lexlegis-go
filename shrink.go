package lexlegis

import (
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/quodlex/lexlegis-go/internal/draw"
	"github.com/quodlex/lexlegis-go/internal/wrap"
)

const maxCandidates = 1000

// tryFunc runs one candidate. If the run gave the same failure, accepted is true
// and ran holds the steps that ran. stop means that no further candidate may run.
type tryFunc func(candidate []recorded) (ran []recorded, accepted, stop bool)

// shrinker makes a failing list of steps smaller (ADR 0003). It uses no random
// numbers and does no input or output.
type shrinker struct {
	run      tryFunc
	seen     map[[sha256.Size]byte]bool
	steps    []recorded // the smallest list that gave the failure
	runs     int
	accepted int
	done     bool // the limit is reached, or run asked to stop
}

func shrink(steps []recorded, run tryFunc) {
	s := &shrinker{steps: steps, run: run, seen: map[[sha256.Size]byte]bool{}}
	for before := -1; before != s.accepted && !s.done; {
		before = s.accepted
		s.removeBlocks()
		s.smallerValues()
		s.lowerPairs()
	}
}

// try runs a candidate that did not run before.
func (s *shrinker) try(candidate []recorded) bool {
	key := sha256.Sum256(fmt.Appendf(nil, "%#v", candidate))
	switch {
	case s.done || s.seen[key]:
		return false
	case s.runs == maxCandidates:
		s.done = true
		return false
	}
	s.seen[key] = true
	s.runs++
	ran, accepted, stop := s.run(candidate)
	s.done = stop
	if accepted {
		s.steps = ran
		s.accepted++
	}
	return accepted
}

// removeBlocks removes blocks of steps, large blocks first.
func (s *shrinker) removeBlocks() {
	for size := len(s.steps); size > 0; size /= 2 {
		for i := 0; i < len(s.steps) && !s.done; {
			if !s.try(slices.Concat(s.steps[:i], s.steps[min(i+size, len(s.steps)):])) {
				i += size
			}
		}
	}
}

// position names one input value of the current steps.
type position struct{ step, input int }

func (s *shrinker) at(p position) arg { return s.steps[p.step].args[p.input] }

// set tries the current steps with other values. shorter means that the
// accepted candidate ran fewer steps, so positions are no longer valid.
func (s *shrinker) set(values map[position]arg) (accepted, shorter bool) {
	n := len(s.steps)
	candidate := slices.Clone(s.steps)
	for p, v := range values {
		args := slices.Clone(candidate[p.step].args)
		args[p.input] = v
		candidate[p.step].args = args
	}
	accepted = s.try(candidate)
	return accepted, accepted && len(s.steps) < n
}

// smallerValues makes one value at a time smaller, in step and input order.
func (s *shrinker) smallerValues() {
	//nolint:intrange // the bound changes while the loop runs, because a candidate can shorten the steps.
	for step := 0; step < len(s.steps); step++ {
		for input := 0; step < len(s.steps) && input < len(s.steps[step].args) && !s.done; {
			// After a shorter candidate, start again at the same position.
			if !s.smallerValue(position{step: step, input: input}) {
				input++
			}
		}
	}
}

// smallerValue reports whether it stopped because the steps became fewer.
func (s *shrinker) smallerValue(p position) bool {
	v := s.at(p)
	set := func(v arg) (bool, bool) { return s.set(map[position]arg{p: v}) }
	switch v.kind {
	case draw.KindBool:
		if v.b {
			v.b = false
			_, shorter := set(v)
			return shorter
		}
	case draw.KindString:
		return s.shorterString(p)
	case draw.KindNone, draw.KindInt, draw.KindFixed, draw.KindComputed:
		return s.nearerTarget(p)
	}
	return false
}

// target is the smallest value of an int or of a choice position.
func (a arg) target() int {
	if a.choice() {
		return 0
	}
	return min(max(0, a.min), a.max)
}

// distance is from the target to the value. It cannot overflow.
func (a arg) distance() uint64 {
	if t := a.target(); a.n < t {
		return wrap.Uint(t) - wrap.Uint(a.n)
	}
	return wrap.Uint(a.n) - wrap.Uint(a.target())
}

// nearerTarget tries the target, then bisects the distance on the same side.
func (s *shrinker) nearerTarget(p position) bool {
	v := s.at(p)
	target, below := v.target(), v.n < v.target()
	lo, hi := uint64(0), v.distance()
	if hi == 0 {
		return false
	}
	at := func(distance uint64) (bool, bool) {
		if below {
			distance = -distance
		}
		v.n = wrap.Int(wrap.Uint(target) + distance)
		return s.set(map[position]arg{p: v})
	}
	if accepted, shorter := at(0); accepted {
		return shorter
	}
	for hi-lo > 1 && !s.done {
		mid := lo + (hi-lo)>>1
		accepted, shorter := at(mid)
		switch {
		case shorter:
			return true
		case accepted:
			hi = mid
		default:
			lo = mid
		}
	}
	return false
}

// shorterString tries the empty string, then removes blocks of runes.
func (s *shrinker) shorterString(p position) bool {
	v := s.at(p)
	runes := []rune(v.s)
	if len(runes) == 0 {
		return false
	}
	set := func(text []rune) (bool, bool) {
		v.s = string(text)
		return s.set(map[position]arg{p: v})
	}
	if accepted, shorter := set(nil); accepted {
		return shorter
	}
	for size := len(runes) >> 1; size > 0; size /= 2 {
		for i := 0; i < len(runes) && !s.done; {
			rest := slices.Concat(runes[:i], runes[min(i+size, len(runes)):])
			accepted, shorter := set(rest)
			switch {
			case shorter:
				return true
			case accepted:
				runes = rest
			default:
				i += size
			}
		}
	}
	return false
}

// lowerPairs lowers two gen.Int values by the same amount, for every pair.
func (s *shrinker) lowerPairs() {
	for s.lowerPairsOnce() {
	}
}

// lowerPairsOnce reports whether it stopped because the steps became fewer.
func (s *shrinker) lowerPairsOnce() bool {
	var ints []position
	for i, step := range s.steps {
		for j, a := range step.args {
			if a.kind == draw.KindInt {
				ints = append(ints, position{step: i, input: j})
			}
		}
	}
	for i, first := range ints {
		for _, second := range ints[i+1:] {
			if s.done {
				return false
			}
			if s.lowerPair(first, second) {
				return true
			}
		}
	}
	return false
}

// lowerPair moves both values in the direction that makes the first smaller.
func (s *shrinker) lowerPair(first, second position) bool {
	for {
		x, y := s.at(first), s.at(second)
		down := x.n > x.target()
		room := wrap.Uint(y.max) - wrap.Uint(y.n)
		if down {
			room = wrap.Uint(y.n) - wrap.Uint(y.min)
		}
		shorter, again := s.lowerBy(first, second, down, min(x.distance(), room))
		if !again {
			return shorter
		}
	}
}

// lowerBy tries to move both values by d, then by half of d, and so on. shorter reports
// that the steps became fewer. again reports that a move was accepted, so the caller
// must compute the amount again from the new values.
func (s *shrinker) lowerBy(first, second position, down bool, d uint64) (shorter, again bool) {
	x, y := s.at(first), s.at(second)
	for ; d != 0 && !s.done; d /= 2 {
		amount := d
		if down {
			amount = -d
		}
		movedX, movedY := x, y
		movedX.n = wrap.Int(wrap.Uint(x.n) + amount)
		movedY.n = wrap.Int(wrap.Uint(y.n) + amount)
		accepted, shorter := s.set(map[position]arg{first: movedX, second: movedY})
		if shorter {
			return true, false
		}
		if accepted {
			return false, true
		}
	}
	return false, false
}
