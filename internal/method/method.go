// Package method turns a place notation into the rows a method rings.
//
// A method is one lead of place notation, rung again and again. What makes that interesting
// is that a lead does not end where it started: it ends at the lead head, a row that is not
// rounds, and the next lead starts from there. So the plain course is as long as it takes the
// lead head to come back to rounds, which is the order of that one permutation, and the
// number of leads is a property of the notation rather than something the ringer chooses.
// Nothing here guesses how long that is: the course is rung until rounds comes up, and a
// notation whose lead head never returns is reported rather than rung forever.
package method

import (
	"fmt"
	"sort"
	"strings"

	"Belfry/internal/notation"
	"Belfry/internal/row"
)

// MaxLeads is how many leads a plain course may take before this package gives up. A lead
// head on sixteen bells can have an order in the thousands, and a study tool has no reason
// to ring one out.
const MaxLeads = 64

// Call is a change rung in place of the last change of a lead.
type Call struct {
	// Symbol is the character a composition writes the call as.
	Symbol string
	Name   string
	// Notation is the place notation the call rings instead of the lead end.
	Notation string
	Change   notation.Change
}

// Describe renders the call for a report.
func (c Call) Describe() string {
	return fmt.Sprintf("%s (%s) rings %s at the lead end", c.Name, c.Symbol, c.Change)
}

// Method is one lead of place notation on a stage.
type Method struct {
	Name     string
	Stage    int
	Notation string
	// Changes is one lead, in the order they are rung.
	Changes []notation.Change
	// Calls are the calls this method is rung with, if any.
	Calls []Call
}

// New reads a method from its place notation.
func New(name, place string, stage int) (Method, error) {
	changes, err := notation.Parse(place, stage)
	if err != nil {
		return Method{}, fmt.Errorf("method %s: %w", name, err)
	}
	if strings.TrimSpace(name) == "" {
		return Method{}, fmt.Errorf("a method needs a name")
	}
	return Method{Name: name, Stage: stage, Notation: place, Changes: changes}, nil
}

// WithCall returns the method with one more call.
func (m Method) WithCall(symbol, name, place string) (Method, error) {
	change, err := notation.ParseChange(place, m.Stage)
	if err != nil {
		return Method{}, fmt.Errorf("method %s, call %s: %w", m.Name, name, err)
	}
	out := m
	out.Calls = append(append([]Call(nil), m.Calls...), Call{
		Symbol: symbol, Name: name, Notation: place, Change: change,
	})
	return out, nil
}

// CallBySymbol finds a call.
func (m Method) CallBySymbol(symbol string) (Call, bool) {
	for _, call := range m.Calls {
		if call.Symbol == symbol {
			return call, true
		}
	}
	return Call{}, false
}

// LeadLength is how many changes one lead holds.
func (m Method) LeadLength() int { return len(m.Changes) }

// Validate checks the method over.
func (m Method) Validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("a method needs a name")
	}
	if len(m.Changes) == 0 {
		return fmt.Errorf("method %s has no change", m.Name)
	}
	for number, change := range m.Changes {
		if err := change.Validate(m.Stage); err != nil {
			return fmt.Errorf("method %s, change %d: %w", m.Name, number+1, err)
		}
	}
	for _, call := range m.Calls {
		if err := call.Change.Validate(m.Stage); err != nil {
			return fmt.Errorf("method %s, call %s: %w", m.Name, call.Name, err)
		}
	}
	return nil
}

// Lead rings one lead from a row and returns the rows it reaches, the lead head last. The
// row it started from is not among them, because a course is a list of rows in which every
// row appears once.
func (m Method) Lead(start row.Row) ([]row.Row, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	if start.Stage() != m.Stage {
		return nil, fmt.Errorf("method %s is on %d bells and %s is on %d",
			m.Name, m.Stage, start, start.Stage())
	}
	return notation.Apply(m.Changes, start)
}

