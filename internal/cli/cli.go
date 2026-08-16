// Package cli is the Belfry command surface.
//
// Exit codes are part of the contract: 0 means the command ran and produced an answer, 1
// means it could not run, and 2 means it ran and there was nothing to report. The last one
// earns its place here because a search over plans that finds no true touch, and a block
// with no music in it, are both answers a script has to be able to act on.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"Belfry/internal/method"
	"Belfry/internal/music"
	"Belfry/internal/notation"
	"Belfry/internal/report"
	"Belfry/internal/row"
	"Belfry/internal/touch"
	"Belfry/internal/truth"
)

// Version identifies the build.
const Version = "belfry 1.0.0"

// Exit codes.
const (
	ExitOK    = 0
	ExitError = 1
	ExitEmpty = 2
)

// MaxPrintedRows is how many rows a command prints before it prints lead heads instead.
const MaxPrintedRows = 100

// command is one subcommand.
type command struct {
	name    string
	summary string
	run     func(args []string, stdout, stderr io.Writer) (int, error)
}

// commands returns the subcommand table.
func commands() map[string]command {
	out := map[string]command{}
	for _, item := range []command{
		{"row", "read one row and report its structure", runRow},
		{"notation", "read a place notation and ring it once from rounds", runNotation},
		{"course", "ring the plain course of a method", runCourse},
		{"line", "the path one bell takes through a plain course", runLine},
		{"truth", "check a course or a touch for repeated rows", runTruth},
		{"music", "score a block for runs and named rows", runMusic},
		{"touch", "ring a method to a plan of calls", runTouch},
		{"search", "look for the shortest true touch over the plans of a length", runSearch},
		{"methods", "the methods this tool knows, with their checks", runMethods},
		{"report", "one figure per package for a method", runReport},
	} {
		out[item.name] = item
	}
	return out
}

// Run dispatches one invocation.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return ExitError
	}
	switch args[0] {
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, Version)
		fmt.Fprintln(stdout, "study tool only: a teaching implementation of change ringing arithmetic")
		return ExitOK
	case "help", "--help", "-h":
		usage(stdout)
		return ExitOK
	}
	chosen, known := commands()[args[0]]
	if !known {
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		usage(stderr)
		return ExitError
	}
	code, err := chosen.run(args[1:], stdout, stderr)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	return code
}

// usage prints the command surface.
func usage(writer io.Writer) {
	fmt.Fprintln(writer, Version)
	fmt.Fprintln(writer, "study tool only: a teaching implementation of change ringing arithmetic")
	fmt.Fprintln(writer, "")
	fmt.Fprintln(writer, "usage: belfry <command> [flags]")
	fmt.Fprintln(writer, "")
	table := report.Table{Gap: 2}
	names := make([]string, 0, len(commands()))
	for name := range commands() {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		table.AddRow("  "+name, commands()[name].summary)
	}
	fmt.Fprint(writer, table.Render())
	fmt.Fprintln(writer, "")
	fmt.Fprintln(writer, "exit codes: 0 produced an answer, 1 could not run, 2 ran and found nothing")
	if names, err := method.Names(); err == nil {
		fmt.Fprintln(writer, "methods: "+strings.Join(names, ", "))
	}
	fmt.Fprintln(writer, "named rows: "+strings.Join(music.Names(), ", "))
	fmt.Fprintln(writer, "")
	fmt.Fprintln(writer, "the named rows and the music weights are this tool's own")
}

// parse reads the flags of one subcommand. A request for help is a successful run rather
// than a failure, and a bad flag reports itself once instead of once per layer.
func parse(set *flag.FlagSet, args []string, stdout, stderr io.Writer) (int, bool) {
	set.SetOutput(io.Discard)
	err := set.Parse(args)
	switch {
	case err == nil:
		return ExitOK, true
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(stdout, "%s - %s\n\n", set.Name(), commands()[set.Name()].summary)
		set.SetOutput(stdout)
		set.PrintDefaults()
		return ExitOK, false
	default:
		fmt.Fprintln(stderr, err)
		set.SetOutput(stderr)
		set.PrintDefaults()
		return ExitError, false
	}
}

