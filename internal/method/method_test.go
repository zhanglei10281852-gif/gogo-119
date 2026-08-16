package method

import (
	"strings"
	"testing"

	"Belfry/internal/notation"
	"Belfry/internal/row"
	"Belfry/internal/truth"
)

// plainBobMinor returns the method the rest of this file works on.
func plainBobMinor(t *testing.T) Method {
	t.Helper()
	built, err := Lookup("plain-bob-minor")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	return built
}

func TestNew(t *testing.T) {
	built, err := New("test", "&-16-16-16,12", 6)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if built.LeadLength() != 12 {
		t.Fatalf("LeadLength = %d, want 12", built.LeadLength())
	}
	if built.Stage != 6 || built.Name != "test" {
		t.Fatalf("New = %+v", built)
	}
	if err := built.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	for label, item := range map[string]struct {
		name, place string
		stage       int
	}{
		"no name":              {"  ", "&-16-16-16,12", 6},
		"no notation":          {"test", "", 6},
		"a bad place":          {"test", "-18-", 6},
		"a cross on odd bells": {"test", "-1-", 5},
		"a bad stage":          {"test", "-16-", 17},
	} {
		if _, err := New(item.name, item.place, item.stage); err == nil {
			t.Fatalf("%s: New = nil error, want a failure", label)
		}
	}
}

func TestValidateRejectsAMethodThatWasNotBuiltHere(t *testing.T) {
	bad := Method{Name: "test", Stage: 6}
	if err := bad.Validate(); err == nil {
		t.Fatalf("a method with no change must be reported")
	}
	unnamed := Method{Stage: 6, Changes: []notation.Change{notation.Cross()}}
	if err := unnamed.Validate(); err == nil {
		t.Fatalf("a method with no name must be reported")
	}
	wrongStage := Method{Name: "test", Stage: 5, Changes: []notation.Change{notation.Cross()}}
	if err := wrongStage.Validate(); err == nil {
		t.Fatalf("a cross on an odd stage must be reported")
	}
}

func TestLead(t *testing.T) {
	built := plainBobMinor(t)
	rounds, err := row.Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	rows, err := built.Lead(rounds)
	if err != nil {
		t.Fatalf("Lead: %v", err)
	}
	if len(rows) != 12 {
		t.Fatalf("Lead gave %d row(s), want 12", len(rows))
	}
	// The half lead of Plain Bob Minor is rounds backwards.
	if got := rows[5].String(); got != "654321" {
		t.Fatalf("the half lead = %s, want 654321", got)
	}
	if got := rows[11].String(); got != "135264" {
		t.Fatalf("the lead head = %s, want 135264", got)
	}
	// The row it started from is not one of the rows it gives back.
	for _, current := range rows {
		if current.IsRounds() {
			t.Fatalf("the lead holds rounds, which is the row it started from")
		}
	}
	if _, err := built.Lead(rounds[:4]); err == nil {
		t.Fatalf("a lead on six rung from a row of four must be reported")
	}
}

func TestLeadHeadAndLeads(t *testing.T) {
	built := plainBobMinor(t)
	head, err := built.LeadHead()
	if err != nil {
		t.Fatalf("LeadHead: %v", err)
	}
	if head.String() != "135264" {
		t.Fatalf("LeadHead = %s, want 135264", head)
	}
	leads, err := built.Leads()
	if err != nil {
		t.Fatalf("Leads: %v", err)
	}
	// The number of leads is the order of the lead head, and nothing else.
	if leads != head.Order() {
		t.Fatalf("Leads = %d and the order of the lead head is %d", leads, head.Order())
	}
	if leads != 5 {
		t.Fatalf("Leads = %d, want 5", leads)
	}
}

func TestPlainCourse(t *testing.T) {
	built := plainBobMinor(t)
	course, err := built.PlainCourse()
	if err != nil {
		t.Fatalf("PlainCourse: %v", err)
	}
	if len(course) != 60 {
		t.Fatalf("the course is %d row(s), want 60", len(course))
	}
	if !course[len(course)-1].IsRounds() {
		t.Fatalf("the course finishes at %s, want rounds", course[len(course)-1])
	}
	// Rounds comes up once, at the end.
	rounds := 0
	for _, current := range course {
		if current.IsRounds() {
			rounds++
		}
	}
	if rounds != 1 {
		t.Fatalf("rounds comes up %d time(s) in the course, want 1", rounds)
	}
	// The course is the leads end to end.
	leads, err := built.Leads()
	if err != nil {
		t.Fatalf("Leads: %v", err)
	}
	if len(course) != leads*built.LeadLength() {
		t.Fatalf("the course is %d row(s) and %d lead(s) of %d is %d",
			len(course), leads, built.LeadLength(), leads*built.LeadLength())
	}
}

