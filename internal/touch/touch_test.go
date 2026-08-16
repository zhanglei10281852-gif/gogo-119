package touch

import (
	"testing"

	"Belfry/internal/method"
)

// plainBobMinor returns the method most of this file works on.
func plainBobMinor(t *testing.T) method.Method {
	t.Helper()
	built, err := method.Lookup("plain-bob-minor")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	return built
}

// plainHuntMinor returns a method with no calls.
func plainHuntMinor(t *testing.T) method.Method {
	t.Helper()
	built, err := method.Lookup("plain-hunt-minor")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	return built
}

func TestParsePlan(t *testing.T) {
	built := plainBobMinor(t)
	plan, err := ParsePlan("p-s", built)
	if err != nil {
		t.Fatalf("ParsePlan: %v", err)
	}
	if len(plan) != 3 || plan[0] != PlainLead || plan[1] != "-" || plan[2] != "s" {
		t.Fatalf("ParsePlan = %v", plan)
	}
	// Full stops and spaces are separators, and the letters are read in either case.
	spaced, err := ParsePlan("P.-. S", built)
	if err != nil {
		t.Fatalf("ParsePlan: %v", err)
	}
	if len(spaced) != 3 || spaced[2] != "s" {
		t.Fatalf("ParsePlan = %v", spaced)
	}
	for label, text := range map[string]string{
		"nothing":                   "",
		"only separators":           "..  ..",
		"an unknown call":           "pq",
		"an unknown call by itself": "x",
	} {
		if _, err := ParsePlan(text, built); err == nil {
			t.Fatalf("%s: ParsePlan(%q) = nil error, want a failure", label, text)
		}
	}
	// A method with no calls takes plain leads and nothing else.
	if _, err := ParsePlan("ppp", plainHuntMinor(t)); err != nil {
		t.Fatalf("ParsePlan of plain leads: %v", err)
	}
	if _, err := ParsePlan("p-", plainHuntMinor(t)); err == nil {
		t.Fatalf("a call on a method with no calls must be reported")
	}
}

func TestComposeAPlainCourse(t *testing.T) {
	// An empty plan is a plain course.
	rung, err := Compose(plainBobMinor(t), "", 0)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if rung.Length() != 60 {
		t.Fatalf("the touch is %d change(s), want 60", rung.Length())
	}
	if rung.Leads() != 5 {
		t.Fatalf("the touch is %d lead(s), want 5", rung.Leads())
	}
	if !rung.IsTrue() || !rung.ComesRound() {
		t.Fatalf("a plain course is true and comes round, got %v and %v",
			rung.IsTrue(), rung.ComesRound())
	}
	if got := rung.PlanString(); got != "ppppp" {
		t.Fatalf("PlanString = %q, want ppppp", got)
	}
	if got := rung.CallCounts()[PlainLead]; got != 5 {
		t.Fatalf("the plan holds %d plain lead(s), want 5", got)
	}
	if got := rung.CalledLeads(); len(got) != 0 {
		t.Fatalf("a plain course is called at %v", got)
	}
	// The lead heads are the leads plus the row it came round to.
	if len(rung.LeadHeads) != rung.Leads()+1 {
		t.Fatalf("the touch has %d lead head(s) for %d lead(s)", len(rung.LeadHeads), rung.Leads())
	}
	if !rung.LeadHeads[0].IsRounds() {
		t.Fatalf("the first lead head is %s, want rounds", rung.LeadHeads[0])
	}
	if !rung.LeadHeads[len(rung.LeadHeads)-1].IsRounds() {
		t.Fatalf("the last lead head is %s, want rounds", rung.LeadHeads[len(rung.LeadHeads)-1])
	}
}

func TestComposeWithBobs(t *testing.T) {
	// A bob at every other lead of Plain Bob Minor gives a hundred and twenty changes.
	rung, err := Compose(plainBobMinor(t), "p-", 0)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if rung.Length() != 120 {
		t.Fatalf("the touch is %d change(s), want 120", rung.Length())
	}
	if rung.Leads() != 10 {
		t.Fatalf("the touch is %d lead(s), want 10", rung.Leads())
	}
	if !rung.IsTrue() {
		t.Fatalf("the touch is false")
	}
	if !rung.ComesRound() {
		t.Fatalf("the touch does not come round")
	}
	if rung.Repeats != 5 {
		t.Fatalf("the plan was rung %d time(s), want 5", rung.Repeats)
	}
	if got := rung.PlanString(); got != "p-p-p-p-p-" {
		t.Fatalf("PlanString = %q", got)
	}
	counts := rung.CallCounts()
	if counts[PlainLead] != 5 || counts["-"] != 5 || counts["s"] != 0 {
		t.Fatalf("CallCounts = %v", counts)
	}
	called := rung.CalledLeads()
	want := []int{2, 4, 6, 8, 10}
	if len(called) != len(want) {
		t.Fatalf("CalledLeads = %v, want %v", called, want)
	}
	for index := range want {
		if called[index] != want[index] {
			t.Fatalf("CalledLeads = %v, want %v", called, want)
		}
	}
}