// methodFlags declares the flags every command that needs a method shares.
type methodFlags struct {
	name     *string
	notation *string
	stage    *int
	file     *string
}

// declareMethod adds the method flags to a set.
func declareMethod(set *flag.FlagSet) *methodFlags {
	return &methodFlags{
		name:     set.String("method", "plain-bob-minor", "method from the catalogue"),
		notation: set.String("notation", "", "place notation to use instead of a catalogue method"),
		stage:    set.Int("stage", 0, "number of bells, needed with -notation"),
		file:     set.String("file", "", "read the method from this file"),
	}
}

// resolve returns the method a command should work on.
func (m *methodFlags) resolve() (method.Method, error) {
	if strings.TrimSpace(*m.file) != "" {
		if strings.TrimSpace(*m.notation) != "" {
			return method.Method{}, fmt.Errorf("give either -file or -notation, not both")
		}
		text, err := os.ReadFile(*m.file)
		if err != nil {
			return method.Method{}, err
		}
		built, err := method.ParseMethod(string(text))
		if err != nil {
			return method.Method{}, fmt.Errorf("%s: %w", *m.file, err)
		}
		if *m.stage != 0 && *m.stage != built.Stage {
			return method.Method{}, fmt.Errorf("%s is on %d bells, not %d", built.Name, built.Stage, *m.stage)
		}
		return built, nil
	}
	if strings.TrimSpace(*m.notation) == "" {
		built, err := method.Lookup(*m.name)
		if err != nil {
			return method.Method{}, err
		}
		if *m.stage != 0 && *m.stage != built.Stage {
			return method.Method{}, fmt.Errorf("%s is on %d bells, not %d", built.Name, built.Stage, *m.stage)
		}
		return built, nil
	}
	if *m.stage == 0 {
		return method.Method{}, fmt.Errorf("a place notation needs -stage to say how many bells it is on")
	}
	return method.New("the given notation", *m.notation, *m.stage)
}

// planFlags declares the flags a command that rings a touch shares.
type planFlags struct {
	plan   *string
	repeat *int
}

// declarePlan adds the plan flags to a set.
func declarePlan(set *flag.FlagSet) *planFlags {
	return &planFlags{
		plan:   set.String("plan", "", "call at each lead, p for plain, empty for a plain course"),
		repeat: set.Int("repeat", 0, "times to ring the plan, or 0 to ring until rounds"),
	}
}

// block returns the rows a command should work on, and a label for them.
func block(flags *methodFlags, plan *planFlags) (method.Method, truth.Block, string, error) {
	built, err := flags.resolve()
	if err != nil {
		return method.Method{}, nil, "", err
	}
	if plan == nil || (strings.TrimSpace(*plan.plan) == "" && *plan.repeat == 0) {
		course, err := built.PlainCourse()
		if err != nil {
			return method.Method{}, nil, "", err
		}
		return built, truth.Block(course), fmt.Sprintf("%s, plain course", built.Name), nil
	}
	rung, err := touch.Compose(built, *plan.plan, *plan.repeat)
	if err != nil {
		return method.Method{}, nil, "", err
	}
	label := fmt.Sprintf("%s, plan %s", built.Name, rung.PlanString())
	return built, rung.Rows, label, nil
}

