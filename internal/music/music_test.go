package music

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

// mustNamed builds a named row or fails the test.
func mustNamed(t *testing.T, name string, stage int) row.Row {
	t.Helper()
	out, err := NamedRow(name, stage)
	if err != nil {
		t.Fatalf("NamedRow(%q, %d): %v", name, stage, err)
	}
	return out
}

func TestNamedRowsOnSix(t *testing.T) {
	for name, want := range map[string]string{
		"rounds":         "123456",
		"backrounds":     "654321",
		"queens":         "135246",
		"reverse-queens": "246135",
		"kings":          "531246",
		"tittums":        "142536",
	} {
		if got := mustNamed(t, name, 6).String(); got != want {
			t.Fatalf("%s on six = %s, want %s", name, got, want)
		}
	}
}

func TestNamedRowsOnEight(t *testing.T) {
	for name, want := range map[string]string{
		"rounds":         "12345678",
		"backrounds":     "87654321",
		"queens":         "13572468",
		"reverse-queens": "24681357",
		"kings":          "75312468",
		"tittums":        "15263748",
	} {
		if got := mustNamed(t, name, 8).String(); got != want {
			t.Fatalf("%s on eight = %s, want %s", name, got, want)
		}
	}
}

func TestNamedRowsAreRows(t *testing.T) {
	// Every named row on every stage this tool works over has to be a row, which is not
	// obvious for the ones that interleave or reverse part of the bells.
	for stage := row.MinStage; stage <= row.MaxStage; stage++ {
		for _, name := range Names() {
			current, err := NamedRow(name, stage)
			if err != nil {
				t.Fatalf("NamedRow(%q, %d): %v", name, stage, err)
			}
			if err := current.Validate(); err != nil {
				t.Fatalf("%s on %d is %s, which is not a row: %v", name, stage, current, err)
			}
			if current.Stage() != stage {
				t.Fatalf("%s on %d came back on %d bells", name, stage, current.Stage())
			}
		}
	}
	for _, name := range []string{"whittingtons", "", "  ", "ROUNDSISH"} {
		if _, err := NamedRow(name, 8); err == nil {
			t.Fatalf("NamedRow(%q) = nil error, want a failure", name)
		}
	}
	for _, stage := range []int{0, 2, 17} {
		if _, err := NamedRow("rounds", stage); err == nil {
			t.Fatalf("NamedRow on stage %d = nil error, want a failure", stage)
		}
	}
}

func TestNamesAreInOrder(t *testing.T) {
	names := Names()
	if len(names) != 6 {
		t.Fatalf("there are %d named row(s), want 6", len(names))
	}
	for index := 1; index < len(names); index++ {
		if names[index] <= names[index-1] {
			t.Fatalf("Names came back out of order: %v", names)
		}
	}
}

func TestNameOf(t *testing.T) {
	for _, name := range Names() {
		current := mustNamed(t, name, 8)
		if got := NameOf(current); got != name {
			t.Fatalf("NameOf(%s) = %q, want %q", current, got, name)
		}
	}
	// A row with no shape of its own has no name.
	for _, text := range []string{"13527486", "21436587", "2134", "142635"} {
		if got := NameOf(mustRow(t, text)); got != "" {
			t.Fatalf("NameOf(%s) = %q, want no name", text, got)
		}
	}
	// On four bells the definitions of queens and tittums land on the same row, 1324, and
	// NameOf has to answer with one of them rather than with nothing.
	if !mustNamed(t, "queens", 4).Equal(mustNamed(t, "tittums", 4)) {
		t.Fatalf("queens and tittums on four are %s and %s",
			mustNamed(t, "queens", 4), mustNamed(t, "tittums", 4))
	}
	if got := NameOf(mustRow(t, "1324")); got == "" {
		t.Fatalf("NameOf(1324) found no name")
	}
	// On six they part company.
	if mustNamed(t, "queens", 6).Equal(mustNamed(t, "tittums", 6)) {
		t.Fatalf("queens and tittums on six are the same row")
	}
}

func TestLeadingRun(t *testing.T) {
	for text, want := range map[string]int{
		"12345678": 8,
		"87654321": 8,
		"12346587": 4,
		"21345678": 2,
		"13245678": 0,
		"23456781": 7,
		"32154678": 3,
		"142635":   0,
		"654321":   6,
		"123465":   4,
	} {
		if got := LeadingRun(mustRow(t, text)); got != want {
			t.Fatalf("LeadingRun(%s) = %d, want %d", text, got, want)
		}
	}
}

func TestRunsNeedTwoBells(t *testing.T) {
	// A run is at least two bells, so a row whose first two bells are not neighbours has no
	// run at the front however the rest of it reads.
	if got := LeadingRun(mustRow(t, "13245678")); got != 0 {
		t.Fatalf("LeadingRun = %d, want 0", got)
	}
	// Two neighbouring bells are a run of two, which is shorter than the default and so
	// scores nothing.
	scored, err := Analyse([]row.Row{mustRow(t, "21354678")}, MinRun)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	if scored.Leading != 0 {
		t.Fatalf("a run of two counted as a run of %d or more", MinRun)
	}
	// Asked for runs of two, the same row has one.
	shorter, err := Analyse([]row.Row{mustRow(t, "21354678")}, 2)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	if shorter.Leading != 1 {
		t.Fatalf("Leading = %d, want 1", shorter.Leading)
	}
}

