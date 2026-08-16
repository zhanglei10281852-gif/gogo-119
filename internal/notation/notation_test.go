package notation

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

// mustParse reads a place notation or fails the test.
func mustParse(t *testing.T, text string, stage int) []Change {
	t.Helper()
	out, err := Parse(text, stage)
	if err != nil {
		t.Fatalf("Parse(%q, %d): %v", text, stage, err)
	}
	return out
}

func TestParseChange(t *testing.T) {
	for _, text := range []string{"x", "X", "-"} {
		change, err := ParseChange(text, 6)
		if err != nil {
			t.Fatalf("ParseChange(%q): %v", text, err)
		}
		if !change.IsCross() {
			t.Fatalf("ParseChange(%q) = %s, want a cross", text, change)
		}
		if change.String() != "x" {
			t.Fatalf("a cross prints as %q", change.String())
		}
	}
	change, err := ParseChange("16", 6)
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	if got := change.Places(); len(got) != 2 || got[0] != 1 || got[1] != 6 {
		t.Fatalf("the places of 16 are %v", got)
	}
	if change.String() != "16" {
		t.Fatalf("16 prints as %q", change.String())
	}
	// The places come back in order however they were written.
	unsorted, err := ParseChange("61", 6)
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	if unsorted.String() != "16" {
		t.Fatalf("61 prints as %q, want 16", unsorted.String())
	}
	// The places of the notation own their memory.
	places := change.Places()
	places[0] = 99
	if change.String() != "16" {
		t.Fatalf("writing to the places changed the change to %q", change.String())
	}
}

func TestParseChangeRejectsWhatIsNotAChange(t *testing.T) {
	for label, item := range map[string]struct {
		text  string
		stage int
	}{
		"nothing":                 {"", 6},
		"only space":              {"  ", 6},
		"a strange sign":          {"1!", 6},
		"a place above the back":  {"18", 6},
		"a place made twice":      {"166", 6},
		"a cross on an odd stage": {"x", 5},
		// One bell below the place has nobody to swap with.
		"an odd gap at the front": {"26", 6},
		// Three bells between the places cannot pair off.
		"an odd gap in the middle": {"15", 6},
		"a single place on six":    {"1", 6},
		// Three bells above the highest place cannot pair off.
		"three places on six": {"123", 6},
	} {
		if _, err := ParseChange(item.text, item.stage); err == nil {
			t.Fatalf("%s: ParseChange(%q, %d) = nil error, want a failure",
				label, item.text, item.stage)
		}
	}
	// The rule is about pairing off, not about how many places there are: two places on six
	// are fine, and so are four.
	for _, text := range []string{"16", "12", "56", "1256", "3456", "1234"} {
		if _, err := ParseChange(text, 6); err != nil {
			t.Fatalf("ParseChange(%q, 6): %v", text, err)
		}
	}
	// On an odd stage the count of places is odd instead.
	for _, text := range []string{"1", "3", "5", "125", "145"} {
		if _, err := ParseChange(text, 5); err != nil {
			t.Fatalf("ParseChange(%q, 5): %v", text, err)
		}
	}
	for _, stage := range []int{0, 2, 17} {
		if _, err := ParseChange("1", stage); err == nil {
			t.Fatalf("ParseChange on stage %d = nil error, want a failure", stage)
		}
	}
}

func TestApply(t *testing.T) {
	rounds := mustRow(t, "123456")
	cross, err := ParseChange("x", 6)
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	got, err := cross.Apply(rounds)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got.String() != "214365" {
		t.Fatalf("a cross on rounds = %s, want 214365", got)
	}
	sixteen, err := ParseChange("16", 6)
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	next, err := sixteen.Apply(got)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if next.String() != "241635" {
		t.Fatalf("16 on 214365 = %s, want 241635", next)
	}
	// A change applied twice comes back to where it started, because every change is made
	// of swaps of pairs.
	back, err := cross.Apply(got)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if !back.Equal(rounds) {
		t.Fatalf("a cross applied twice = %s, want rounds", back)
	}
	// The row it was given is left alone.
	if rounds.String() != "123456" {
		t.Fatalf("applying a change changed the row it was given to %s", rounds)
	}
	// Every row a change produces is a row.
	if err := next.Validate(); err != nil {
		t.Fatalf("the row a change produced is not a row: %v", err)
	}
	// A cross carries no stage of its own, but a change that names the sixth place cannot be
	// applied to a row of four.
	if _, err := sixteen.Apply(mustRow(t, "1234")); err == nil {
		t.Fatalf("16 applied to a row of four must be reported")
	}
	if _, err := cross.Apply(row.Row{1, 1, 3, 4, 5, 6}); err == nil {
		t.Fatalf("applying a change to something that is not a row must be reported")
	}
}