// runRow reads one row and reports its structure.
func runRow(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("row", flag.ContinueOnError)
	text := set.String("row", "", "the row to read")
	name := set.String("name", "", "a named row to use instead of -row")
	stage := set.Int("stage", 0, "number of bells, needed with -name")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	var current row.Row
	var err error
	switch {
	case strings.TrimSpace(*name) != "":
		if *stage == 0 {
			return ExitError, fmt.Errorf("a named row needs -stage to say how many bells it is on")
		}
		current, err = music.NamedRow(*name, *stage)
	case strings.TrimSpace(*text) != "":
		current, err = row.Parse(*text)
	default:
		if *stage == 0 {
			return ExitError, fmt.Errorf("give a row with -row, or a name with -name and -stage")
		}
		current, err = row.Rounds(*stage)
	}
	if err != nil {
		return ExitError, err
	}
	rounds, err := row.Rounds(current.Stage())
	if err != nil {
		return ExitError, err
	}
	distance, err := row.Distance(current, rounds)
	if err != nil {
		return ExitError, err
	}
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("row", current.String())
	table.AddRow("stage", report.Int(current.Stage()))
	table.AddRow("rounds", rounds.String())
	table.AddRow("is rounds", report.Bool(current.IsRounds()))
	table.AddRow("parity", parityName(current))
	table.AddRow("order", report.Int(current.Order()))
	table.AddRow("cycles", cycleText(current))
	table.AddRow("inverse", current.Inverse().String())
	table.AddRow("places moved from rounds", report.Int(distance))
	table.AddRow("leading run", report.Int(music.LeadingRun(current)))
	table.AddRow("trailing run", report.Int(music.TrailingRun(current)))
	named := music.NameOf(current)
	if named == "" {
		named = "none"
	}
	table.AddRow("name", named)
	fmt.Fprint(stdout, table.Render())
	places := report.Table{
		Header:     []string{"place", "bell"},
		Alignments: []report.Alignment{report.AlignRight, report.AlignRight},
	}
	for place := 1; place <= current.Stage(); place++ {
		bell, err := current.BellAt(place)
		if err != nil {
			return ExitError, err
		}
		symbol, err := row.Symbol(bell)
		if err != nil {
			return ExitError, err
		}
		places.AddRow(report.Int(place), string(symbol))
	}
	fmt.Fprint(stdout, "\n"+places.Render())
	return ExitOK, nil
}

// parityName renders the parity of a row.
func parityName(r row.Row) string {
	if r.IsEven() {
		return "even"
	}
	return "odd"
}

// cycleText renders the cycle structure of a row.
func cycleText(r row.Row) string {
	parts := make([]string, 0, r.Stage())
	for _, cycle := range r.Cycles() {
		text := make([]byte, 0, len(cycle))
		for _, bell := range cycle {
			symbol, err := row.Symbol(bell)
			if err != nil {
				symbol = '?'
			}
			text = append(text, symbol)
		}
		parts = append(parts, "("+string(text)+")")
	}
	return strings.Join(parts, "")
}

// runNotation reads a place notation and rings it once from rounds.
func runNotation(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("notation", flag.ContinueOnError)
	flags := declareMethod(set)
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	built, err := flags.resolve()
	if err != nil {
		return ExitError, err
	}
	rounds, err := row.Rounds(built.Stage)
	if err != nil {
		return ExitError, err
	}
	rows, err := built.Lead(rounds)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "%s on %d, notation %s\n\n", built.Name, built.Stage, built.Notation)
	table := report.Table{
		Header: []string{"change", "notation", "places", "row", "parity"},
		Alignments: []report.Alignment{
			report.AlignRight, report.AlignRight, report.AlignRight,
			report.AlignLeft, report.AlignRight,
		},
	}
	table.AddRow("0", "", "", rounds.String(), parityName(rounds))
	for index, change := range built.Changes {
		places := "all swap"
		if !change.IsCross() {
			places = report.Ints(change.Places())
		}
		table.AddRow(report.Int(index+1), change.String(), places,
			rows[index].String(), parityName(rows[index]))
	}
	fmt.Fprint(stdout, table.Render())
	head := rows[len(rows)-1]
	summary := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	summary.AddRow("changes in a lead", report.Int(built.LeadLength()))
	summary.AddRow("written back out", notation.Format(built.Changes))
	summary.AddRow("palindromic", report.Bool(notation.IsPalindromic(built.Changes)))
	summary.AddRow("lead head", head.String())
	summary.AddRow("order of the lead head", report.Int(head.Order()))
	summary.AddRow("cycles of the lead head", cycleText(head))
	hunt, err := built.HuntBells()
	if err != nil {
		return ExitError, err
	}
	summary.AddRow("hunt bells", bellText(hunt))
	fmt.Fprint(stdout, "\n"+summary.Render())
	return ExitOK, nil
}

