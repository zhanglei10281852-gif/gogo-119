// Package row holds a row and the arithmetic of rows.
//
// A row is the order in which the bells struck once: on six bells 142635 says the
// treble struck first, the fourth second, and so on. Every row is a permutation of the
// bells, and that is not a detail. A row with a bell missing or a bell struck twice is
// not a row at all, and it cannot be recognised later: it will still print, it will still
// compare, it will still be counted, and every conclusion drawn from the block that holds
// it is wrong. So a row is checked when it is made, and nothing here hands out a slice
// that the caller does not own.
package row

import (
	"fmt"
	"strings"
)

// The stages this package works over. Three is the smallest number of bells that has more
// than one row worth naming, and sixteen is where the printable symbols run out.
const (
	MinStage = 3
	MaxStage = 16
)

// symbols are the printed characters of the bells, in order from the treble.
const symbols = "1234567890ETABCD"

// Symbol returns the character a bell is printed as.
func Symbol(bell uint8) (byte, error) {
	if bell < 1 || int(bell) > MaxStage {
		return 0, fmt.Errorf("bell %d is outside the range 1 to %d", bell, MaxStage)
	}
	return symbols[bell-1], nil
}

// ParseBell returns the bell a character stands for, accepting either case of the letters.
func ParseBell(symbol byte) (uint8, error) {
	upper := symbol
	if upper >= 'a' && upper <= 'z' {
		upper -= 'a' - 'A'
	}
	if index := strings.IndexByte(symbols, upper); index >= 0 {
		return uint8(index + 1), nil
	}
	return 0, fmt.Errorf("%q is not a bell; the bells are %s", string(symbol), symbols)
}

// Row is one row: the bells in the order they struck.
type Row []uint8

// Rounds returns the row the bells start and finish in.
func Rounds(stage int) (Row, error) {
	if stage < MinStage || stage > MaxStage {
		return nil, fmt.Errorf("stage %d is outside the range %d to %d", stage, MinStage, MaxStage)
	}
	out := make(Row, stage)
	for index := range out {
		out[index] = uint8(index + 1)
	}
	return out, nil
}

// Backrounds returns rounds struck backwards, the row the bells are furthest from.
func Backrounds(stage int) (Row, error) {
	out, err := Rounds(stage)
	if err != nil {
		return nil, err
	}
	for left, right := 0, len(out)-1; left < right; left, right = left+1, right-1 {
		out[left], out[right] = out[right], out[left]
	}
	return out, nil
}

// Parse reads a row from its printed form.
func Parse(text string) (Row, error) {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, fmt.Errorf("a row needs at least one bell")
	}
	out := make(Row, 0, len(trimmed))
	for index := 0; index < len(trimmed); index++ {
		bell, err := ParseBell(trimmed[index])
		if err != nil {
			return nil, fmt.Errorf("row %q at position %d: %w", trimmed, index+1, err)
		}
		out = append(out, bell)
	}
	if err := out.Validate(); err != nil {
		return nil, fmt.Errorf("row %q: %w", trimmed, err)
	}
	return out, nil
}

// String returns the printed form of the row.
func (r Row) String() string {
	var text strings.Builder
	for _, bell := range r {
		symbol, err := Symbol(bell)
		if err != nil {
			text.WriteByte('?')
			continue
		}
		text.WriteByte(symbol)
	}
	return text.String()
}

// Stage is how many bells the row holds.
func (r Row) Stage() int { return len(r) }

// Validate checks that the row is a permutation of the bells of its stage. A row that
// fails this is not a row, and the difference matters: a block full of near rows counts,
// prints and compares exactly like a block of rows.
func (r Row) Validate() error {
	if len(r) < MinStage || len(r) > MaxStage {
		return fmt.Errorf("a row of %d bell(s) is outside the range %d to %d",
			len(r), MinStage, MaxStage)
	}
	seen := make([]bool, len(r)+1)
	for place, bell := range r {
		if bell < 1 || int(bell) > len(r) {
			return fmt.Errorf("bell %d in place %d is not one of the %d bells", bell, place+1, len(r))
		}
		if seen[bell] {
			return fmt.Errorf("bell %d appears twice", bell)
		}
		seen[bell] = true
	}
	return nil
}

// Clone returns an independent copy.
func (r Row) Clone() Row { return append(Row(nil), r...) }

// Equal reports whether two rows hold the same bells in the same order.
func (r Row) Equal(other Row) bool {
	if len(r) != len(other) {
		return false
	}
	for index := range r {
		if r[index] != other[index] {
			return false
		}
	}
	return true
}