func TestChangeRow(t *testing.T) {
	sixteen, err := ParseChange("16", 6)
	if err != nil {
		t.Fatalf("ParseChange: %v", err)
	}
	got, err := sixteen.Row(6)
	if err != nil {
		t.Fatalf("Row: %v", err)
	}
	if got.String() != "132546" {
		t.Fatalf("the row of 16 = %s, want 132546", got)
	}
	if _, err := sixteen.Row(4); err == nil {
		t.Fatalf("a change on six taken on four must be reported")
	}
}

func TestParseSeparators(t *testing.T) {
	// A cross separates the changes around it, and a full stop separates the rest.
	byCross := mustParse(t, "-16-16", 6)
	if len(byCross) != 4 {
		t.Fatalf("-16-16 read as %d change(s): %s", len(byCross), Format(byCross))
	}
	if Format(byCross) != "-16-16" {
		t.Fatalf("-16-16 written back out as %q", Format(byCross))
	}
	byStop := mustParse(t, "5.1.5", 5)
	if len(byStop) != 3 {
		t.Fatalf("5.1.5 read as %d change(s)", len(byStop))
	}
	if Format(byStop) != "5.1.5" {
		t.Fatalf("5.1.5 written back out as %q", Format(byStop))
	}
	// x and - mean the same thing, and a plus sign says the block is as written.
	first := mustParse(t, "x16x16", 6)
	second := mustParse(t, "+-16-16", 6)
	if Format(first) != Format(second) {
		t.Fatalf("%q and %q read differently", Format(first), Format(second))
	}
	// Spaces are ignored.
	spaced := mustParse(t, " - 16 - 16 ", 6)
	if Format(spaced) != "-16-16" {
		t.Fatalf("a spaced notation read as %q", Format(spaced))
	}
}

func TestParsePalindrome(t *testing.T) {
	// Six changes given palindromically make eleven, and the lead end change makes twelve.
	changes := mustParse(t, "&-16-16-16,12", 6)
	if len(changes) != 12 {
		t.Fatalf("the notation read as %d change(s): %s", len(changes), Format(changes))
	}
	if got := Format(changes); got != "-16-16-16-16-16-12" {
		t.Fatalf("the notation written back out as %q", got)
	}
	// The same lead written out in full reads the same.
	full := mustParse(t, "-16-16-16-16-16-12", 6)
	if Format(full) != Format(changes) {
		t.Fatalf("%q and %q read differently", Format(full), Format(changes))
	}
	// One change given palindromically is still one change.
	single := mustParse(t, "&16,12", 6)
	if len(single) != 2 {
		t.Fatalf("&16,12 read as %d change(s): %s", len(single), Format(single))
	}
	// Five changes on five bells make nine, and the lead end makes ten.
	doubles := mustParse(t, "&5.1.5.1.5,125", 5)
	if len(doubles) != 10 {
		t.Fatalf("the doubles notation read as %d change(s)", len(doubles))
	}
	if got := Format(doubles); got != "5.1.5.1.5.1.5.1.5.125" {
		t.Fatalf("the doubles notation written back out as %q", got)
	}
}