// bellText renders a list of bells.
func bellText(bells []uint8) string {
	if len(bells) == 0 {
		return "none"
	}
	text := make([]byte, 0, len(bells))
	for _, bell := range bells {
		symbol, err := row.Symbol(bell)
		if err != nil {
			symbol = '?'
		}
		text = append(text, symbol)
	}
	return string(text)
}

// runCourse rings the plain course of a method.
func runCourse(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("course", flag.ContinueOnError)
	flags := declareMethod(set)
	heads := set.Bool("heads", false, "print the lead heads only")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	built, err := flags.resolve()
	if err != nil {
		return ExitError, err
	}
	course, err := built.PlainCourse()
	if err != nil {
		return ExitError, err
	}
	leads, err := built.Leads()
	if err != nil {
		return ExitError, err
	}
	leadHeads, err := built.LeadHeads()
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "%s on %d, notation %s\n\n", built.Name, built.Stage, built.Notation)
	if *heads || len(course) > MaxPrintedRows {
		table := report.Table{
			Header:     []string{"lead", "lead head", "cycles"},
			Alignments: []report.Alignment{report.AlignRight, report.AlignLeft, report.AlignLeft},
		}
		for index, head := range leadHeads {
			table.AddRow(report.Int(index+1), head.String(), cycleText(head))
		}
		fmt.Fprint(stdout, table.Render())
		if !*heads {
			fmt.Fprintf(stdout, "\nthe course is %d rows, which is more than the %d this tool prints, so only the lead heads are shown\n",
				len(course), MaxPrintedRows)
		}
	} else {
		table := report.Table{
			Header: []string{"row", "lead", "place in lead", "", "music"},
			Alignments: []report.Alignment{
				report.AlignRight, report.AlignRight, report.AlignRight,
				report.AlignLeft, report.AlignLeft,
			},
		}
		for index, current := range course {
			lead := index/built.LeadLength() + 1
			place := index%built.LeadLength() + 1
			marks := []string{}
			if place == built.LeadLength() {
				marks = append(marks, "lead head")
			}
			if name := music.NameOf(current); name != "" {
				marks = append(marks, name)
			}
			if length := music.LeadingRun(current); length >= music.MinRun {
				marks = append(marks, fmt.Sprintf("run of %d at the front", length))
			}
			if length := music.TrailingRun(current); length >= music.MinRun {
				marks = append(marks, fmt.Sprintf("run of %d at the back", length))
			}
			table.AddRow(report.Int(index+1), report.Int(lead), report.Int(place),
				current.String(), strings.Join(marks, ", "))
		}
		fmt.Fprint(stdout, table.Render())
	}
	summary, err := truth.Summarise(truth.Block(course))
	if err != nil {
		return ExitError, err
	}
	hunt, err := built.HuntBells()
	if err != nil {
		return ExitError, err
	}
	head, err := built.LeadHead()
	if err != nil {
		return ExitError, err
	}
	block := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	block.AddRow("changes in a lead", report.Int(built.LeadLength()))
	block.AddRow("leads in a course", report.Int(leads))
	block.AddRow("changes in a course", report.Int(len(course)))
	block.AddRow("lead head", head.String())
	block.AddRow("hunt bells", bellText(hunt))
	block.AddRow("distinct rows", report.Int(summary.Distinct))
	block.AddRow("true", report.Bool(summary.True))
	block.AddRow("comes round", report.Bool(summary.ComesRound))
	block.AddRow("even rows", report.Int(summary.Even))
	block.AddRow("odd rows", report.Int(summary.Odd))
	fmt.Fprint(stdout, "\n"+block.Render())
	return ExitOK, nil
}