// LeadWithCall rings one lead with the last change replaced by a call.
func (m Method) LeadWithCall(start row.Row, call Call) ([]row.Row, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	changes := append([]notation.Change(nil), m.Changes...)
	changes[len(changes)-1] = call.Change
	return notation.Apply(changes, start)
}

// LeadHead returns the row one lead reaches from rounds, which is the permutation the whole
// lead stands for.
func (m Method) LeadHead() (row.Row, error) {
	rounds, err := row.Rounds(m.Stage)
	if err != nil {
		return nil, err
	}
	rows, err := m.Lead(rounds)
	if err != nil {
		return nil, err
	}
	return rows[len(rows)-1], nil
}

// Leads is how many leads a plain course takes, which is the order of the lead head.
func (m Method) Leads() (int, error) {
	head, err := m.LeadHead()
	if err != nil {
		return 0, err
	}
	leads := head.Order()
	if leads > MaxLeads {
		return 0, fmt.Errorf("method %s has a lead head of order %d, which is more than the %d leads this tool rings",
			m.Name, leads, MaxLeads)
	}
	return leads, nil
}

// PlainCourse rings the method from rounds until rounds comes up again, and returns the
// rows without the rounds it started from.
func (m Method) PlainCourse() ([]row.Row, error) {
	rounds, err := row.Rounds(m.Stage)
	if err != nil {
		return nil, err
	}
	out := []row.Row{}
	current := rounds
	for lead := 0; lead < MaxLeads; lead++ {
		rows, err := m.Lead(current)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
		current = rows[len(rows)-1]
		if current.IsRounds() {
			return out, nil
		}
	}
	return nil, fmt.Errorf("method %s did not come round in %d leads", m.Name, MaxLeads)
}

// LeadHeads returns the row each lead of the plain course starts from, rounds first.
func (m Method) LeadHeads() ([]row.Row, error) {
	leads, err := m.Leads()
	if err != nil {
		return nil, err
	}
	rounds, err := row.Rounds(m.Stage)
	if err != nil {
		return nil, err
	}
	out := []row.Row{rounds}
	current := rounds
	for lead := 1; lead < leads; lead++ {
		rows, err := m.Lead(current)
		if err != nil {
			return nil, err
		}
		current = rows[len(rows)-1]
		out = append(out, current)
	}
	return out, nil
}

// HuntBells returns the bells that come back to their own place at every lead head, which
// are the bells whose work is the same lead after lead.
func (m Method) HuntBells() ([]uint8, error) {
	head, err := m.LeadHead()
	if err != nil {
		return nil, err
	}
	out := []uint8{}
	for place, bell := range head {
		if int(bell) == place+1 {
			out = append(out, bell)
		}
	}
	return out, nil
}

// PathInLead returns the places a bell strikes in over one lead from rounds, starting with
// the place it strikes in rounds.
func (m Method) PathInLead(bell uint8) ([]int, error) {
	rounds, err := row.Rounds(m.Stage)
	if err != nil {
		return nil, err
	}
	if int(bell) < 1 || int(bell) > m.Stage {
		return nil, fmt.Errorf("bell %d is not one of the %d bells", bell, m.Stage)
	}
	rows, err := m.Lead(rounds)
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(rows)+1)
	start, err := rounds.PlaceOf(bell)
	if err != nil {
		return nil, err
	}
	out = append(out, start)
	for _, current := range rows {
		place, err := current.PlaceOf(bell)
		if err != nil {
			return nil, err
		}
		out = append(out, place)
	}
	return out, nil
}