func TestLeadHeads(t *testing.T) {
	built := plainBobMinor(t)
	heads, err := built.LeadHeads()
	if err != nil {
		t.Fatalf("LeadHeads: %v", err)
	}
	if len(heads) != 5 {
		t.Fatalf("LeadHeads gave %d head(s), want 5", len(heads))
	}
	if !heads[0].IsRounds() {
		t.Fatalf("the first lead starts at %s, want rounds", heads[0])
	}
	if got := heads[1].String(); got != "135264" {
		t.Fatalf("the second lead starts at %s, want 135264", got)
	}
	// Every lead head is a different row, which is the same thing as the course being made
	// of that many leads.
	seen := map[string]bool{}
	for _, head := range heads {
		if seen[head.String()] {
			t.Fatalf("lead head %s comes up twice", head)
		}
		seen[head.String()] = true
	}
}

func TestHuntBells(t *testing.T) {
	built := plainBobMinor(t)
	hunt, err := built.HuntBells()
	if err != nil {
		t.Fatalf("HuntBells: %v", err)
	}
	if len(hunt) != 1 || hunt[0] != 1 {
		t.Fatalf("HuntBells = %v, want the treble alone", hunt)
	}
	// Plain hunt notated as one cross and one place has no bell that comes back to its own
	// place at the lead head, because its lead is only two changes long.
	hunting, err := Lookup("plain-hunt-minor")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	short, err := hunting.HuntBells()
	if err != nil {
		t.Fatalf("HuntBells: %v", err)
	}
	if len(short) != 0 {
		t.Fatalf("HuntBells = %v, want none", short)
	}
}

func TestPathInLead(t *testing.T) {
	built := plainBobMinor(t)
	treble, err := built.PathInLead(1)
	if err != nil {
		t.Fatalf("PathInLead: %v", err)
	}
	// The treble plain hunts: up to the back and down again, over thirteen rows counting the
	// row it started from.
	want := []int{1, 2, 3, 4, 5, 6, 6, 5, 4, 3, 2, 1, 1}
	if len(treble) != len(want) {
		t.Fatalf("the treble path is %v", treble)
	}
	for index := range want {
		if treble[index] != want[index] {
			t.Fatalf("the treble path is %v, want %v", treble, want)
		}
	}
	second, err := built.PathInLead(2)
	if err != nil {
		t.Fatalf("PathInLead: %v", err)
	}
	// The second makes seconds place at the start of the lead and finishes in thirds.
	if second[0] != 2 || second[1] != 1 || second[2] != 1 {
		t.Fatalf("the path of the second is %v", second)
	}
	if second[len(second)-1] != 4 {
		t.Fatalf("the path of the second finishes at place %d", second[len(second)-1])
	}
	for _, bell := range []int{0, 7, -1} {
		if _, err := built.PathInLead(uint8(bell)); err == nil {
			t.Fatalf("PathInLead(%d) = nil error, want a failure", bell)
		}
	}
}

func TestPath(t *testing.T) {
	built := plainBobMinor(t)
	path, err := built.Path(2)
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if len(path) != 61 {
		t.Fatalf("the path over the course is %d place(s), want 61", len(path))
	}
	if path[0] != 2 || path[len(path)-1] != 2 {
		t.Fatalf("the path starts at %d and finishes at %d, want 2 and 2", path[0], path[len(path)-1])
	}
	// Every bell of a plain course of Plain Bob Minor visits every place.
	for bell := 1; bell <= 6; bell++ {
		current, err := built.Path(uint8(bell))
		if err != nil {
			t.Fatalf("Path(%d): %v", bell, err)
		}
		low, high, err := Extremes(current)
		if err != nil {
			t.Fatalf("Extremes: %v", err)
		}
		if low != 1 || high != 6 {
			t.Fatalf("bell %d covers places %d to %d", bell, low, high)
		}
	}
	if _, err := built.Path(9); err == nil {
		t.Fatalf("a bell that is not in the method must be reported")
	}
}