// runLine reports the path one bell takes through a plain course.
func runLine(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("line", flag.ContinueOnError)
	flags := declareMethod(set)
	bell := set.Int("bell", 1, "the bell to follow")
	lead := set.Bool("lead", false, "follow the bell over one lead only")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	built, err := flags.resolve()
	if err != nil {
		return ExitError, err
	}
	if *bell < 1 || *bell > built.Stage {
		return ExitError, fmt.Errorf("bell %d is not one of the %d bells of %s",
			*bell, built.Stage, built.Name)
	}
	var path []int
	if *lead {
		path, err = built.PathInLead(uint8(*bell))
	} else {
		path, err = built.Path(uint8(*bell))
	}
	if err != nil {
		return ExitError, err
	}
	symbol, err := row.Symbol(uint8(*bell))
	if err != nil {
		return ExitError, err
	}
	low, high, err := method.Extremes(path)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "%s on %d, bell %s\n\n", built.Name, built.Stage, string(symbol))
	if len(path) <= MaxPrintedRows {
		table := report.Table{
			Header:     []string{"row", "place", "line"},
			Alignments: []report.Alignment{report.AlignRight, report.AlignRight, report.AlignLeft},
		}
		for index, place := range path {
			line := strings.Repeat(" ", 2*(place-1)) + string(symbol)
			table.AddRow(report.Int(index), report.Int(place), line)
		}
		fmt.Fprint(stdout, table.Render())
		fmt.Fprintln(stdout, "")
	}
	summary := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	summary.AddRow("rows in the path", report.Int(len(path)))
	summary.AddRow("lowest place", report.Int(low))
	summary.AddRow("highest place", report.Int(high))
	summary.AddRow("changes the bell moved in", report.Int(method.Changes(path)))
	summary.AddRow("changes the bell made a place in", report.Int(len(path)-1-method.Changes(path)))
	summary.AddRow("places visited", report.Int(visited(path)))
	summary.AddRow("path", report.Ints(path))
	fmt.Fprint(stdout, summary.Render())
	return ExitOK, nil
}

// visited counts the distinct places a path touches.
func visited(path []int) int {
	seen := map[int]bool{}
	for _, place := range path {
		seen[place] = true
	}
	return len(seen)
}

// runTruth checks a course or a touch for repeated rows.
func runTruth(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("truth", flag.ContinueOnError)
	flags := declareMethod(set)
	plan := declarePlan(set)
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	_, rows, label, err := block(flags, plan)
	if err != nil {
		return ExitError, err
	}
	summary, err := truth.Summarise(rows)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "%s\n\n", label)
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("rows", report.Int(summary.Rows))
	table.AddRow("stage", report.Int(summary.Stage))
	table.AddRow("distinct rows", report.Int(summary.Distinct))
	table.AddRow("rows rung more than once", report.Int(summary.Repeated))
	table.AddRow("rows that were a repeat", report.Int(summary.RepeatedRows))
	table.AddRow("true", report.Bool(summary.True))
	table.AddRow("comes round", report.Bool(summary.ComesRound))
	table.AddRow("times rounds was rung", report.Int(summary.Rounds))
	table.AddRow("even rows", report.Int(summary.Even))
	table.AddRow("odd rows", report.Int(summary.Odd))
	if summary.Extent > 0 {
		table.AddRow("rows in an extent", report.Int(summary.Extent))
		table.AddRow("is an extent", report.Bool(summary.IsExtent))
	}
	fmt.Fprint(stdout, table.Render())
	repeats := rows.Repeats()
	if len(repeats) == 0 {
		fmt.Fprintf(stdout, "\nno row is rung twice\n")
		return ExitOK, nil
	}
	worst := report.Table{
		Header: []string{"row", "times", "first", "second"},
		Alignments: []report.Alignment{
			report.AlignLeft, report.AlignRight, report.AlignRight, report.AlignRight,
		},
	}
	for index, repeat := range repeats {
		if index >= 20 {
			break
		}
		worst.AddRow(repeat.Row, report.Int(repeat.Times),
			report.Int(repeat.First), report.Int(repeat.Second))
	}
	fmt.Fprint(stdout, "\n"+worst.Render())
	if len(repeats) > 20 {
		fmt.Fprintf(stdout, "\n%d more row(s) are rung twice\n", len(repeats)-20)
	}
	return ExitOK, nil
}

