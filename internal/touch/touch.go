// Package touch rings a method with calls and reports what came out.
//
// A touch is a method plus a plan: which leads are rung plain and which are called. The call
// replaces the last change of the lead, which sends the bells round a different course, and
// the whole point of a plan is to bring the bells back to rounds having rung no row twice.
// Neither of those is guaranteed by anything, so both are checked here rather than assumed.
//
// A touch keeps hold of the method it was rung on. Everything a caller asks about a touch
// afterwards, from its stage to its name to the music in it, is answered from that method,
// so a touch that has been separated from it can answer nothing at all.
package touch

import (
	"fmt"
	"sort"
	"strings"

	"Belfry/internal/method"
	"Belfry/internal/music"
	"Belfry/internal/row"
	"Belfry/internal/truth"
)

// MaxLeads is how many leads a touch may take before this package gives up.
const MaxLeads = 128

// PlainLead is the symbol for a lead rung with no call.
const PlainLead = "p"

// Touch is a method rung to a plan.
type Touch struct {
	// method is the method the touch was rung on, and the source of every answer below
	// that is not simply a count of rows.
	method *method.Method
	// Plan is the call rung at each lead, PlainLead for a lead rung plain.
	Plan []string
	// Rows holds every row rung, in order, not including the rounds it started from.
	Rows truth.Block
	// LeadHeads holds the row each lead started from, rounds first.
	LeadHeads []row.Row
	// Repeats is how many times the plan was rung through.
	Repeats int
}

// ParsePlan reads a plan: one symbol per lead, with full stops and spaces ignored.
func ParsePlan(text string, m method.Method) ([]string, error) {
	out := []string{}
	for index := 0; index < len(text); index++ {
		symbol := string(text[index])
		switch symbol {
		case ".", " ", "\t":
			continue
		case "p", "P":
			out = append(out, PlainLead)
			continue
		}
		lower := strings.ToLower(symbol)
		if _, known := m.CallBySymbol(lower); !known {
			available := []string{PlainLead}
			for _, call := range m.Calls {
				available = append(available, call.Symbol)
			}
			return nil, fmt.Errorf("%s has no call %q; the symbols it takes are %s",
				m.Name, symbol, strings.Join(available, ", "))
		}
		out = append(out, lower)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("a plan needs at least one lead")
	}
	return out, nil
}

// Compose rings a method to a plan.
//
// A repeat count of zero means ring the plan over and over until rounds comes up at a lead
// head, which is how a composer states a touch that is a plan repeated a few times without
// having to count the repeats.
func Compose(m method.Method, plan string, repeat int) (Touch, error) {
	if err := m.Validate(); err != nil {
		return Touch{}, err
	}
	if repeat < 0 {
		return Touch{}, fmt.Errorf("a touch cannot be rung %d times", repeat)
	}
	pattern := []string{PlainLead}
	if strings.TrimSpace(plan) != "" {
		parsed, err := ParsePlan(plan, m)
		if err != nil {
			return Touch{}, err
		}
		pattern = parsed
	}
	rounds, err := row.Rounds(m.Stage)
	if err != nil {
		return Touch{}, err
	}
	held := m
	out := Touch{
		method:    &held,
		Plan:      []string{},
		Rows:      truth.Block{},
		LeadHeads: []row.Row{rounds},
	}
	current := rounds
	for lead := 0; lead < MaxLeads; lead++ {
		if repeat > 0 && lead >= repeat*len(pattern) {
			out.Repeats = repeat
			return out, nil
		}
		if repeat == 0 && lead > 0 && lead%len(pattern) == 0 && current.IsRounds() {
			out.Repeats = lead / len(pattern)
			return out, nil
		}
		symbol := pattern[lead%len(pattern)]
		var rows []row.Row
		if symbol == PlainLead {
			rows, err = m.Lead(current)
		} else {
			call, known := m.CallBySymbol(symbol)
			if !known {
				return Touch{}, fmt.Errorf("%s has no call %q", m.Name, symbol)
			}
			rows, err = m.LeadWithCall(current, call)
		}
		if err != nil {
			return Touch{}, err
		}
		out.Plan = append(out.Plan, symbol)
		out.Rows = append(out.Rows, rows...)
		current = rows[len(rows)-1]
		out.LeadHeads = append(out.LeadHeads, current)
	}
	if repeat == 0 {
		return Touch{}, fmt.Errorf("%s to the plan %s did not come round in %d leads",
			m.Name, plan, MaxLeads)
	}
	out.Repeats = repeat
	return out, nil
}

// Method returns the method the touch was rung on.
func (t Touch) Method() method.Method { return *t.method }

// Name is the name of the method the touch was rung on.
func (t Touch) Name() string { return t.method.Name }

// Stage is how many bells the touch is on.
func (t Touch) Stage() int { return t.method.Stage }

// LeadLength is how many changes one lead of the method holds.
func (t Touch) LeadLength() int { return t.method.LeadLength() }

// Length is how many rows the touch holds.
func (t Touch) Length() int { return len(t.Rows) }

// Leads is how many leads the touch holds.
func (t Touch) Leads() int { return len(t.Plan) }

// ComesRound reports whether the touch finishes in rounds.
func (t Touch) ComesRound() bool { return t.Rows.ComesRound() }

// IsTrue reports whether the touch rings no row twice.
func (t Touch) IsTrue() bool { return t.Rows.IsTrue() }

// CallCounts counts the leads rung to each symbol.
func (t Touch) CallCounts() map[string]int {
	out := map[string]int{}
	for _, symbol := range t.Plan {
		out[symbol]++
	}
	return out
}

// CalledLeads returns the positions of the called leads, counting leads from one.
func (t Touch) CalledLeads() []int {
	out := []int{}
	for index, symbol := range t.Plan {
		if symbol != PlainLead {
			out = append(out, index+1)
		}
	}
	return out
}

// PlanString renders the plan.
func (t Touch) PlanString() string { return strings.Join(t.Plan, "") }

// Summarise reports the truth of the touch.
func (t Touch) Summarise() (truth.Summary, error) { return truth.Summarise(t.Rows) }

// Music scores the touch.
func (t Touch) Music(minRun int) (music.Report, error) { return music.Analyse(t.Rows, minRun) }

// Describe renders the touch for a report.
func (t Touch) Describe() string {
	verdict := "false"
	if t.IsTrue() {
		verdict = "true"
	}
	round := "does not come round"
	if t.ComesRound() {
		round = "comes round"
	}
	return fmt.Sprintf("%d change(s) of %s on %d, %d lead(s) to the plan %s, %s, %s",
		t.Length(), t.Name(), t.Stage(), t.Leads(), t.PlanString(), verdict, round)
}

// Shortest looks for the shortest true touch that comes round out of the plans given, which
// is the smallest useful thing a search over plans can answer.
func Shortest(m method.Method, plans []string) (Touch, error) {
	if len(plans) == 0 {
		return Touch{}, fmt.Errorf("no plan was given")
	}
	ordered := append([]string(nil), plans...)
	sort.Strings(ordered)
	best := Touch{}
	found := false
	for _, plan := range ordered {
		candidate, err := Compose(m, plan, 0)
		if err != nil {
			continue
		}
		if !candidate.IsTrue() || !candidate.ComesRound() {
			continue
		}
		if !found || candidate.Length() < best.Length() {
			best = candidate
			found = true
		}
	}
	if !found {
		return Touch{}, fmt.Errorf("none of the %d plan(s) gave a true touch of %s that comes round",
			len(plans), m.Name)
	}
	return best, nil
}
