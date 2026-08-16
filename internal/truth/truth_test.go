package truth

import (
	"strings"
	"testing"

	"Belfry/internal/row"
)

// mustRow parses a row or fails the test.
func mustRow(t *testing.T, text string) row.Row {
	t.Helper()
	out, err := row.Parse(text)
	if err != nil {
		t.Fatalf("row.Parse(%q): %v", text, err)
	}
	return out
}

// blockOf builds a block from printed rows.
func blockOf(t *testing.T, texts ...string) Block {
	t.Helper()
	out := Block{}
	for _, text := range texts {
		out = append(out, mustRow(t, text))
	}
	return out
}

// plainHuntMinor returns the twelve rows of plain hunt on six, finishing in rounds.
func plainHuntMinor(t *testing.T) Block {
	t.Helper()
	return blockOf(t,
		"214365", "241635", "426153", "462513", "645231", "654321",
		"563412", "536142", "351624", "315264", "132546", "123456")
}

func TestValidate(t *testing.T) {
	if err := plainHuntMinor(t).Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := (Block{}).Validate(); err == nil {
		t.Fatalf("an empty block must be reported")
	}
	mixed := Block{mustRow(t, "123456"), mustRow(t, "1234")}
	if err := mixed.Validate(); err == nil {
		t.Fatalf("a block of two stages must be reported")
	}
	notARow := Block{mustRow(t, "123456"), row.Row{1, 1, 3, 4, 5, 6}}
	if err := notARow.Validate(); err == nil {
		t.Fatalf("a block holding something that is not a row must be reported")
	}
}

func TestStageAndLength(t *testing.T) {
	block := plainHuntMinor(t)
	if got := block.Stage(); got != 6 {
		t.Fatalf("Stage = %d, want 6", got)
	}
	if got := block.Length(); got != 12 {
		t.Fatalf("Length = %d, want 12", got)
	}
	if got := (Block{}).Stage(); got != 0 {
		t.Fatalf("the stage of an empty block = %d, want 0", got)
	}
}

func TestCountsHoldEveryRowOfTheBlock(t *testing.T) {
	block := plainHuntMinor(t)
	counts := block.Counts()
	// Twelve different rows, each rung once, and the counts add up to the block.
	if len(counts) != 12 {
		t.Fatalf("Counts holds %d row(s), want 12", len(counts))
	}
	total := 0
	for text, times := range counts {
		if times != 1 {
			t.Fatalf("%s is counted %d time(s), want 1", text, times)
		}
		total += times
	}
	if total != block.Length() {
		t.Fatalf("the counts add up to %d and the block is %d row(s)", total, block.Length())
	}
	// The last row of a block is a row of the block like any other. Here it is rounds, and
	// leaving it out would make a true course look false.
	if counts["123456"] != 1 {
		t.Fatalf("the last row of the block is counted %d time(s), want 1", counts["123456"])
	}
	if got := block.Distinct(); got != 12 {
		t.Fatalf("Distinct = %d, want 12", got)
	}
	// A block with a row rung twice counts it twice.
	twice := blockOf(t, "214365", "241635", "214365", "123456")
	if got := twice.Counts()["214365"]; got != 2 {
		t.Fatalf("a row rung twice is counted %d time(s)", got)
	}
	if got := twice.Distinct(); got != 3 {
		t.Fatalf("Distinct = %d, want 3", got)
	}
}

func TestIsTrue(t *testing.T) {
	if !plainHuntMinor(t).IsTrue() {
		t.Fatalf("plain hunt on six is true")
	}
	// One row rung twice is enough to make a block false.
	false1 := blockOf(t, "214365", "241635", "214365", "123456")
	if false1.IsTrue() {
		t.Fatalf("a block with a row rung twice is false")
	}
	// A block of one row is true.
	if !blockOf(t, "123456").IsTrue() {
		t.Fatalf("a block of one row is true")
	}
	// Two rows that differ only in the last two bells are two rows.
	if !blockOf(t, "123456", "123465").IsTrue() {
		t.Fatalf("two different rows are two rows")
	}
	// The same block rung twice end to end is false in every row.
	doubled := append(plainHuntMinor(t), plainHuntMinor(t)...)
	if doubled.IsTrue() {
		t.Fatalf("a block rung twice is false")
	}
	if got := doubled.Distinct(); got != 12 {
		t.Fatalf("a block rung twice holds %d distinct row(s), want 12", got)
	}
}