// runMusic scores a block for runs and named rows.
func runMusic(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("music", flag.ContinueOnError)
	flags := declareMethod(set)
	plan := declarePlan(set)
	single := set.String("row", "", "score one row instead of a block")
	minRun := set.Int("min", music.MinRun, "shortest run to count")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	var rows []row.Row
	label := ""
	if strings.TrimSpace(*single) != "" {
		current, err := row.Parse(*single)
		if err != nil {
			return ExitError, err
		}
		rows = []row.Row{current}
		label = "one row, " + current.String()
	} else {
		_, chosen, chosenLabel, err := block(flags, plan)
		if err != nil {
			return ExitError, err
		}
		rows = chosen
		label = chosenLabel
	}
	scored, err := music.Analyse(rows, *minRun)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "%s\n\n", label)
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("rows", report.Int(scored.Rows))
	table.AddRow("stage", report.Int(scored.Stage))
	table.AddRow("shortest run counted", report.Int(scored.MinRun))
	table.AddRow("rows with a run at the front", report.Int(scored.Leading))
	table.AddRow("rows with a run at the back", report.Int(scored.Trailing))
	table.AddRow("named rows", report.Int(scored.Named))
	table.AddRow("longest run", report.Int(scored.Longest))
	table.AddRow("score", report.Int(scored.Score))
	table.AddRow("score per hundred rows", report.Float(scored.Density()))
	fmt.Fprint(stdout, table.Render())
	if len(scored.ByName) > 0 {
		names := make([]string, 0, len(scored.ByName))
		for name := range scored.ByName {
			names = append(names, name)
		}
		sort.Strings(names)
		byName := report.Table{
			Header:     []string{"named row", "times"},
			Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
		}
		for _, name := range names {
			byName.AddRow(name, report.Int(scored.ByName[name]))
		}
		fmt.Fprint(stdout, "\n"+byName.Render())
	}
	if len(scored.Hits) == 0 {
		fmt.Fprintf(stdout, "\nno run of %d or more and no named row\n", scored.MinRun)
		return ExitEmpty, nil
	}
	hits := report.Table{
		Header: []string{"row number", "row", "music", "length", "score"},
		Alignments: []report.Alignment{
			report.AlignRight, report.AlignLeft, report.AlignLeft,
			report.AlignRight, report.AlignRight,
		},
	}
	for index, hit := range scored.Hits {
		if index >= 40 {
			break
		}
		hits.AddRow(report.Int(hit.Position), hit.Row, hit.Kind,
			report.Int(hit.Length), report.Int(hit.Score))
	}
	fmt.Fprint(stdout, "\n"+hits.Render())
	if len(scored.Hits) > 40 {
		fmt.Fprintf(stdout, "\n%d more hit(s) are not shown\n", len(scored.Hits)-40)
	}
	return ExitOK, nil
}

// runTouch rings a method to a plan of calls.
func runTouch(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("touch", flag.ContinueOnError)
	flags := declareMethod(set)
	plan := declarePlan(set)
	minRun := set.Int("min", music.MinRun, "shortest run to count")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	built, err := flags.resolve()
	if err != nil {
		return ExitError, err
	}
	rung, err := touch.Compose(built, *plan.plan, *plan.repeat)
	if err != nil {
		return ExitError, err
	}
	fmt.Fprintf(stdout, "%s\n\n", rung.Describe())
	table := report.Table{
		Header:     []string{"measure", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignRight},
	}
	table.AddRow("method", rung.Name())
	table.AddRow("stage", report.Int(rung.Stage()))
	table.AddRow("changes in a lead", report.Int(rung.LeadLength()))
	table.AddRow("leads", report.Int(rung.Leads()))
	table.AddRow("changes", report.Int(rung.Length()))
	table.AddRow("plan", rung.PlanString())
	table.AddRow("times the plan was rung", report.Int(rung.Repeats))
	counts := rung.CallCounts()
	table.AddRow("plain leads", report.Int(counts[touch.PlainLead]))
	for _, call := range built.Calls {
		table.AddRow(call.Name+" leads", report.Int(counts[call.Symbol]))
	}
	table.AddRow("called at leads", report.Ints(rung.CalledLeads()))
	summary, err := rung.Summarise()
	if err != nil {
		return ExitError, err
	}
	table.AddRow("distinct rows", report.Int(summary.Distinct))
	table.AddRow("true", report.Bool(summary.True))
	table.AddRow("comes round", report.Bool(summary.ComesRound))
	scored, err := rung.Music(*minRun)
	if err != nil {
		return ExitError, err
	}
	table.AddRow("runs at the front", report.Int(scored.Leading))
	table.AddRow("runs at the back", report.Int(scored.Trailing))
	table.AddRow("named rows", report.Int(scored.Named))
	table.AddRow("music score", report.Int(scored.Score))
	fmt.Fprint(stdout, table.Render())
	heads := report.Table{
		Header: []string{"lead", "call", "lead head", "cycles"},
		Alignments: []report.Alignment{
			report.AlignRight, report.AlignRight, report.AlignLeft, report.AlignLeft,
		},
	}
	for index, head := range rung.LeadHeads {
		call := ""
		if index < len(rung.Plan) {
			call = rung.Plan[index]
		}
		heads.AddRow(report.Int(index+1), call, head.String(), cycleText(head))
	}
	fmt.Fprint(stdout, "\n"+heads.Render())
	if !summary.True {
		fmt.Fprintf(stdout, "\nthe touch is false: %d row(s) are rung more than once, the worst %s times\n",
			summary.Repeated, report.Int(summary.WorstTimes))
	}
	return ExitOK, nil
}