func TestAnalyseCountsNamedRows(t *testing.T) {
	// Every named row on six, in a block. Of these only rounds and backrounds carry a run,
	// and each of them carries the same run at both ends, which makes the arithmetic easy to
	// follow: two runs of six, one named row that is not rounds.
	block := []row.Row{
		mustNamed(t, "queens", 6),
		mustNamed(t, "kings", 6),
		mustNamed(t, "tittums", 6),
		mustNamed(t, "reverse-queens", 6),
		mustNamed(t, "backrounds", 6),
		mustNamed(t, "rounds", 6),
	}
	scored, err := Analyse(block, MinRun)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	if scored.Rows != 6 || scored.Stage != 6 || scored.MinRun != MinRun {
		t.Fatalf("Analyse = %+v", scored)
	}
	// Rounds is not counted as music, because it is where the ringing finishes, so five of
	// the six rows count.
	if scored.Named != 5 {
		t.Fatalf("Named = %d, want the five named rows that are not rounds", scored.Named)
	}
	if scored.ByName["rounds"] != 0 {
		t.Fatalf("rounds was counted as music: %v", scored.ByName)
	}
	for _, name := range Names() {
		want := 1
		if name == "rounds" {
			want = 0
		}
		if scored.ByName[name] != want {
			t.Fatalf("ByName[%s] = %d, want %d", name, scored.ByName[name], want)
		}
	}
	if scored.Longest != 6 {
		t.Fatalf("Longest = %d, want 6", scored.Longest)
	}
	if scored.Leading != 2 {
		t.Fatalf("Leading = %d, want the two rows that read straight from the front", scored.Leading)
	}
	if scored.ByKind["named row"] != 5 || scored.ByKind["leading run"] != 2 {
		t.Fatalf("ByKind = %v", scored.ByKind)
	}
}

func TestAnalyseFindsNothingInAPlainBlock(t *testing.T) {
	block := []row.Row{
		mustRow(t, "132546"), mustRow(t, "135264"), mustRow(t, "142635"),
	}
	scored, err := Analyse(block, MinRun)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	if scored.Score != 0 || len(scored.Hits) != 0 {
		t.Fatalf("Analyse = %+v, want nothing found", scored)
	}
	if scored.Longest != 0 {
		t.Fatalf("Longest = %d, want 0", scored.Longest)
	}
	if got := scored.Density(); got != 0 {
		t.Fatalf("Density = %g, want 0", got)
	}
}

func TestAnalyseRejectsBadInput(t *testing.T) {
	if _, err := Analyse(nil, MinRun); err == nil {
		t.Fatalf("an empty block must be reported")
	}
	for _, minRun := range []int{1, 0, -3} {
		if _, err := Analyse([]row.Row{mustRow(t, "123456")}, minRun); err == nil {
			t.Fatalf("Analyse with a minimum run of %d = nil error, want a failure", minRun)
		}
	}
	mixed := []row.Row{mustRow(t, "123456"), mustRow(t, "1234")}
	if _, err := Analyse(mixed, MinRun); err == nil {
		t.Fatalf("a block of two stages must be reported")
	}
	notARow := []row.Row{mustRow(t, "123456"), {1, 1, 3, 4, 5, 6}}
	if _, err := Analyse(notARow, MinRun); err == nil {
		t.Fatalf("a block holding something that is not a row must be reported")
	}
}

func TestHitsCarryWhereTheyWereFound(t *testing.T) {
	block := []row.Row{
		mustRow(t, "132546"),
		mustNamed(t, "backrounds", 6),
		mustRow(t, "135264"),
	}
	scored, err := Analyse(block, MinRun)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	if len(scored.Hits) == 0 {
		t.Fatalf("Analyse found nothing in a block holding backrounds")
	}
	for _, hit := range scored.Hits {
		if hit.Position != 2 {
			t.Fatalf("a hit was found at row %d, and only the second row carries music", hit.Position)
		}
		if hit.Row != "654321" {
			t.Fatalf("a hit reports the row %q", hit.Row)
		}
		if hit.Score <= 0 {
			t.Fatalf("a hit scored %d", hit.Score)
		}
	}
	// The hits of one row come back in a settled order, so that the same block always
	// reports the same list.
	kinds := make([]string, 0, len(scored.Hits))
	for _, hit := range scored.Hits {
		kinds = append(kinds, hit.Kind)
	}
	for index := 1; index < len(kinds); index++ {
		if kinds[index] < kinds[index-1] {
			t.Fatalf("the hits of one row came back out of order: %v", kinds)
		}
	}
}

func TestDensity(t *testing.T) {
	// A block of one row carries its whole score in one row, so the score per hundred rows
	// is a hundred times the score.
	single := []row.Row{mustNamed(t, "backrounds", 6)}
	scored, err := Analyse(single, MinRun)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	if got, want := scored.Density(), 100*float64(scored.Score); got != want {
		t.Fatalf("Density = %g, want %g", got, want)
	}
	empty := Report{}
	if got := empty.Density(); got != 0 {
		t.Fatalf("the density of nothing = %g, want 0", got)
	}
}

func TestDescribe(t *testing.T) {
	scored, err := Analyse([]row.Row{mustNamed(t, "backrounds", 8)}, MinRun)
	if err != nil {
		t.Fatalf("Analyse: %v", err)
	}
	got := scored.Describe()
	for _, fragment := range []string{"1 row(s) on 8", "at the front", "at the back", "named row(s)", "score"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
}