func TestExtremesAndChanges(t *testing.T) {
	if _, _, err := Extremes(nil); err == nil {
		t.Fatalf("an empty path has no extremes")
	}
	low, high, err := Extremes([]int{3, 1, 4, 1, 5})
	if err != nil {
		t.Fatalf("Extremes: %v", err)
	}
	if low != 1 || high != 5 {
		t.Fatalf("Extremes = %d, %d, want 1 and 5", low, high)
	}
	if got := Changes([]int{1, 2, 2, 3, 3, 3}); got != 2 {
		t.Fatalf("Changes = %d, want 2", got)
	}
	if got := Changes([]int{4}); got != 0 {
		t.Fatalf("Changes of one place = %d, want 0", got)
	}
	// The treble of Plain Bob Minor makes a place twice in a lead, at the back and at the
	// front, and moves in the other ten changes.
	built := plainBobMinor(t)
	treble, err := built.PathInLead(1)
	if err != nil {
		t.Fatalf("PathInLead: %v", err)
	}
	if got := Changes(treble); got != 10 {
		t.Fatalf("the treble moved in %d change(s), want 10", got)
	}
}

func TestCalls(t *testing.T) {
	built := plainBobMinor(t)
	if len(built.Calls) != 2 {
		t.Fatalf("Plain Bob Minor has %d call(s), want 2", len(built.Calls))
	}
	bob, known := built.CallBySymbol("-")
	if !known {
		t.Fatalf("Plain Bob Minor has a bob")
	}
	if bob.Change.String() != "14" {
		t.Fatalf("the bob rings %s, want 14", bob.Change)
	}
	if _, known := built.CallBySymbol("q"); known {
		t.Fatalf("Plain Bob Minor has no call q")
	}
	if got := bob.Describe(); !strings.Contains(got, "bob") || !strings.Contains(got, "14") {
		t.Fatalf("Describe = %q", got)
	}
	plain, err := Lookup("plain-hunt-minor")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if len(plain.Calls) != 0 {
		t.Fatalf("Plain Hunt Minor has %d call(s), want none", len(plain.Calls))
	}
	if _, err := plain.WithCall("-", "bob", "18"); err == nil {
		t.Fatalf("a call that names a place above the back must be reported")
	}
}

func TestLeadWithCall(t *testing.T) {
	built := plainBobMinor(t)
	bob, known := built.CallBySymbol("-")
	if !known {
		t.Fatalf("Plain Bob Minor has a bob")
	}
	rounds, err := row.Rounds(6)
	if err != nil {
		t.Fatalf("Rounds: %v", err)
	}
	called, err := built.LeadWithCall(rounds, bob)
	if err != nil {
		t.Fatalf("LeadWithCall: %v", err)
	}
	if len(called) != 12 {
		t.Fatalf("a called lead is %d row(s), want 12", len(called))
	}
	// A bob makes fourths place instead of seconds at the lead end, so the lead head is a
	// different row from the plain one.
	if got := called[11].String(); got != "123564" {
		t.Fatalf("the lead head after a bob = %s, want 123564", got)
	}
	// Up to the lead end the called lead is the plain one.
	plain, err := built.Lead(rounds)
	if err != nil {
		t.Fatalf("Lead: %v", err)
	}
	for index := 0; index < 11; index++ {
		if !plain[index].Equal(called[index]) {
			t.Fatalf("row %d differs: plain %s, called %s", index+1, plain[index], called[index])
		}
	}
}

func TestCatalogue(t *testing.T) {
	names, err := Names()
	if err != nil {
		t.Fatalf("Names: %v", err)
	}
	if len(names) < 6 {
		t.Fatalf("the catalogue holds %d method(s)", len(names))
	}
	for index := 1; index < len(names); index++ {
		if names[index] <= names[index-1] {
			t.Fatalf("Names came back out of order: %v", names)
		}
	}
	// Every method in the catalogue rings a true plain course that comes round, and the
	// course is exactly as many leads as the lead head says.
	for _, key := range names {
		built, err := Lookup(key)
		if err != nil {
			t.Fatalf("Lookup(%s): %v", key, err)
		}
		if err := built.Validate(); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		course, err := built.PlainCourse()
		if err != nil {
			t.Fatalf("%s: PlainCourse: %v", key, err)
		}
		summary, err := truth.Summarise(truth.Block(course))
		if err != nil {
			t.Fatalf("%s: Summarise: %v", key, err)
		}
		if !summary.True {
			t.Fatalf("%s rings a false plain course", key)
		}
		if !summary.ComesRound {
			t.Fatalf("%s does not come round", key)
		}
		leads, err := built.Leads()
		if err != nil {
			t.Fatalf("%s: Leads: %v", key, err)
		}
		if len(course) != leads*built.LeadLength() {
			t.Fatalf("%s: the course is %d row(s) and %d lead(s) of %d is %d",
				key, len(course), leads, built.LeadLength(), leads*built.LeadLength())
		}
	}
	if _, err := Lookup("stedman-triples"); err == nil {
		t.Fatalf("a method that is not in the catalogue must be reported")
	}
	// The name is read with either case and with surrounding space.
	if _, err := Lookup("  PLAIN-BOB-MINOR "); err != nil {
		t.Fatalf("Lookup with space and capitals: %v", err)
	}
}

