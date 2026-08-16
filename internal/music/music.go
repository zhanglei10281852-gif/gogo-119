// Package music scores a block of rows for the rows people listen for.
//
// Two things get listened for. One is a named row, a row with a shape of its own: rounds,
// rounds backwards, the odd bells before the even ones. The other is a run, a handful of
// bells striking in order at one end of the row, and the end matters: a run of four at the
// back is what a listener hears, because the back bells are the heavy ones. Front and back
// are therefore counted separately, and a scorer that answers the same number for both is
// not scoring the back at all.
//
// The names and the weights below are this tool's own. They are stated here rather than
// referred to, so that a reader can see exactly what is being counted.
package music

import (
	"fmt"
	"sort"
	"strings"

	"Belfry/internal/row"
)

// The weight each kind of music carries, which is what turns a count into a score.
const (
	// RunWeight is scored once per bell of a run, so a run of five is worth more than a
	// run of four rather than the same.
	RunWeight = 1
	// NamedWeight is scored for a named row other than rounds.
	NamedWeight = 8
	// BackWeight is added for a run at the back, because the heavy bells carry.
	BackWeight = 1
)

// MinRun is the shortest run this tool counts by default.
const MinRun = 4

// NamedRow returns a row known by a name.
//
// The definitions are: rounds is the bells in order; backrounds is rounds reversed; queens
// is the odd bells in order followed by the even bells in order; kings is the odd bells
// backwards followed by the even bells in order; tittums interleaves the first half of the
// bells with the second half, the first half taking the extra bell on an odd stage; and
// reverse queens is the even bells in order followed by the odd bells in order.
func NamedRow(name string, stage int) (row.Row, error) {
	rounds, err := row.Rounds(stage)
	if err != nil {
		return nil, err
	}
	odds := row.Row{}
	evens := row.Row{}
	for _, bell := range rounds {
		if bell%2 == 1 {
			odds = append(odds, bell)
			continue
		}
		evens = append(evens, bell)
	}
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "rounds":
		return rounds, nil
	case "backrounds":
		return row.Backrounds(stage)
	case "queens":
		return append(odds.Clone(), evens...), nil
	case "reverse-queens":
		return append(evens.Clone(), odds...), nil
	case "kings":
		reversed := odds.Clone()
		for left, right := 0, len(reversed)-1; left < right; left, right = left+1, right-1 {
			reversed[left], reversed[right] = reversed[right], reversed[left]
		}
		return append(reversed, evens...), nil
	case "tittums":
		half := (stage + 1) / 2
		out := row.Row{}
		for index := 0; index < half; index++ {
			out = append(out, rounds[index])
			if half+index < stage {
				out = append(out, rounds[half+index])
			}
		}
		return out, nil
	default:
		return nil, fmt.Errorf("no row is called %q; the named rows are %s",
			name, strings.Join(Names(), ", "))
	}
}

// Names returns the named rows in order.
func Names() []string {
	return []string{"backrounds", "kings", "queens", "reverse-queens", "rounds", "tittums"}
}

// NameOf returns the name of a row, or an empty string if it has none.
func NameOf(r row.Row) string {
	for _, name := range Names() {
		named, err := NamedRow(name, r.Stage())
		if err != nil {
			continue
		}
		if named.Equal(r) {
			return name
		}
	}
	return ""
}

// isRun reports whether the places hold consecutive bells, either up or down.
func isRun(bells row.Row) bool {
	if len(bells) < 2 {
		return false
	}
	up, down := true, true
	for index := 1; index < len(bells); index++ {
		if bells[index] != bells[index-1]+1 {
			up = false
		}
		if bells[index]+1 != bells[index-1] {
			down = false
		}
	}
	return up || down
}

// LeadingRun returns the length of the longest run of consecutive bells that starts in the
// first place, or zero if the first two bells are not consecutive.
func LeadingRun(r row.Row) int {
	for length := len(r); length >= 2; length-- {
		if isRun(r[:length]) {
			return length
		}
	}
	return 0
}

