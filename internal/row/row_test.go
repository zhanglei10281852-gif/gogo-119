package row

import (
	"strings"
	"testing"
)

// must parses a row or fails the test.
func must(t *testing.T, text string) Row {
	t.Helper()
	out, err := Parse(text)
	if err != nil {
		t.Fatalf("Parse(%q): %v", text, err)
	}
	return out
}

func TestSymbols(t *testing.T) {
	for bell, want := range map[uint8]byte{1: '1', 9: '9', 10: '0', 11: 'E', 12: 'T', 16: 'D'} {
		got, err := Symbol(bell)
		if err != nil {
			t.Fatalf("Symbol(%d): %v", bell, err)
		}
		if got != want {
			t.Fatalf("Symbol(%d) = %q, want %q", bell, string(got), string(want))
		}
		back, err := ParseBell(got)
		if err != nil {
			t.Fatalf("ParseBell(%q): %v", string(got), err)
		}
		if back != bell {
			t.Fatalf("ParseBell(%q) = %d, want %d", string(got), back, bell)
		}
	}
	for _, bell := range []uint8{0, 17, 200} {
		if _, err := Symbol(bell); err == nil {
			t.Fatalf("Symbol(%d) = nil error, want a failure", bell)
		}
	}
	// The letters are read in either case.
	for _, symbol := range []byte{'e', 't', 'a', 'd'} {
		lower, err := ParseBell(symbol)
		if err != nil {
			t.Fatalf("ParseBell(%q): %v", string(symbol), err)
		}
		upper, err := ParseBell(symbol - ('a' - 'A'))
		if err != nil {
			t.Fatalf("ParseBell(%q): %v", string(symbol-('a'-'A')), err)
		}
		if lower != upper {
			t.Fatalf("ParseBell read %q as %d and %d", string(symbol), lower, upper)
		}
	}
	for _, symbol := range []byte{'z', '!', ' ', '#'} {
		if _, err := ParseBell(symbol); err == nil {
			t.Fatalf("ParseBell(%q) = nil error, want a failure", string(symbol))
		}
	}
}

func TestRoundsAndBackrounds(t *testing.T) {
	rounds, err := Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if got := rounds.String(); got != "123456" {
		t.Fatalf("Rounds(6) = %s, want 123456", got)
	}
	if !rounds.IsRounds() {
		t.Fatalf("rounds is rounds")
	}
	back, err := Backrounds(6)
	if err != nil {
		t.Fatalf("Backrounds: %v", err)
	}
	if got := back.String(); got != "654321" {
		t.Fatalf("Backrounds(6) = %s, want 654321", got)
	}
	if back.IsRounds() {
		t.Fatalf("backrounds is not rounds")
	}
	// Rounds on twelve reaches the letters.
	twelve, err := Rounds(12)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if got := twelve.String(); got != "1234567890ET" {
		t.Fatalf("Rounds(12) = %s, want 1234567890ET", got)
	}
	for _, stage := range []int{0, 1, 2, 17, -3} {
		if _, err := Rounds(stage); err == nil {
			t.Fatalf("Rounds(%d) = nil error, want a failure", stage)
		}
		if _, err := Backrounds(stage); err == nil {
			t.Fatalf("Backrounds(%d) = nil error, want a failure", stage)
		}
	}
}

func TestParse(t *testing.T) {
	got := must(t, "142635")
	if got.Stage() != 6 {
		t.Fatalf("Stage = %d, want 6", got.Stage())
	}
	if got.String() != "142635" {
		t.Fatalf("String = %s", got)
	}
	// Surrounding space is trimmed and the letters are read in either case.
	spaced := must(t, "  1234567890et  ")
	if spaced.String() != "1234567890ET" {
		t.Fatalf("Parse of a spaced row = %s", spaced)
	}
	for label, text := range map[string]string{
		"nothing":         "",
		"only space":      "   ",
		"too short":       "12",
		"a strange sign":  "12345!",
		"a missing bell":  "12435679",
		"a bell twice":    "112345",
		"a bell too high": "123458",
	} {
		if _, err := Parse(text); err == nil {
			t.Fatalf("%s: Parse(%q) = nil error, want a failure", label, text)
		}
	}
}

