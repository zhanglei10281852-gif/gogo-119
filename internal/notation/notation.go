// Package notation reads and applies place notation.
//
// A change takes one row to the next, and the only thing it can do is swap bells that are
// next to each other. Place notation therefore says which bells did not swap: 16 on six
// bells means the bells in the first and sixth places stayed where they were and the other
// four swapped in pairs, and x means every bell swapped. That is the whole language, and it
// carries one rule that has to be enforced rather than assumed. The bells that do not make
// a place have to pair off with their neighbours, so between any two places, and at either
// end, there must be an even number of bells. A notation that breaks the rule does not
// describe a change at all: applying it leaves a bell with nobody to swap with, and what
// comes out is not a permutation of what went in.
package notation

import (
	"fmt"
	"sort"
	"strings"

	"Belfry/internal/row"
)

// Change is one change, given by the places made, in increasing order. A change with no
// places is a cross, in which every bell swaps.
type Change []int

// Cross returns the change in which every bell swaps.
func Cross() Change { return Change{} }

// IsCross reports whether the change makes no places.
func (c Change) IsCross() bool { return len(c) == 0 }

// Places returns the places made, as a slice the caller owns.
func (c Change) Places() []int { return append([]int(nil), c...) }

// String returns the printed form of the change.
func (c Change) String() string {
	if c.IsCross() {
		return "x"
	}
	text := make([]byte, 0, len(c))
	for _, place := range c {
		symbol, err := row.Symbol(uint8(place))
		if err != nil {
			text = append(text, '?')
			continue
		}
		text = append(text, symbol)
	}
	return string(text)
}

// Validate checks that the change could take one row of the stage to another.
func (c Change) Validate(stage int) error {
	if stage < row.MinStage || stage > row.MaxStage {
		return fmt.Errorf("stage %d is outside the range %d to %d", stage, row.MinStage, row.MaxStage)
	}
	previous := 0
	for _, place := range c {
		if place < 1 || place > stage {
			return fmt.Errorf("place %d is not one of the %d places", place, stage)
		}
		if place == previous {
			return fmt.Errorf("place %d is made twice", place)
		}
		if place < previous {
			return fmt.Errorf("place %d comes after place %d", place, previous)
		}
		if (place-previous-1)%2 != 0 {
			if previous == 0 {
				return fmt.Errorf("change %s on %d: the %d bell(s) below place %d cannot pair off",
					c, stage, place-1, place)
			}
			return fmt.Errorf("change %s on %d: the %d bell(s) between place %d and place %d cannot pair off",
				c, stage, place-previous-1, previous, place)
		}
		previous = place
	}
	if (stage-previous)%2 != 0 {
		if previous == 0 {
			return fmt.Errorf("change %s: a cross needs an even stage, and %d is odd", c, stage)
		}
		return fmt.Errorf("change %s on %d: the %d bell(s) above place %d cannot pair off",
			c, stage, stage-previous, previous)
	}
	return nil
}

// Apply returns the row that follows the given row under the change.
func (c Change) Apply(r row.Row) (row.Row, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := c.Validate(r.Stage()); err != nil {
		return nil, err
	}
	made := make([]bool, r.Stage()+1)
	for _, place := range c {
		made[place] = true
	}
	out := make(row.Row, r.Stage())
	for index := 0; index < len(out); {
		if made[index+1] {
			out[index] = r[index]
			index++
			continue
		}
		out[index], out[index+1] = r[index+1], r[index]
		index += 2
	}
	return out, nil
}

// Row returns the row the change reaches from rounds, which is the permutation the change
// stands for on its own.
func (c Change) Row(stage int) (row.Row, error) {
	rounds, err := row.Rounds(stage)
	if err != nil {
		return nil, err
	}
	return c.Apply(rounds)
}

// ParseChange reads one change, either a cross or a list of places.
func ParseChange(text string, stage int) (Change, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("a change needs either a cross or a place")
	}
	if trimmed == "x" || trimmed == "X" || trimmed == "-" {
		out := Cross()
		if err := out.Validate(stage); err != nil {
			return nil, err
		}
		return out, nil
	}
	places := make([]int, 0, len(trimmed))
	for index := 0; index < len(trimmed); index++ {
		bell, err := row.ParseBell(trimmed[index])
		if err != nil {
			return nil, fmt.Errorf("change %q: %w", trimmed, err)
		}
		places = append(places, int(bell))
	}
	sort.Ints(places)
	out := Change(places)
	if err := out.Validate(stage); err != nil {
		return nil, err
	}
	return out, nil
}