// TrailingRun returns the length of the longest run of consecutive bells that finishes in
// the last place, or zero if the last two bells are not consecutive.
func TrailingRun(r row.Row) int {
	for length := len(r); length >= 2; length-- {
		if isRun(r[len(r)-length:]) {
			return length
		}
	}
	return 0
}

// Hit is one piece of music found in a block.
type Hit struct {
	// Position is where in the block the row was rung, counting from one.
	Position int
	Row      string
	// Kind is one of leading run, trailing run or a named row.
	Kind string
	// Length is the length of the run, or the stage for a named row.
	Length int
	Score  int
}

// Report is what a scorer says about a block.
type Report struct {
	Rows   int
	Stage  int
	MinRun int
	// Leading and Trailing are how many rows carry a run of at least MinRun at that end.
	Leading  int
	Trailing int
	// Named is how many rows have a name other than rounds.
	Named int
	// Longest is the longest run found at either end.
	Longest int
	Score   int
	Hits    []Hit
	// ByKind counts the hits of each kind, and ByName the named rows found.
	ByKind map[string]int
	ByName map[string]int
}

// Analyse scores a block.
func Analyse(rows []row.Row, minRun int) (Report, error) {
	if len(rows) == 0 {
		return Report{}, fmt.Errorf("a score needs at least one row")
	}
	if minRun < 2 {
		return Report{}, fmt.Errorf("a run has to be at least 2 bells long, got %d", minRun)
	}
	out := Report{
		Rows: len(rows), Stage: rows[0].Stage(), MinRun: minRun,
		Hits: []Hit{}, ByKind: map[string]int{}, ByName: map[string]int{},
	}
	for index, current := range rows {
		if err := current.Validate(); err != nil {
			return Report{}, fmt.Errorf("row %d of the block: %w", index+1, err)
		}
		if current.Stage() != out.Stage {
			return Report{}, fmt.Errorf("row %d of the block is on %d bells and the block is on %d",
				index+1, current.Stage(), out.Stage)
		}
		if leading := LeadingRun(current); leading >= minRun {
			score := leading * RunWeight
			out.Leading++
			out.Score += score
			out.ByKind["leading run"]++
			out.Hits = append(out.Hits, Hit{
				Position: index + 1, Row: current.String(),
				Kind: "leading run", Length: leading, Score: score,
			})
			if leading > out.Longest {
				out.Longest = leading
			}
		}
		if trailing := TrailingRun(current); trailing >= minRun {
			score := trailing * (RunWeight + BackWeight)
			out.Trailing++
			out.Score += score
			out.ByKind["trailing run"]++
			out.Hits = append(out.Hits, Hit{
				Position: index + 1, Row: current.String(),
				Kind: "trailing run", Length: trailing, Score: score,
			})
			if trailing > out.Longest {
				out.Longest = trailing
			}
		}
		if name := NameOf(current); name != "" && name != "rounds" {
			out.Named++
			out.Score += NamedWeight
			out.ByKind["named row"]++
			out.ByName[name]++
			out.Hits = append(out.Hits, Hit{
				Position: index + 1, Row: current.String(),
				Kind: "named row " + name, Length: current.Stage(), Score: NamedWeight,
			})
		}
	}
	sort.SliceStable(out.Hits, func(i, j int) bool {
		if out.Hits[i].Position != out.Hits[j].Position {
			return out.Hits[i].Position < out.Hits[j].Position
		}
		return out.Hits[i].Kind < out.Hits[j].Kind
	})
	return out, nil
}

// Describe renders the report for a summary line.
func (r Report) Describe() string {
	return fmt.Sprintf("%d row(s) on %d, %d run(s) of %d or more at the front, %d at the back, %d named row(s), score %d",
		r.Rows, r.Stage, r.Leading, r.MinRun, r.Trailing, r.Named, r.Score)
}

// Density is the score for every hundred rows, which is how blocks of different lengths get
// compared with each other.
func (r Report) Density() float64 {
	if r.Rows == 0 {
		return 0
	}
	return 100 * float64(r.Score) / float64(r.Rows)
}
