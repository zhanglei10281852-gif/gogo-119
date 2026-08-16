// Package truth checks a block of rows for repeats.
//
// A touch is true when no row in it is rung twice, and that is the one property a
// composition has to have before anything else about it is worth discussing. It is also the
// property that is easiest to get wrong by an off by one, because the row a block starts
// from and the row it comes round to are the same row, and whether that row belongs to the
// block decides whether a perfectly good plain course reports itself false. The convention
// here is that a block holds the rows that were rung after the row it started from, so a
// plain course ends with rounds and holds it exactly once.
package truth

import (
	"fmt"
	"sort"

	"Belfry/internal/row"
)

// Block is a run of rows in the order they were rung.
type Block []row.Row

// Validate checks that the block is made of rows of one stage.
func (b Block) Validate() error {
	if len(b) == 0 {
		return fmt.Errorf("a block needs at least one row")
	}
	stage := b[0].Stage()
	for number, current := range b {
		if err := current.Validate(); err != nil {
			return fmt.Errorf("row %d of the block: %w", number+1, err)
		}
		if current.Stage() != stage {
			return fmt.Errorf("row %d of the block is on %d bells and the block is on %d",
				number+1, current.Stage(), stage)
		}
	}
	return nil
}

// Stage is how many bells the block is on.
func (b Block) Stage() int {
	if len(b) == 0 {
		return 0
	}
	return b[0].Stage()
}

// Length is how many rows the block holds.
func (b Block) Length() int { return len(b) }

// Counts returns how many times each row appears, keyed by the printed row.
func (b Block) Counts() map[string]int {
	out := map[string]int{}
	for _, current := range b {
		out[current.String()]++
	}
	return out
}

// Distinct is how many different rows the block holds.
func (b Block) Distinct() int { return len(b.Counts()) }

// Repeat is one row that the block rings more than once.
type Repeat struct {
	Row   string
	Times int
	// First and Second are the positions of the first two times it was rung, counting
	// from one, which is what a composer needs in order to find the join.
	First  int
	Second int
}

// Repeats returns the rows the block rings more than once, worst first and then in row
// order, so that the same block always reports the same list.
func (b Block) Repeats() []Repeat {
	first := map[string]int{}
	second := map[string]int{}
	counts := map[string]int{}
	for index, current := range b {
		text := current.String()
		counts[text]++
		switch counts[text] {
		case 1:
			first[text] = index + 1
		case 2:
			second[text] = index + 1
		}
	}
	out := []Repeat{}
	for text, times := range counts {
		if times < 2 {
			continue
		}
		out = append(out, Repeat{
			Row: text, Times: times, First: first[text], Second: second[text],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Times != out[j].Times {
			return out[i].Times > out[j].Times
		}
		return out[i].Row < out[j].Row
	})
	return out
}

// IsTrue reports whether no row is rung twice.
func (b Block) IsTrue() bool { return len(b) == b.Distinct() }

// ComesRound reports whether the block finishes in rounds.
func (b Block) ComesRound() bool {
	if len(b) == 0 {
		return false
	}
	return b[len(b)-1].IsRounds()
}

// HoldsRounds counts how many times rounds is rung.
func (b Block) HoldsRounds() int {
	count := 0
	for _, current := range b {
		if current.IsRounds() {
			count++
		}
	}
	return count
}

// Factorial returns how many rows a stage has, which is how long an extent is.
func Factorial(stage int) (int, error) {
	if stage < row.MinStage || stage > row.MaxStage {
		return 0, fmt.Errorf("stage %d is outside the range %d to %d", stage, row.MinStage, row.MaxStage)
	}
	if stage > 10 {
		return 0, fmt.Errorf("an extent on %d bells is longer than this tool counts", stage)
	}
	out := 1
	for factor := 2; factor <= stage; factor++ {
		out *= factor
	}
	return out, nil
}

// IsExtent reports whether the block rings every row of its stage exactly once.
func (b Block) IsExtent() (bool, error) {
	if err := b.Validate(); err != nil {
		return false, err
	}
	total, err := Factorial(b.Stage())
	if err != nil {
		return false, err
	}
	return b.IsTrue() && len(b) == total, nil
}

// Parity counts the rows of each parity. A change that swaps an odd number of pairs takes
// an even row to an odd one and an odd row to an even one, and a change that swaps an even
// number of pairs leaves the parity alone, so the split between the two says something about
// the changes the block was rung with rather than about the rows themselves.
func (b Block) Parity() (int, int) {
	even, odd := 0, 0
	for _, current := range b {
		if current.IsEven() {
			even++
			continue
		}
		odd++
	}
	return even, odd
}

// Summary is what a report says about a block.
type Summary struct {
	Rows     int
	Stage    int
	Distinct int
	// Repeated is how many different rows appear more than once, and RepeatedRows how many
	// rows of the block are the second or later ringing of a row.
	Repeated     int
	RepeatedRows int
	// Worst is the row rung most often, and WorstTimes how often.
	Worst      string
	WorstTimes int
	True       bool
	ComesRound bool
	Rounds     int
	Extent     int
	IsExtent   bool
	Even       int
	Odd        int
}

// Summarise works out what a report says about a block.
func Summarise(b Block) (Summary, error) {
	if err := b.Validate(); err != nil {
		return Summary{}, err
	}
	out := Summary{
		Rows:       len(b),
		Stage:      b.Stage(),
		Distinct:   b.Distinct(),
		True:       b.IsTrue(),
		ComesRound: b.ComesRound(),
		Rounds:     b.HoldsRounds(),
	}
	out.Even, out.Odd = b.Parity()
	repeats := b.Repeats()
	out.Repeated = len(repeats)
	for _, repeat := range repeats {
		out.RepeatedRows += repeat.Times - 1
	}
	if len(repeats) > 0 {
		out.Worst = repeats[0].Row
		out.WorstTimes = repeats[0].Times
	}
	if total, err := Factorial(b.Stage()); err == nil {
		out.Extent = total
		out.IsExtent = out.True && out.Rows == total
	}
	return out, nil
}

// Describe renders the summary for a report.
func (s Summary) Describe() string {
	verdict := "false"
	if s.True {
		verdict = "true"
	}
	round := "does not come round"
	if s.ComesRound {
		round = "comes round"
	}
	return fmt.Sprintf("%d row(s) on %d, %d distinct, %s, %s",
		s.Rows, s.Stage, s.Distinct, verdict, round)
}

// Join reports whether two blocks share a row, which is what a composer asks before putting
// them end to end.
func Join(first, second Block) ([]string, error) {
	if err := first.Validate(); err != nil {
		return nil, err
	}
	if err := second.Validate(); err != nil {
		return nil, err
	}
	if first.Stage() != second.Stage() {
		return nil, fmt.Errorf("one block is on %d bells and the other on %d",
			first.Stage(), second.Stage())
	}
	held := first.Counts()
	shared := map[string]bool{}
	for _, current := range second {
		if held[current.String()] > 0 {
			shared[current.String()] = true
		}
	}
	out := make([]string, 0, len(shared))
	for text := range shared {
		out = append(out, text)
	}
	sort.Strings(out)
	return out, nil
}