func TestKnownCourseLengths(t *testing.T) {
	// These are the lengths this tool rings, worked out from the notation rather than looked
	// up, and they are here so that a change to the arithmetic shows up as a change to them.
	for key, want := range map[string]int{
		"plain-bob-minimus":        24,
		"plain-bob-doubles":        40,
		"plain-bob-minor":          60,
		"plain-bob-triples":        84,
		"plain-bob-major":          112,
		"cambridge-surprise-minor": 120,
		"plain-hunt-minor":         12,
		"plain-hunt-major":         16,
	} {
		built, err := Lookup(key)
		if err != nil {
			t.Fatalf("Lookup(%s): %v", key, err)
		}
		course, err := built.PlainCourse()
		if err != nil {
			t.Fatalf("%s: PlainCourse: %v", key, err)
		}
		if len(course) != want {
			t.Fatalf("%s rings a course of %d, want %d", key, len(course), want)
		}
	}
}

func TestDescribe(t *testing.T) {
	got := plainBobMinor(t).Describe()
	for _, fragment := range []string{"Plain Bob Minor", "on 6", "12 change(s) a lead", "135264", "5 lead(s)"} {
		if !strings.Contains(got, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", got, fragment)
		}
	}
}

func TestParseMethod(t *testing.T) {
	built, err := ParseMethod(strings.Join([]string{
		"# a method file",
		"",
		"name Plain Bob Minor",
		"stage 6",
		"notation &-16-16-16,12",
		"call - bob 14",
		"call s single 1234",
	}, "\n"))
	if err != nil {
		t.Fatalf("ParseMethod: %v", err)
	}
	if built.Name != "Plain Bob Minor" || built.Stage != 6 {
		t.Fatalf("ParseMethod = %+v", built)
	}
	if built.LeadLength() != 12 {
		t.Fatalf("LeadLength = %d, want 12", built.LeadLength())
	}
	if len(built.Calls) != 2 {
		t.Fatalf("the file gave %d call(s), want 2", len(built.Calls))
	}
	bob, known := built.CallBySymbol("-")
	if !known || bob.Change.String() != "14" || bob.Name != "bob" {
		t.Fatalf("the bob read as %+v", bob)
	}
	head, err := built.LeadHead()
	if err != nil {
		t.Fatalf("LeadHead: %v", err)
	}
	if head.String() != "135264" {
		t.Fatalf("the lead head of the method in the file = %s, want 135264", head)
	}
	// A file with no name still gives a usable method.
	unnamed, err := ParseMethod("stage 6\nnotation -16\n")
	if err != nil {
		t.Fatalf("ParseMethod: %v", err)
	}
	if strings.TrimSpace(unnamed.Name) == "" {
		t.Fatalf("a method with no name in the file came back with no name")
	}
	// The keys are read in either case.
	upper, err := ParseMethod("NAME Test\nSTAGE 6\nNOTATION -16\n")
	if err != nil {
		t.Fatalf("ParseMethod: %v", err)
	}
	if upper.Stage != 6 {
		t.Fatalf("ParseMethod = %+v", upper)
	}
}

func TestParseMethodRejectsBadFiles(t *testing.T) {
	for label, text := range map[string]string{
		"nothing":                      "",
		"only a comment":               "# a method file\n",
		"no stage":                     "name Test\nnotation -16\n",
		"no notation":                  "name Test\nstage 6\n",
		"a notation before the stage":  "notation -16\nstage 6\n",
		"a call before the stage":      "call - bob 14\nstage 6\nnotation -16\n",
		"a key with no value":          "stage\n",
		"an unknown key":               "stage 6\nnotation -16\nmethodtype surprise\n",
		"a stage that is not a number": "stage six\nnotation -16\n",
		"a stage out of range":         "stage 20\nnotation -16\n",
		"a bad notation":               "stage 6\nnotation -18-\n",
		"a call with too few values":   "stage 6\nnotation -16\ncall - bob\n",
		"a call with too many values":  "stage 6\nnotation -16\ncall - bob 14 extra\n",
		"a bad call notation":          "stage 6\nnotation -16\ncall - bob 18\n",
	} {
		if _, err := ParseMethod(text); err == nil {
			t.Fatalf("%s: ParseMethod = nil error, want a failure", label)
		}
	}
}