func TestComesRoundAndHoldsRounds(t *testing.T) {
	block := plainHuntMinor(t)
	if !block.ComesRound() {
		t.Fatalf("plain hunt on six comes round")
	}
	if got := block.HoldsRounds(); got != 1 {
		t.Fatalf("rounds is rung %d time(s), want 1", got)
	}
	short := block[:6]
	if short.ComesRound() {
		t.Fatalf("half of plain hunt does not come round")
	}
	if got := short.HoldsRounds(); got != 0 {
		t.Fatalf("rounds is rung %d time(s) in the first half, want 0", got)
	}
	if (Block{}).ComesRound() {
		t.Fatalf("an empty block does not come round")
	}
}

func TestRepeats(t *testing.T) {
	if got := plainHuntMinor(t).Repeats(); len(got) != 0 {
		t.Fatalf("a true block has %d repeat(s)", len(got))
	}
	block := blockOf(t, "214365", "241635", "214365", "241635", "214365", "123456")
	repeats := block.Repeats()
	if len(repeats) != 2 {
		t.Fatalf("Repeats gave %d row(s), want 2: %+v", len(repeats), repeats)
	}
	// The worst row comes first.
	if repeats[0].Row != "214365" || repeats[0].Times != 3 {
		t.Fatalf("the worst repeat is %+v", repeats[0])
	}
	if repeats[0].First != 1 || repeats[0].Second != 3 {
		t.Fatalf("the first two ringings of the worst row are at %d and %d",
			repeats[0].First, repeats[0].Second)
	}
	if repeats[1].Row != "241635" || repeats[1].Times != 2 {
		t.Fatalf("the second repeat is %+v", repeats[1])
	}
	if repeats[1].First != 2 || repeats[1].Second != 4 {
		t.Fatalf("the first two ringings of the second row are at %d and %d",
			repeats[1].First, repeats[1].Second)
	}
	// Two rows rung the same number of times come back in row order.
	tied := blockOf(t, "241635", "214365", "241635", "214365", "123456")
	order := tied.Repeats()
	if len(order) != 2 || order[0].Row != "214365" || order[1].Row != "241635" {
		t.Fatalf("tied repeats came back as %+v", order)
	}
}

func TestFactorial(t *testing.T) {
	for stage, want := range map[int]int{3: 6, 4: 24, 5: 120, 6: 720, 7: 5040} {
		got, err := Factorial(stage)
		if err != nil {
			t.Fatalf("Factorial(%d): %v", stage, err)
		}
		if got != want {
			t.Fatalf("Factorial(%d) = %d, want %d", stage, got, want)
		}
	}
	for _, stage := range []int{0, 2, 11, 17} {
		if _, err := Factorial(stage); err == nil {
			t.Fatalf("Factorial(%d) = nil error, want a failure", stage)
		}
	}
}

func TestIsExtent(t *testing.T) {
	// Plain hunt on six is twelve rows of the seven hundred and twenty.
	extent, err := plainHuntMinor(t).IsExtent()
	if err != nil {
		t.Fatalf("IsExtent: %v", err)
	}
	if extent {
		t.Fatalf("twelve rows are not an extent on six")
	}
	// The six rows of an extent on three, rung as plain hunt.
	three := blockOf(t, "213", "231", "321", "312", "132", "123")
	if got, err := three.IsExtent(); err != nil || !got {
		t.Fatalf("IsExtent on three = %v, %v, want true", got, err)
	}
	// The same rows with one of them rung twice instead of another are not an extent.
	broken := blockOf(t, "213", "231", "321", "312", "132", "213")
	if got, err := broken.IsExtent(); err != nil || got {
		t.Fatalf("IsExtent of a false block = %v, %v, want false", got, err)
	}
	if _, err := (Block{}).IsExtent(); err == nil {
		t.Fatalf("an empty block must be reported")
	}
}