// Parse reads a whole place notation into the changes it stands for.
//
// The notation is a list of changes. A cross is written x or -, and it separates the
// changes around it; anywhere else a full stop separates them. A comma splits the notation
// into blocks that are read in turn. A block written with a leading ampersand is
// palindromic: the changes given are followed by the same changes backwards with the last
// one left out, which is how a method whose lead is symmetric about its half lead is
// usually written down. A leading plus sign says the block is exactly as written.
func Parse(text string, stage int) ([]Change, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("a place notation needs at least one change")
	}
	out := []Change{}
	for number, part := range strings.Split(trimmed, ",") {
		block := strings.TrimSpace(part)
		palindromic := false
		switch {
		case strings.HasPrefix(block, "&"):
			palindromic = true
			block = block[1:]
		case strings.HasPrefix(block, "+"):
			block = block[1:]
		}
		changes, err := parseBlock(block, stage)
		if err != nil {
			return nil, fmt.Errorf("block %d of %q: %w", number+1, trimmed, err)
		}
		if palindromic {
			changes = palindrome(changes)
		}
		out = append(out, changes...)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("place notation %q holds no change", trimmed)
	}
	return out, nil
}

// parseBlock reads a comma free run of changes.
func parseBlock(text string, stage int) ([]Change, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("holds no change")
	}
	out := []Change{}
	pending := strings.Builder{}
	flush := func() error {
		if pending.Len() == 0 {
			return nil
		}
		change, err := ParseChange(pending.String(), stage)
		pending.Reset()
		if err != nil {
			return err
		}
		out = append(out, change)
		return nil
	}
	for index := 0; index < len(trimmed); index++ {
		character := trimmed[index]
		switch character {
		case 'x', 'X', '-':
			if err := flush(); err != nil {
				return nil, err
			}
			cross := Cross()
			if err := cross.Validate(stage); err != nil {
				return nil, err
			}
			out = append(out, cross)
		case '.':
			if err := flush(); err != nil {
				return nil, err
			}
		case ' ', '\t':
			if err := flush(); err != nil {
				return nil, err
			}
		default:
			pending.WriteByte(character)
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("holds no change")
	}
	return out, nil
}

// palindrome returns the changes followed by the same changes backwards with the last one
// left out, which is what an ampersand asks for.
func palindrome(changes []Change) []Change {
	out := make([]Change, 0, 2*len(changes))
	out = append(out, changes...)
	for index := len(changes) - 2; index >= 0; index-- {
		out = append(out, changes[index])
	}
	return out
}

// Format renders a list of changes, putting a full stop only where one is needed.
func Format(changes []Change) string {
	var text strings.Builder
	for index, change := range changes {
		if change.IsCross() {
			text.WriteString("-")
			continue
		}
		if index > 0 && !changes[index-1].IsCross() {
			text.WriteString(".")
		}
		text.WriteString(change.String())
	}
	return text.String()
}

// IsPalindromic reports whether the changes read the same backwards once the last one is
// set aside, which is the symmetry an ampersand stands for.
func IsPalindromic(changes []Change) bool {
	if len(changes) < 2 {
		return len(changes) == 1
	}
	body := changes[:len(changes)-1]
	for left, right := 0, len(body)-1; left < right; left, right = left+1, right-1 {
		if Format([]Change{body[left]}) != Format([]Change{body[right]}) {
			return false
		}
	}
	return true
}

// Apply runs a list of changes over a row and returns the rows they reach, not including
// the row it started from.
func Apply(changes []Change, start row.Row) ([]row.Row, error) {
	if len(changes) == 0 {
		return nil, fmt.Errorf("no change was given")
	}
	if err := start.Validate(); err != nil {
		return nil, err
	}
	out := make([]row.Row, 0, len(changes))
	current := start.Clone()
	for number, change := range changes {
		next, err := change.Apply(current)
		if err != nil {
			return nil, fmt.Errorf("change %d of %d: %w", number+1, len(changes), err)
		}
		out = append(out, next)
		current = next
	}
	return out, nil
}

// Product returns the row a list of changes reaches from rounds, which is the permutation
// the whole list stands for.
func Product(changes []Change, stage int) (row.Row, error) {
	rounds, err := row.Rounds(stage)
	if err != nil {
		return nil, err
	}
	rows, err := Apply(changes, rounds)
	if err != nil {
		return nil, err
	}
	return rows[len(rows)-1], nil
}

// Describe renders a list of changes for a report.
func Describe(changes []Change, stage int) string {
	crosses := 0
	places := 0
	for _, change := range changes {
		if change.IsCross() {
			crosses++
			continue
		}
		places += len(change)
	}
	return fmt.Sprintf("%d change(s) on %d, %d cross(es), %d place(s) made, %s",
		len(changes), stage, crosses, places, Format(changes))
}