func TestParsePalindromeReflectsTheBlock(t *testing.T) {
	// Six changes of which the middle one differs read out as eleven, with the differing
	// change appearing twice and the last change of the block only once.
	changes := mustParse(t, "&-16-14-16,12", 6)
	if len(changes) != 12 {
		t.Fatalf("the notation read as %d change(s)", len(changes))
	}
	if got := Format(changes); got != "-16-14-16-14-16-12" {
		t.Fatalf("the notation written back out as %q", got)
	}
	// The reflection is about the last change of the block, which is why 16 sits in the
	// middle on its own.
	if changes[5].String() != "16" || changes[3].String() != "14" || changes[7].String() != "14" {
		t.Fatalf("the reflected block is %s", Format(changes))
	}
}

func TestParseRejectsWhatIsNotANotation(t *testing.T) {
	for label, item := range map[string]struct {
		text  string
		stage int
	}{
		"nothing":                 {"", 6},
		"only space":              {"   ", 6},
		"only a comma":            {",", 6},
		"only an ampersand":       {"&", 6},
		"a strange sign":          {"-1!-", 6},
		"a place above the back":  {"-18-", 6},
		"a cross on an odd stage": {"-1-", 5},
		"a gap that cannot pair":  {"-15-", 6},
		"an empty second block":   {"&-16-16-16,", 6},
	} {
		if _, err := Parse(item.text, item.stage); err == nil {
			t.Fatalf("%s: Parse(%q, %d) = nil error, want a failure", label, item.text, item.stage)
		}
	}
}

func TestIsPalindromic(t *testing.T) {
	if !IsPalindromic(mustParse(t, "&-16-16-16,12", 6)) {
		t.Fatalf("a palindromic lead reads as palindromic")
	}
	if !IsPalindromic(mustParse(t, "&-16-14-16,12", 6)) {
		t.Fatalf("a palindromic lead reads as palindromic")
	}
	if IsPalindromic(mustParse(t, "-16-14-16-16-16-12", 6)) {
		t.Fatalf("a lead that is not symmetric does not read as palindromic")
	}
	if !IsPalindromic(mustParse(t, "16", 6)) {
		t.Fatalf("one change is palindromic")
	}
}

func TestApplyAList(t *testing.T) {
	rounds := mustRow(t, "123456")
	changes := mustParse(t, "&-16-16-16,12", 6)
	rows, err := Apply(changes, rounds)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(rows) != len(changes) {
		t.Fatalf("Apply gave %d row(s) for %d change(s)", len(rows), len(changes))
	}
	if got := rows[len(rows)-1].String(); got != "135264" {
		t.Fatalf("the lead head = %s, want 135264", got)
	}
	// The half lead of this notation is rounds backwards, which is worth checking because
	// it is a row anybody can work out by hand.
	if got := rows[5].String(); got != "654321" {
		t.Fatalf("the half lead = %s, want 654321", got)
	}
	// Every row that comes out is a row, and the row it started from is untouched.
	for index, current := range rows {
		if err := current.Validate(); err != nil {
			t.Fatalf("row %d of the lead: %v", index+1, err)
		}
	}
	if rounds.String() != "123456" {
		t.Fatalf("Apply changed the row it started from to %s", rounds)
	}
	if _, err := Apply(nil, rounds); err == nil {
		t.Fatalf("an empty list of changes must be reported")
	}
	if _, err := Apply(changes, mustRow(t, "1234")); err == nil {
		t.Fatalf("a lead on six applied to a row of four must be reported")
	}
}

func TestProduct(t *testing.T) {
	changes := mustParse(t, "&-16-16-16,12", 6)
	got, err := Product(changes, 6)
	if err != nil {
		t.Fatalf("Product: %v", err)
	}
	if got.String() != "135264" {
		t.Fatalf("Product = %s, want 135264", got)
	}
	if got.Order() != 5 {
		t.Fatalf("the order of the product = %d, want 5", got.Order())
	}
	if _, err := Product(changes, 4); err == nil {
		t.Fatalf("a product taken on the wrong stage must be reported")
	}
}

func TestDescribe(t *testing.T) {
	got := Describe(mustParse(t, "&-16-16-16,12", 6), 6)
	for _, fragment := range []string{"12 change(s) on 6", "6 cross(es)", "place(s) made"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
}