// runSearch looks for the shortest true touch over the plans of a length.
func runSearch(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("search", flag.ContinueOnError)
	flags := declareMethod(set)
	length := set.Int("length", 2, "length of the plans to try")
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	built, err := flags.resolve()
	if err != nil {
		return ExitError, err
	}
	if *length < 1 || *length > 6 {
		return ExitError, fmt.Errorf("a plan length of %d is outside the range 1 to 6", *length)
	}
	if len(built.Calls) == 0 {
		return ExitError, fmt.Errorf("%s has no calls, so there is nothing to search over", built.Name)
	}
	symbols := []string{touch.PlainLead}
	for _, call := range built.Calls {
		symbols = append(symbols, call.Symbol)
	}
	plans := []string{""}
	for step := 0; step < *length; step++ {
		next := make([]string, 0, len(plans)*len(symbols))
		for _, plan := range plans {
			for _, symbol := range symbols {
				next = append(next, plan+symbol)
			}
		}
		plans = next
	}
	fmt.Fprintf(stdout, "%s on %d, %d plan(s) of %d lead(s) over %s\n\n",
		built.Name, built.Stage, len(plans), *length, strings.Join(symbols, ""))
	table := report.Table{
		Header: []string{"plan", "leads", "changes", "true", "comes round"},
		Alignments: []report.Alignment{
			report.AlignLeft, report.AlignRight, report.AlignRight,
			report.AlignRight, report.AlignRight,
		},
	}
	usable := 0
	for _, plan := range plans {
		rung, err := touch.Compose(built, plan, 0)
		if err != nil {
			table.AddRow(plan, "", "", "", "did not come round")
			continue
		}
		if rung.IsTrue() && rung.ComesRound() {
			usable++
		}
		table.AddRow(plan, report.Int(rung.Leads()), report.Int(rung.Length()),
			report.Bool(rung.IsTrue()), report.Bool(rung.ComesRound()))
	}
	fmt.Fprint(stdout, table.Render())
	best, err := touch.Shortest(built, plans)
	if err != nil {
		fmt.Fprintf(stdout, "\nnone of the %d plan(s) gave a true touch that comes round\n", len(plans))
		return ExitEmpty, nil
	}
	fmt.Fprintf(stdout, "\n%d of the %d plan(s) gave a true touch that comes round\n", usable, len(plans))
	fmt.Fprintf(stdout, "shortest: the plan %s, %d change(s) in %d lead(s)\n",
		best.PlanString(), best.Length(), best.Leads())
	return ExitOK, nil
}