func TestValidate(t *testing.T) {
	if err := (Row{1, 2, 3, 4}).Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	for label, current := range map[string]Row{
		"a bell twice":     {1, 1, 3, 4},
		"a bell missing":   {1, 2, 3, 5},
		"a bell of zero":   {0, 2, 3, 4},
		"a bell too high":  {1, 2, 3, 9},
		"too few bells":    {1, 2},
		"a repeated pair":  {2, 2, 1, 1},
		"the empty row":    {},
		"a bell out of it": {1, 2, 3, 4, 4, 6},
	} {
		if err := current.Validate(); err == nil {
			t.Fatalf("%s: Validate of %v = nil error, want a failure", label, []uint8(current))
		}
	}
	// A row that fails validation still prints, which is exactly why it has to be caught
	// when it is made rather than when it is read.
	if got := (Row{1, 1, 3, 4}).String(); got != "1134" {
		t.Fatalf("a row with a bell twice prints as %q", got)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	original := must(t, "142635")
	copied := original.Clone()
	if !copied.Equal(original) {
		t.Fatalf("Clone = %s, want %s", copied, original)
	}
	copied[0] = 6
	if original.String() != "142635" {
		t.Fatalf("writing to the clone changed the original to %s", original)
	}
}

func TestEqual(t *testing.T) {
	if !must(t, "142635").Equal(must(t, "142635")) {
		t.Fatalf("the same row is equal to itself")
	}
	if must(t, "142635").Equal(must(t, "142653")) {
		t.Fatalf("two different rows are not equal")
	}
	if must(t, "1234").Equal(must(t, "123456")) {
		t.Fatalf("rows of different stages are not equal")
	}
}

func TestPlaceAndBell(t *testing.T) {
	current := must(t, "142635")
	for bell, want := range map[uint8]int{1: 1, 4: 2, 2: 3, 6: 4, 3: 5, 5: 6} {
		place, err := current.PlaceOf(bell)
		if err != nil {
			t.Fatalf("PlaceOf(%d): %v", bell, err)
		}
		if place != want {
			t.Fatalf("PlaceOf(%d) = %d, want %d", bell, place, want)
		}
		back, err := current.BellAt(place)
		if err != nil {
			t.Fatalf("BellAt(%d): %v", place, err)
		}
		if back != bell {
			t.Fatalf("BellAt(%d) = %d, want %d", place, back, bell)
		}
	}
	if _, err := current.PlaceOf(9); err == nil {
		t.Fatalf("a bell that is not in the row must be reported")
	}
	for _, place := range []int{0, 7, -1} {
		if _, err := current.BellAt(place); err == nil {
			t.Fatalf("BellAt(%d) = nil error, want a failure", place)
		}
	}
}

func TestPermute(t *testing.T) {
	rounds, err := Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	// Permuting rounds by a row gives that row back.
	head := must(t, "135264")
	got, err := rounds.Permute(head)
	if err != nil {
		t.Fatalf("Permute: %v", err)
	}
	if !got.Equal(head) {
		t.Fatalf("rounds permuted by %s = %s", head, got)
	}
	// Permuting by rounds changes nothing.
	same, err := head.Permute(rounds)
	if err != nil {
		t.Fatalf("Permute: %v", err)
	}
	if !same.Equal(head) {
		t.Fatalf("%s permuted by rounds = %s", head, same)
	}
	// Permuting a row by its own inverse gives rounds.
	back, err := head.Permute(head.Inverse())
	if err != nil {
		t.Fatalf("Permute: %v", err)
	}
	if !back.IsRounds() {
		t.Fatalf("%s permuted by its inverse = %s, want rounds", head, back)
	}
	if _, err := head.Permute(must(t, "1234")); err == nil {
		t.Fatalf("permuting by a row of another stage must be reported")
	}
	if _, err := head.Permute(Row{1, 1, 3, 4, 5, 6}); err == nil {
		t.Fatalf("permuting by something that is not a row must be reported")
	}
}

func TestInverse(t *testing.T) {
	head := must(t, "135264")
	if got := head.Inverse().String(); got != "142635" {
		t.Fatalf("the inverse of %s = %s, want 142635", head, got)
	}
	if got := head.Inverse().Inverse(); !got.Equal(head) {
		t.Fatalf("the inverse of the inverse of %s = %s", head, got)
	}
	rounds, err := Rounds(8)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if got := rounds.Inverse(); !got.IsRounds() {
		t.Fatalf("the inverse of rounds = %s", got)
	}
}

func TestCyclesAndOrder(t *testing.T) {
	head := must(t, "135264")
	cycles := head.Cycles()
	if len(cycles) != 2 {
		t.Fatalf("%s has %d cycle(s), want 2: %v", head, len(cycles), cycles)
	}
	// Every bell appears once, and the treble is a cycle of its own.
	if len(cycles[0]) != 1 || cycles[0][0] != 1 {
		t.Fatalf("the first cycle of %s is %v, want the treble alone", head, cycles[0])
	}
	total := 0
	for _, cycle := range cycles {
		total += len(cycle)
	}
	if total != head.Stage() {
		t.Fatalf("the cycles of %s hold %d bell(s) of %d", head, total, head.Stage())
	}
	if got := head.Order(); got != 5 {
		t.Fatalf("the order of %s = %d, want 5", head, got)
	}
	rounds, err := Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if got := rounds.Order(); got != 1 {
		t.Fatalf("the order of rounds = %d, want 1", got)
	}
	if got := len(rounds.Cycles()); got != 6 {
		t.Fatalf("rounds on six has %d cycle(s), want 6", got)
	}
	back, err := Backrounds(6)
	if err != nil {
		t.Fatalf("Backrounds: %v", err)
	}
	if got := back.Order(); got != 2 {
		t.Fatalf("the order of backrounds = %d, want 2", got)
	}
	// Applying a row to rounds as many times as its order comes back to rounds, and not
	// before.
	current := rounds
	for step := 1; step <= head.Order(); step++ {
		current, err = current.Permute(head)
		if err != nil {
			t.Fatalf("Permute: %v", err)
		}
		if current.IsRounds() != (step == head.Order()) {
			t.Fatalf("after %d application(s) of %s the row is %s", step, head, current)
		}
	}
	// A row whose cycles are of length 2 and 3 has order 6.
	mixed := must(t, "21453")
	if got := mixed.Order(); got != 6 {
		t.Fatalf("the order of %s = %d, want 6", mixed, got)
	}
}

func TestParity(t *testing.T) {
	rounds, err := Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if !rounds.IsEven() {
		t.Fatalf("rounds is even")
	}
	// One swap of neighbours is odd.
	if must(t, "213456").IsEven() {
		t.Fatalf("one swap is odd")
	}
	// Two swaps are even, and three are odd again.
	if !must(t, "214356").IsEven() {
		t.Fatalf("two swaps are even")
	}
	if must(t, "214365").IsEven() {
		t.Fatalf("three swaps are odd")
	}
	// Backrounds on six is three swaps, which is odd.
	back, err := Backrounds(6)
	if err != nil {
		t.Fatalf("Backrounds: %v", err)
	}
	if back.IsEven() {
		t.Fatalf("backrounds on six is odd")
	}
	// Backrounds on four is two swaps, which is even.
	fourBack, err := Backrounds(4)
	if err != nil {
		t.Fatalf("Backrounds: %v", err)
	}
	if !fourBack.IsEven() {
		t.Fatalf("backrounds on four is even")
	}
	// A row and its inverse have the same parity.
	head := must(t, "135264")
	if head.IsEven() != head.Inverse().IsEven() {
		t.Fatalf("%s and its inverse disagree on parity", head)
	}
}

func TestCompare(t *testing.T) {
	if got := Compare(must(t, "123456"), must(t, "123456")); got != 0 {
		t.Fatalf("Compare of a row with itself = %d", got)
	}
	if got := Compare(must(t, "123456"), must(t, "123465")); got != -1 {
		t.Fatalf("Compare = %d, want -1", got)
	}
	if got := Compare(must(t, "123465"), must(t, "123456")); got != 1 {
		t.Fatalf("Compare = %d, want 1", got)
	}
	if got := Compare(must(t, "1234"), must(t, "123456")); got != -1 {
		t.Fatalf("a shorter row comes first, got %d", got)
	}
	if got := Compare(must(t, "123456"), must(t, "1234")); got != 1 {
		t.Fatalf("a longer row comes second, got %d", got)
	}
}

func TestDistance(t *testing.T) {
	rounds, err := Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	if got, err := Distance(rounds, rounds); err != nil || got != 0 {
		t.Fatalf("Distance of rounds from itself = %d, %v", got, err)
	}
	// One swap of neighbours moves two bells one place each.
	if got, err := Distance(rounds, must(t, "213456")); err != nil || got != 2 {
		t.Fatalf("Distance after one swap = %d, %v", got, err)
	}
	// Backrounds on six moves every bell as far as it can go.
	back, err := Backrounds(6)
	if err != nil {
		t.Fatalf("Backrounds: %v", err)
	}
	if got, err := Distance(rounds, back); err != nil || got != 18 {
		t.Fatalf("Distance of backrounds from rounds = %d, %v", got, err)
	}
	if _, err := Distance(rounds, must(t, "1234")); err == nil {
		t.Fatalf("comparing rows of different stages must be reported")
	}
	if _, err := Distance(Row{1, 1, 3, 4, 5, 6}, rounds); err == nil {
		t.Fatalf("a first argument that is not a row must be reported")
	}
	if _, err := Distance(rounds, Row{1, 1, 3, 4, 5, 6}); err == nil {
		t.Fatalf("a second argument that is not a row must be reported")
	}
}

func TestDescribe(t *testing.T) {
	got := must(t, "135264").Describe()
	for _, fragment := range []string{"135264", "on 6", "even", "order 5", "(1)"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
}