// IsRounds reports whether the bells are in order.
func (r Row) IsRounds() bool {
	for index, bell := range r {
		if int(bell) != index+1 {
			return false
		}
	}
	return len(r) > 0
}

// PlaceOf returns the place a bell struck in, counting from one.
func (r Row) PlaceOf(bell uint8) (int, error) {
	for place, current := range r {
		if current == bell {
			return place + 1, nil
		}
	}
	return 0, fmt.Errorf("bell %d is not in %s", bell, r)
}

// BellAt returns the bell that struck in a place, counting from one.
func (r Row) BellAt(place int) (uint8, error) {
	if place < 1 || place > len(r) {
		return 0, fmt.Errorf("place %d is not one of the %d places", place, len(r))
	}
	return r[place-1], nil
}

// Permute rearranges the row by another row, which is how one row follows from another:
// if p says which place each bell moves to, the bell that strikes in place i of the result
// is the bell that struck in place p[i] of the row.
func (r Row) Permute(p Row) (Row, error) {
	if len(r) != len(p) {
		return nil, fmt.Errorf("cannot permute a row of %d by a row of %d", len(r), len(p))
	}
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("permutation: %w", err)
	}
	out := make(Row, len(r))
	for index, place := range p {
		out[index] = r[place-1]
	}
	return out, nil
}

// Inverse returns the row that undoes this one.
func (r Row) Inverse() Row {
	out := make(Row, len(r))
	for place, bell := range r {
		if bell >= 1 && int(bell) <= len(r) {
			out[bell-1] = uint8(place + 1)
		}
	}
	return out
}

// Cycles returns the cycle structure of the row, each cycle starting at its lowest bell
// and the cycles in order of that bell. A bell that stayed where it was makes a cycle of
// one, because a reader counting bells wants them all accounted for.
func (r Row) Cycles() [][]uint8 {
	seen := make([]bool, len(r)+1)
	out := [][]uint8{}
	for start := 1; start <= len(r); start++ {
		if seen[start] {
			continue
		}
		cycle := []uint8{}
		for current := uint8(start); !seen[current]; current = r[current-1] {
			seen[current] = true
			cycle = append(cycle, current)
		}
		out = append(out, cycle)
	}
	return out
}

// Order is how many times the row has to be applied to rounds to come back to rounds.
func (r Row) Order() int {
	out := 1
	for _, cycle := range r.Cycles() {
		out = out / gcd(out, len(cycle)) * len(cycle)
	}
	return out
}

// gcd returns the greatest common divisor.
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// IsEven reports whether the row is an even permutation of rounds, which is to say it
// takes an even number of swaps of neighbours to get there.
func (r Row) IsEven() bool {
	swaps := 0
	for _, cycle := range r.Cycles() {
		swaps += len(cycle) - 1
	}
	return swaps%2 == 0
}

// Compare orders two rows, shorter first and then by the bells.
func Compare(a, b Row) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	for index := range a {
		if a[index] != b[index] {
			if a[index] < b[index] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Distance is how many places the bells of one row have to move to reach another, counted
// as the sum over the bells, which is a plain way to say how far apart two rows are.
func Distance(a, b Row) (int, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("cannot compare a row of %d with a row of %d", len(a), len(b))
	}
	if err := a.Validate(); err != nil {
		return 0, err
	}
	if err := b.Validate(); err != nil {
		return 0, err
	}
	total := 0
	for bell := 1; bell <= len(a); bell++ {
		left, err := a.PlaceOf(uint8(bell))
		if err != nil {
			return 0, err
		}
		right, err := b.PlaceOf(uint8(bell))
		if err != nil {
			return 0, err
		}
		if left > right {
			total += left - right
		} else {
			total += right - left
		}
	}
	return total, nil
}

// Describe renders the row and its structure for a report.
func (r Row) Describe() string {
	parts := make([]string, 0, len(r))
	for _, cycle := range r.Cycles() {
		text := make([]byte, 0, len(cycle))
		for _, bell := range cycle {
			symbol, err := Symbol(bell)
			if err != nil {
				symbol = '?'
			}
			text = append(text, symbol)
		}
		parts = append(parts, "("+string(text)+")")
	}
	parity := "odd"
	if r.IsEven() {
		parity = "even"
	}
	return fmt.Sprintf("%s on %d, %s, order %d, cycles %s",
		r, r.Stage(), parity, r.Order(), strings.Join(parts, ""))
}