// Path returns the places a bell strikes in over the whole plain course, starting with the
// place it strikes in rounds.
func (m Method) Path(bell uint8) ([]int, error) {
	rounds, err := row.Rounds(m.Stage)
	if err != nil {
		return nil, err
	}
	if int(bell) < 1 || int(bell) > m.Stage {
		return nil, fmt.Errorf("bell %d is not one of the %d bells", bell, m.Stage)
	}
	course, err := m.PlainCourse()
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(course)+1)
	start, err := rounds.PlaceOf(bell)
	if err != nil {
		return nil, err
	}
	out = append(out, start)
	for _, current := range course {
		place, err := current.PlaceOf(bell)
		if err != nil {
			return nil, err
		}
		out = append(out, place)
	}
	return out, nil
}

// Extremes returns the lowest and highest place a bell reaches in its path, which is what
// tells a hunt bell that stays in the lower half from one that covers every place.
func Extremes(path []int) (int, int, error) {
	if len(path) == 0 {
		return 0, 0, fmt.Errorf("an empty path has no extremes")
	}
	low, high := path[0], path[0]
	for _, place := range path {
		if place < low {
			low = place
		}
		if place > high {
			high = place
		}
	}
	return low, high, nil
}

// Changes counts how many times a place in a path differs from the one before it, which is
// how many of the changes that bell actually moved in.
func Changes(path []int) int {
	moved := 0
	for index := 1; index < len(path); index++ {
		if path[index] != path[index-1] {
			moved++
		}
	}
	return moved
}

// Describe renders the method for a report.
func (m Method) Describe() string {
	leads, err := m.Leads()
	if err != nil {
		return fmt.Sprintf("%s on %d, %d change(s) a lead, %v", m.Name, m.Stage, m.LeadLength(), err)
	}
	head, err := m.LeadHead()
	if err != nil {
		return fmt.Sprintf("%s on %d, %d change(s) a lead, %v", m.Name, m.Stage, m.LeadLength(), err)
	}
	return fmt.Sprintf("%s on %d, %d change(s) a lead, lead head %s, %d lead(s), %d change(s) a course",
		m.Name, m.Stage, m.LeadLength(), head, leads, leads*m.LeadLength())
}

