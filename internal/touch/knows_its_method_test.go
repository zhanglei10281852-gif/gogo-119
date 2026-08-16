package touch

import (
	"strings"
	"testing"
)

// TestComposedTouchKnowsItsMethod checks that a touch can still answer for the method it was
// rung on. A touch is a method plus a plan, and everything about it that is not simply a count
// of rows has to come from the method, so a touch that has lost hold of it can answer nothing.
func TestComposedTouchKnowsItsMethod(t *testing.T) {
	built := plainBobMinor(t)
	rung, err := Compose(built, "p-", 0)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if got := rung.Name(); got != "Plain Bob Minor" {
		t.Fatalf("Name = %q, want Plain Bob Minor", got)
	}
	if got := rung.Stage(); got != 6 {
		t.Fatalf("Stage = %d, want 6", got)
	}
	if got := rung.LeadLength(); got != 12 {
		t.Fatalf("LeadLength = %d, want 12", got)
	}
	back := rung.Method()
	if back.Name != built.Name || back.Stage != built.Stage {
		t.Fatalf("Method = %+v", back)
	}
	if back.LeadLength() != built.LeadLength() {
		t.Fatalf("Method gave a lead of %d change(s), want %d",
			back.LeadLength(), built.LeadLength())
	}
	// The counts and the method agree with each other.
	if rung.Leads()*rung.LeadLength() != rung.Length() {
		t.Fatalf("%d lead(s) of %d change(s) is not %d change(s)",
			rung.Leads(), rung.LeadLength(), rung.Length())
	}
	description := rung.Describe()
	for _, fragment := range []string{"Plain Bob Minor", "on 6", "120 change(s)", "10 lead(s)", "true"} {
		if !strings.Contains(description, fragment) {
			t.Fatalf("Describe = %q, which is missing %q", description, fragment)
		}
	}

	// A plain course answers the same way.
	plain, err := Compose(built, "", 0)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if plain.Name() != "Plain Bob Minor" || plain.Stage() != 6 {
		t.Fatalf("a plain course reports %q on %d", plain.Name(), plain.Stage())
	}

	// So does the shortest touch a search hands back.
	best, err := Shortest(built, []string{"pp", "p-", "ss"})
	if err != nil {
		t.Fatalf("Shortest: %v", err)
	}
	if best.Name() != "Plain Bob Minor" {
		t.Fatalf("the searched touch reports %q", best.Name())
	}
}