func TestComposeAFalseTouch(t *testing.T) {
	// A bob at every lead brings the bells round in six leads, but it rings the same
	// thirty-six rows twice.
	rung, err := Compose(plainBobMinor(t), "--", 0)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if rung.Length() != 72 {
		t.Fatalf("the touch is %d change(s), want 72", rung.Length())
	}
	if rung.ComesRound() != true {
		t.Fatalf("the touch comes round")
	}
	if rung.IsTrue() {
		t.Fatalf("the touch is true, and it rings thirty-six rows twice")
	}
	summary, err := rung.Summarise()
	if err != nil {
		t.Fatalf("Summarise: %v", err)
	}
	if summary.Distinct != 36 {
		t.Fatalf("the touch holds %d distinct row(s), want 36", summary.Distinct)
	}
	if summary.Rounds != 2 {
		t.Fatalf("rounds was rung %d time(s), want 2", summary.Rounds)
	}
}

func TestComposeARepeatCount(t *testing.T) {
	// Asked for one lead, the touch is one lead whether or not it comes round.
	rung, err := Compose(plainBobMinor(t), "-", 1)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if rung.Leads() != 1 || rung.Length() != 12 {
		t.Fatalf("the touch is %d lead(s) and %d change(s), want 1 and 12",
			rung.Leads(), rung.Length())
	}
	if rung.ComesRound() {
		t.Fatalf("one bobbed lead does not come round")
	}
	if rung.Repeats != 1 {
		t.Fatalf("the plan was rung %d time(s), want 1", rung.Repeats)
	}
	// Asked for three, the touch is three leads.
	three, err := Compose(plainBobMinor(t), "-", 3)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if three.Leads() != 3 || three.Length() != 36 {
		t.Fatalf("the touch is %d lead(s) and %d change(s), want 3 and 36",
			three.Leads(), three.Length())
	}
	// Three bobbed leads of Plain Bob Minor do come round, which is why a repeat count of
	// zero would have stopped there too.
	if !three.ComesRound() {
		t.Fatalf("three bobbed leads come round")
	}
	if !three.IsTrue() {
		t.Fatalf("three bobbed leads are true")
	}
}

func TestComposeRejectsBadInput(t *testing.T) {
	built := plainBobMinor(t)
	if _, err := Compose(built, "", -1); err == nil {
		t.Fatalf("a negative repeat count must be reported")
	}
	if _, err := Compose(built, "pq", 0); err == nil {
		t.Fatalf("an unknown call must be reported")
	}
	if _, err := Compose(plainHuntMinor(t), "-", 0); err == nil {
		t.Fatalf("a call on a method with no calls must be reported")
	}
	if _, err := Compose(method.Method{Name: "empty", Stage: 6}, "", 0); err == nil {
		t.Fatalf("a method with no change must be reported")
	}
}

func TestSummariseAndMusic(t *testing.T) {
	rung, err := Compose(plainBobMinor(t), "p-", 0)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	summary, err := rung.Summarise()
	if err != nil {
		t.Fatalf("Summarise: %v", err)
	}
	if summary.Rows != 120 || summary.Distinct != 120 || !summary.True {
		t.Fatalf("Summarise = %+v", summary)
	}
	if summary.Rounds != 1 {
		t.Fatalf("rounds was rung %d time(s), want 1", summary.Rounds)
	}
	scored, err := rung.Music(4)
	if err != nil {
		t.Fatalf("Music: %v", err)
	}
	if scored.Rows != 120 || scored.Stage != 6 {
		t.Fatalf("Music = %+v", scored)
	}
	if scored.MinRun != 4 {
		t.Fatalf("MinRun = %d, want 4", scored.MinRun)
	}
	if _, err := rung.Music(1); err == nil {
		t.Fatalf("a minimum run of one must be reported")
	}
}

func TestShortest(t *testing.T) {
	built := plainBobMinor(t)
	// Of these three plans, pp rings the plain course twice over and is false, p- gives a
	// hundred and twenty, and ss gives seventy-two.
	best, err := Shortest(built, []string{"pp", "p-", "ss"})
	if err != nil {
		t.Fatalf("Shortest: %v", err)
	}
	if best.Length() != 72 {
		t.Fatalf("the shortest touch is %d change(s), want 72", best.Length())
	}
	if !best.IsTrue() || !best.ComesRound() {
		t.Fatalf("the shortest touch is true and comes round")
	}
	if got := best.PlanString(); got != "ssssss" {
		t.Fatalf("PlanString = %q, want ssssss", got)
	}
	// A plan that is false is not a candidate, and if none of them is usable that is
	// reported rather than answered.
	if _, err := Shortest(built, []string{"--", "-s"}); err == nil {
		t.Fatalf("a set of plans that all give false touches must be reported")
	}
	if _, err := Shortest(built, nil); err == nil {
		t.Fatalf("an empty set of plans must be reported")
	}
	// A plan the method cannot ring is skipped rather than failing the search.
	mixed, err := Shortest(built, []string{"pq", "ss"})
	if err != nil {
		t.Fatalf("Shortest: %v", err)
	}
	if mixed.Length() != 72 {
		t.Fatalf("the shortest touch is %d change(s), want 72", mixed.Length())
	}
}