// runMethods prints the catalogue with its checks.
func runMethods(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("methods", flag.ContinueOnError)
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	names, err := method.Names()
	if err != nil {
		return ExitError, err
	}
	table := report.Table{
		Header: []string{"method", "name", "stage", "notation", "lead", "leads",
			"course", "lead head", "hunt", "true", "round", "calls"},
		Alignments: []report.Alignment{
			report.AlignLeft, report.AlignLeft, report.AlignRight, report.AlignLeft,
			report.AlignRight, report.AlignRight, report.AlignRight, report.AlignLeft,
			report.AlignRight, report.AlignRight, report.AlignRight, report.AlignLeft,
		},
	}
	for _, key := range names {
		built, err := method.Lookup(key)
		if err != nil {
			return ExitError, err
		}
		course, err := built.PlainCourse()
		if err != nil {
			return ExitError, err
		}
		summary, err := truth.Summarise(truth.Block(course))
		if err != nil {
			return ExitError, err
		}
		leads, err := built.Leads()
		if err != nil {
			return ExitError, err
		}
		head, err := built.LeadHead()
		if err != nil {
			return ExitError, err
		}
		hunt, err := built.HuntBells()
		if err != nil {
			return ExitError, err
		}
		calls := []string{}
		for _, call := range built.Calls {
			calls = append(calls, call.Symbol+" "+call.Notation)
		}
		if len(calls) == 0 {
			calls = append(calls, "none")
		}
		table.AddRow(key, built.Name, report.Int(built.Stage), built.Notation,
			report.Int(built.LeadLength()), report.Int(leads), report.Int(len(course)),
			head.String(), bellText(hunt), report.Bool(summary.True),
			report.Bool(summary.ComesRound), strings.Join(calls, ", "))
	}
	fmt.Fprint(stdout, table.Render())
	fmt.Fprintln(stdout, "")
	fmt.Fprintln(stdout, "every course above was rung out by this tool and checked for truth and for coming round")
	return ExitOK, nil
}

// runReport prints one figure per package for a method.
func runReport(args []string, stdout, stderr io.Writer) (int, error) {
	set := flag.NewFlagSet("report", flag.ContinueOnError)
	flags := declareMethod(set)
	if code, ok := parse(set, args, stdout, stderr); !ok {
		return code, nil
	}
	built, err := flags.resolve()
	if err != nil {
		return ExitError, err
	}
	rounds, err := row.Rounds(built.Stage)
	if err != nil {
		return ExitError, err
	}
	head, err := built.LeadHead()
	if err != nil {
		return ExitError, err
	}
	course, err := built.PlainCourse()
	if err != nil {
		return ExitError, err
	}
	table := report.Table{
		Header:     []string{"package", "check", "value"},
		Alignments: []report.Alignment{report.AlignLeft, report.AlignLeft, report.AlignRight},
	}
	table.AddRow("row", "rounds", rounds.String())
	table.AddRow("row", "order of the lead head", report.Int(head.Order()))

	table.AddRow("notation", "changes in a lead", report.Int(built.LeadLength()))
	table.AddRow("notation", "palindromic", report.Bool(notation.IsPalindromic(built.Changes)))

	leads, err := built.Leads()
	if err != nil {
		return ExitError, err
	}
	table.AddRow("method", "leads in a course", report.Int(leads))
	table.AddRow("method", "changes in a course", report.Int(len(course)))

	summary, err := truth.Summarise(truth.Block(course))
	if err != nil {
		return ExitError, err
	}
	table.AddRow("truth", "distinct rows in the course", report.Int(summary.Distinct))
	table.AddRow("truth", "the course is true", report.Bool(summary.True))

	scored, err := music.Analyse(course, music.MinRun)
	if err != nil {
		return ExitError, err
	}
	table.AddRow("music", "runs at the back", report.Int(scored.Trailing))
	table.AddRow("music", "music score of the course", report.Int(scored.Score))

	if len(built.Calls) > 0 {
		rung, err := touch.Compose(built, "p-", 0)
		if err != nil {
			return ExitError, err
		}
		table.AddRow("touch", "changes in the touch p-", report.Int(rung.Length()))
		table.AddRow("touch", "the touch p- is true", report.Bool(rung.IsTrue()))
	}
	fmt.Fprint(stdout, table.Render())
	return ExitOK, nil
}