func TestParity(t *testing.T) {
	even, odd := plainHuntMinor(t).Parity()
	if even+odd != 12 {
		t.Fatalf("the parities add up to %d, want 12", even+odd)
	}
	// Plain hunt on six is rung with crosses and one place change, and the crosses swap three
	// pairs, so the rows do not all share a parity.
	if even == 0 || odd == 0 {
		t.Fatalf("Parity = %d even and %d odd", even, odd)
	}
	one, none := blockOf(t, "123456").Parity()
	if one != 1 || none != 0 {
		t.Fatalf("Parity of rounds alone = %d even and %d odd", one, none)
	}
}

func TestSummarise(t *testing.T) {
	summary, err := Summarise(plainHuntMinor(t))
	if err != nil {
		t.Fatalf("Summarise: %v", err)
	}
	if summary.Rows != 12 || summary.Stage != 6 || summary.Distinct != 12 {
		t.Fatalf("Summarise = %+v", summary)
	}
	if !summary.True || !summary.ComesRound {
		t.Fatalf("Summarise = %+v, want a true block that comes round", summary)
	}
	if summary.Repeated != 0 || summary.RepeatedRows != 0 {
		t.Fatalf("Summarise = %+v, want no repeats", summary)
	}
	if summary.Rounds != 1 {
		t.Fatalf("Rounds = %d, want 1", summary.Rounds)
	}
	if summary.Extent != 720 || summary.IsExtent {
		t.Fatalf("Summarise = %+v", summary)
	}
	if summary.Worst != "" || summary.WorstTimes != 0 {
		t.Fatalf("a true block has no worst row, got %q %d", summary.Worst, summary.WorstTimes)
	}

	false1, err := Summarise(blockOf(t, "214365", "241635", "214365", "241635", "214365", "123456"))
	if err != nil {
		t.Fatalf("Summarise: %v", err)
	}
	if false1.True {
		t.Fatalf("a block with repeats is false")
	}
	if false1.Rows != 6 || false1.Distinct != 3 {
		t.Fatalf("Summarise = %+v", false1)
	}
	if false1.Repeated != 2 {
		t.Fatalf("Repeated = %d, want 2", false1.Repeated)
	}
	// Three rows of the six were the second or later ringing of a row.
	if false1.RepeatedRows != 3 {
		t.Fatalf("RepeatedRows = %d, want 3", false1.RepeatedRows)
	}
	if false1.Worst != "214365" || false1.WorstTimes != 3 {
		t.Fatalf("the worst row is %q rung %d time(s)", false1.Worst, false1.WorstTimes)
	}
	if _, err := Summarise(Block{}); err == nil {
		t.Fatalf("an empty block must be reported")
	}
}

func TestDescribe(t *testing.T) {
	summary, err := Summarise(plainHuntMinor(t))
	if err != nil {
		t.Fatalf("Summarise: %v", err)
	}
	got := summary.Describe()
	for _, fragment := range []string{"12 row(s) on 6", "12 distinct", "true", "comes round"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
	false1, err := Summarise(blockOf(t, "214365", "241635", "214365"))
	if err != nil {
		t.Fatalf("Summarise: %v", err)
	}
	if got := false1.Describe(); !strings.Contains(got, "false") ||
		!strings.Contains(got, "does not come round") {
		t.Fatalf("Describe = %q", got)
	}
}

func TestJoin(t *testing.T) {
	first := plainHuntMinor(t)[:6]
	second := plainHuntMinor(t)[6:]
	shared, err := Join(first, second)
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	if len(shared) != 0 {
		t.Fatalf("the two halves of plain hunt share %v", shared)
	}
	overlap, err := Join(first, plainHuntMinor(t))
	if err != nil {
		t.Fatalf("Join: %v", err)
	}
	if len(overlap) != 6 {
		t.Fatalf("a half and the whole share %d row(s), want 6", len(overlap))
	}
	// The shared rows come back in order.
	for index := 1; index < len(overlap); index++ {
		if overlap[index] <= overlap[index-1] {
			t.Fatalf("the shared rows came back out of order: %v", overlap)
		}
	}
	if _, err := Join(Block{}, second); err == nil {
		t.Fatalf("an empty first block must be reported")
	}
	if _, err := Join(first, Block{}); err == nil {
		t.Fatalf("an empty second block must be reported")
	}
	if _, err := Join(first, blockOf(t, "1234")); err == nil {
		t.Fatalf("blocks of different stages must be reported")
	}
}