// Catalogue returns the methods this tool knows, keyed by name.
//
// The list is short on purpose. Every entry is checked by this tool for coming round, for
// truth and for the number of leads it claims, and the methods command prints those checks
// so that a reader can see them rather than take them on trust.
func Catalogue() (map[string]Method, error) {
	out := map[string]Method{}
	add := func(key, name, place string, stage int) error {
		built, err := New(name, place, stage)
		if err != nil {
			return err
		}
		out[key] = built
		return nil
	}
	withCalls := func(key string) error {
		built, err := out[key].WithCall("-", "bob", "14")
		if err != nil {
			return err
		}
		built, err = built.WithCall("s", "single", "1234")
		if err != nil {
			return err
		}
		out[key] = built
		return nil
	}
	for _, item := range []struct {
		key, name, place string
		stage            int
	}{
		{"plain-hunt-minor", "Plain Hunt Minor", "-16", 6},
		{"plain-hunt-major", "Plain Hunt Major", "-18", 8},
		{"plain-bob-minimus", "Plain Bob Minimus", "&-14-14,12", 4},
		{"plain-bob-doubles", "Plain Bob Doubles", "&5.1.5.1.5,125", 5},
		{"plain-bob-minor", "Plain Bob Minor", "&-16-16-16,12", 6},
		{"plain-bob-triples", "Plain Bob Triples", "&7.1.7.1.7.1.7,127", 7},
		{"plain-bob-major", "Plain Bob Major", "&-18-18-18-18,12", 8},
		{"cambridge-surprise-minor", "Cambridge Surprise Minor", "&-36-14-12-36-14-56,16", 6},
	} {
		if err := add(item.key, item.name, item.place, item.stage); err != nil {
			return nil, err
		}
	}
	for _, key := range []string{"plain-bob-minor", "plain-bob-major"} {
		if err := withCalls(key); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Names returns the catalogue keys in order.
func Names() ([]string, error) {
	catalogue, err := Catalogue()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(catalogue))
	for key := range catalogue {
		out = append(out, key)
	}
	sort.Strings(out)
	return out, nil
}

// Lookup finds a method in the catalogue.
func Lookup(key string) (Method, error) {
	catalogue, err := Catalogue()
	if err != nil {
		return Method{}, err
	}
	built, known := catalogue[strings.ToLower(strings.TrimSpace(key))]
	if !known {
		names, err := Names()
		if err != nil {
			return Method{}, err
		}
		return Method{}, fmt.Errorf("no method called %q; the ones this tool knows are %s",
			key, strings.Join(names, ", "))
	}
	return built, nil
}

// ParseMethod reads a method from the small file format this tool takes.
//
// Each line is a key and its value, separated by spaces; a line starting with a hash is a
// comment and a blank line is skipped. The keys are name, stage, notation and call, and call
// takes three values of its own: the symbol a composition writes it as, its name, and the
// place notation it rings at the lead end. The stage has to come before the notation and
// before any call, because neither of those can be read without knowing how many bells there
// are.
//
//	name Plain Bob Minor
//	stage 6
//	notation &-16-16-16,12
//	call - bob 14
//	call s single 1234
func ParseMethod(text string) (Method, error) {
	out := Method{}
	place := ""
	for number, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			return Method{}, fmt.Errorf("method line %d: %q has a key and no value", number+1, trimmed)
		}
		key, rest := fields[0], fields[1:]
		switch strings.ToLower(key) {
		case "name":
			out.Name = strings.Join(rest, " ")
		case "stage":
			stage, err := parseStage(rest[0])
			if err != nil {
				return Method{}, fmt.Errorf("method line %d: %w", number+1, err)
			}
			out.Stage = stage
		case "notation":
			if out.Stage == 0 {
				return Method{}, fmt.Errorf("method line %d: the stage has to be given before the notation",
					number+1)
			}
			place = rest[0]
			changes, err := notation.Parse(place, out.Stage)
			if err != nil {
				return Method{}, fmt.Errorf("method line %d: %w", number+1, err)
			}
			out.Notation = place
			out.Changes = changes
		case "call":
			if out.Stage == 0 {
				return Method{}, fmt.Errorf("method line %d: the stage has to be given before a call",
					number+1)
			}
			if len(rest) != 3 {
				return Method{}, fmt.Errorf("method line %d: a call needs a symbol, a name and a notation, got %d value(s)",
					number+1, len(rest))
			}
			change, err := notation.ParseChange(rest[2], out.Stage)
			if err != nil {
				return Method{}, fmt.Errorf("method line %d: %w", number+1, err)
			}
			out.Calls = append(out.Calls, Call{
				Symbol: rest[0], Name: rest[1], Notation: rest[2], Change: change,
			})
		default:
			return Method{}, fmt.Errorf("method line %d: %q is not one of name, stage, notation, call",
				number+1, key)
		}
	}
	if out.Stage == 0 {
		return Method{}, fmt.Errorf("a method file needs a stage")
	}
	if len(out.Changes) == 0 {
		return Method{}, fmt.Errorf("a method file needs a notation")
	}
	if strings.TrimSpace(out.Name) == "" {
		out.Name = "the method in the file"
	}
	if err := out.Validate(); err != nil {
		return Method{}, err
	}
	return out, nil
}

// parseStage reads a stage.
func parseStage(text string) (int, error) {
	stage := 0
	for index := 0; index < len(text); index++ {
		digit := text[index]
		if digit < '0' || digit > '9' {
			return 0, fmt.Errorf("stage %q is not a number", text)
		}
		stage = stage*10 + int(digit-'0')
		if stage > 1000 {
			return 0, fmt.Errorf("stage %q is not a number of bells", text)
		}
	}
	if stage < row.MinStage || stage > row.MaxStage {
		return 0, fmt.Errorf("stage %d is outside the range %d to %d", stage, row.MinStage, row.MaxStage)
	}
	return stage, nil
}
