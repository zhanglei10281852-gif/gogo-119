package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run executes one invocation and returns the exit code with both streams.
func run(args ...string) (int, string, string) {
	var stdout, stderr strings.Builder
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// wants fails the test unless the text holds every fragment.
func wants(t *testing.T, text string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(text, fragment) {
			t.Fatalf("output is missing %q:\n%s", fragment, text)
		}
	}
}

func TestRunWithoutArgumentsPrintsUsage(t *testing.T) {
	code, stdout, stderr := run()
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want nothing", stdout)
	}
	wants(t, stderr, "usage: belfry <command>")
}

func TestRunHelp(t *testing.T) {
	for _, argument := range []string{"help", "--help", "-h"} {
		code, stdout, _ := run(argument)
		if code != ExitOK {
			t.Fatalf("%s: code = %d, want %d", argument, code, ExitOK)
		}
		wants(t, stdout,
			"usage: belfry <command>",
			"study tool only",
			"exit codes: 0 produced an answer, 1 could not run, 2 ran and found nothing",
			"row", "notation", "course", "line", "truth", "music", "touch", "search",
			"methods", "report",
			"methods: cambridge-surprise-minor",
			"named rows: backrounds, kings, queens, reverse-queens, rounds, tittums",
			"this tool's own")
	}
}

func TestRunVersion(t *testing.T) {
	for _, argument := range []string{"version", "--version", "-v"} {
		code, stdout, _ := run(argument)
		if code != ExitOK {
			t.Fatalf("%s: code = %d, want %d", argument, code, ExitOK)
		}
		wants(t, stdout, Version)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	code, _, stderr := run("peal")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, `unknown command "peal"`, "usage: belfry <command>")
}

func TestSubcommandHelpFlag(t *testing.T) {
	code, stdout, _ := run("course", "-h")
	if code != ExitOK {
		t.Fatalf("code = %d, want %d", code, ExitOK)
	}
	wants(t, stdout, "course - ring the plain course", "-method", "-notation", "-stage", "-heads")
}

func TestSubcommandRejectsAnUnknownFlag(t *testing.T) {
	code, _, stderr := run("course", "-nope")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "flag provided but not defined")
}

func TestRow(t *testing.T) {
	code, stdout, stderr := run("row", "-row", "142635")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "row", "142635", "stage", "6", "rounds", "123456",
		"is rounds", "no", "parity", "even", "order", "5", "cycles", "(1)(24653)",
		"inverse", "135264", "places moved from rounds", "8",
		"leading run", "trailing run", "name", "none", "place", "bell")
}

func TestRowFromAName(t *testing.T) {
	code, stdout, stderr := run("row", "-name", "tittums", "-stage", "8")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "15263748", "tittums", "stage", "8")
}

func TestRowDefaultsToRounds(t *testing.T) {
	code, stdout, stderr := run("row", "-stage", "6")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "123456", "is rounds", "yes", "order", "1", "name", "rounds")
}

func TestRowRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"row"},
		{"row", "-row", "112345"},
		{"row", "-row", "12345!"},
		{"row", "-name", "queens"},
		{"row", "-name", "whittingtons", "-stage", "8"},
		{"row", "-stage", "2"},
	} {
		code, _, stderr := run(args...)
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestNotation(t *testing.T) {
	code, stdout, stderr := run("notation", "-method", "plain-bob-minor")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Plain Bob Minor on 6", "&-16-16-16,12",
		"change", "notation", "places", "row", "parity",
		"123456", "214365", "654321", "135264",
		"all swap", "changes in a lead", "12",
		"written back out", "-16-16-16-16-16-12",
		"palindromic", "yes", "lead head", "order of the lead head", "5", "hunt bells")
}

func TestNotationFromAPlaceNotation(t *testing.T) {
	code, stdout, stderr := run("notation", "-notation", "&-16-16-16,12", "-stage", "6")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "the given notation on 6", "135264", "changes in a lead", "12")
}

func TestNotationRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"notation", "-method", "stedman-triples"},
		{"notation", "-notation", "&-16-16-16,12"},
		{"notation", "-notation", "-18-", "-stage", "6"},
		{"notation", "-notation", "-1-", "-stage", "5"},
		{"notation", "-method", "plain-bob-minor", "-stage", "8"},
	} {
		code, _, stderr := run(args...)
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestCourse(t *testing.T) {
	code, stdout, stderr := run("course", "-method", "plain-bob-minimus")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Plain Bob Minimus on 4", "&-14-14,12",
		"row", "lead", "place in lead", "music",
		"2143", "4321", "backrounds", "1342", "lead head", "1234", "rounds",
		"changes in a lead", "8", "leads in a course", "3",
		"changes in a course", "24", "hunt bells", "1",
		"distinct rows", "24", "true", "yes", "comes round", "yes",
		"even rows", "12", "odd rows", "12")
}

func TestCourseOfALongMethodPrintsLeadHeadsOnly(t *testing.T) {
	code, stdout, stderr := run("course", "-method", "plain-bob-major")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Plain Bob Major on 8", "lead head", "13527486",
		"more than the", "so only the lead heads are shown",
		"changes in a course", "112", "leads in a course", "7")
}

func TestCourseHeadsOnly(t *testing.T) {
	code, stdout, stderr := run("course", "-method", "plain-bob-minor", "-heads")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "lead", "lead head", "cycles", "123456", "135264", "(1)(23564)")
	if strings.Contains(stdout, "place in lead") {
		t.Fatalf("the rows were printed even though only the lead heads were asked for")
	}
}

func TestLine(t *testing.T) {
	code, stdout, stderr := run("line", "-method", "plain-bob-minor", "-bell", "1", "-lead")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	// The treble of Plain Bob Minor plain hunts up to the back and down again.
	wants(t, stdout, "Plain Bob Minor on 6, bell 1", "row", "place", "line",
		"rows in the path", "13", "lowest place", "1", "highest place", "6",
		"changes the bell moved in", "10",
		"changes the bell made a place in", "2",
		"places visited", "6",
		"path", "1 2 3 4 5 6 6 5 4 3 2 1 1")
}

func TestLineOverAWholeCourse(t *testing.T) {
	code, stdout, stderr := run("line", "-method", "plain-bob-minor", "-bell", "2")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "bell 2", "rows in the path", "61", "lowest place", "1", "highest place", "6")
}

func TestLineRejectsABellThatIsNotThere(t *testing.T) {
	for _, args := range [][]string{
		{"line", "-method", "plain-bob-minor", "-bell", "7"},
		{"line", "-method", "plain-bob-minor", "-bell", "0"},
	} {
		code, _, stderr := run(args...)
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		wants(t, stderr, "not one of the")
	}
}

func TestTruthOfAPlainCourse(t *testing.T) {
	code, stdout, stderr := run("truth", "-method", "plain-bob-minor")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Plain Bob Minor, plain course",
		"rows", "60", "stage", "6", "distinct rows", "60",
		"rows rung more than once", "0", "rows that were a repeat", "0",
		"true", "yes", "comes round", "yes", "times rounds was rung", "1",
		"rows in an extent", "720", "is an extent", "no",
		"no row is rung twice")
}

func TestTruthOfAFalseTouch(t *testing.T) {
	code, stdout, stderr := run("truth", "-method", "plain-bob-minor", "-plan", "--")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "plan ------", "rows", "72", "distinct rows", "36",
		"rows rung more than once", "36", "true", "no",
		"times rounds was rung", "2", "row", "times", "first", "second", "123456")
}

func TestTruthRejectsABadPlan(t *testing.T) {
	code, _, stderr := run("truth", "-method", "plain-bob-minor", "-plan", "pq")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "has no call")
}

func TestMusicOfACourse(t *testing.T) {
	code, stdout, stderr := run("music", "-method", "plain-bob-minor")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Plain Bob Minor, plain course",
		"rows", "60", "stage", "6", "shortest run counted", "4",
		"rows with a run at the front", "rows with a run at the back",
		"named rows", "longest run", "6", "score", "score per hundred rows",
		"named row", "backrounds", "row number", "654321", "leading run")
}

func TestMusicOfOneRowWithNothingInIt(t *testing.T) {
	// The lead head of Plain Bob Major has no name and no run at either end, so there is
	// nothing to report and the command says so rather than printing an empty table.
	code, stdout, stderr := run("music", "-row", "13527486")
	if code != ExitEmpty {
		t.Fatalf("code = %d, want %d, stderr = %q", code, ExitEmpty, stderr)
	}
	wants(t, stdout, "one row, 13527486", "no run of 4 or more and no named row")
}

func TestMusicOfANamedRow(t *testing.T) {
	code, stdout, stderr := run("music", "-row", "13572468")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "one row, 13572468", "named rows", "1", "queens")
}

func TestMusicRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"music", "-row", "112345"},
		{"music", "-min", "1"},
		{"music", "-method", "stedman-triples"},
	} {
		code, _, stderr := run(args...)
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestSearch(t *testing.T) {
	code, stdout, stderr := run("search", "-method", "plain-bob-minor", "-length", "2")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Plain Bob Minor on 6", "9 plan(s) of 2 lead(s)",
		"plan", "leads", "changes", "true", "comes round",
		"pp", "p-", "ss", "of the 9 plan(s) gave a true touch that comes round",
		"shortest: the plan ssssss", "72 change(s) in 6 lead(s)")
}

func TestSearchRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{
		{"search", "-method", "plain-bob-minor", "-length", "0"},
		{"search", "-method", "plain-bob-minor", "-length", "7"},
		{"search", "-method", "plain-hunt-minor", "-length", "2"},
	} {
		code, _, stderr := run(args...)
		if code != ExitError {
			t.Fatalf("%v: code = %d, want %d", args, code, ExitError)
		}
		if stderr == "" {
			t.Fatalf("%v: stderr is empty, want an explanation", args)
		}
	}
}

func TestMethods(t *testing.T) {
	code, stdout, stderr := run("methods")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "method", "name", "stage", "notation", "lead", "leads",
		"course", "lead head", "hunt", "true", "round", "calls",
		"cambridge-surprise-minor", "Cambridge Surprise Minor", "&-36-14-12-36-14-56,16",
		"plain-bob-minor", "Plain Bob Minor", "&-16-16-16,12", "135264",
		"plain-bob-major", "112", "plain-hunt-minor", "none",
		"- 14, s 1234",
		"checked for truth and for coming round")
}

func TestReportCoversEveryPackage(t *testing.T) {
	code, stdout, stderr := run("report", "-method", "plain-bob-minor")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "package", "check", "value",
		"row", "rounds", "123456", "order of the lead head", "5",
		"notation", "changes in a lead", "12", "palindromic", "yes",
		"method", "leads in a course", "5", "changes in a course", "60",
		"truth", "distinct rows in the course", "60", "the course is true", "yes",
		"music", "music score of the course",
		"touch", "changes in the touch p-", "120", "the touch p- is true", "yes")
}

func TestReportOfAMethodWithNoCalls(t *testing.T) {
	code, stdout, stderr := run("report", "-method", "plain-hunt-minor")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "leads in a course", "6", "changes in a course", "12")
	if strings.Contains(stdout, "changes in the touch") {
		t.Fatalf("a method with no calls reported a touch")
	}
}

func TestReadingAMethodFromAFile(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "method.txt")
	if err := os.WriteFile(path, []byte(strings.Join([]string{
		"# a method file",
		"name Written Down",
		"stage 6",
		"notation &-16-16-16,12",
		"call - bob 14",
	}, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	code, stdout, stderr := run("course", "-file", path, "-heads")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "Written Down on 6", "135264", "changes in a course", "60")

	code, stdout, stderr = run("truth", "-file", path, "-plan", "p-")
	if code != ExitOK {
		t.Fatalf("code = %d, stderr = %q", code, stderr)
	}
	wants(t, stdout, "rows", "120", "true", "yes", "comes round", "yes")
}

func TestReadingAMethodFromAFileRejectsBadInput(t *testing.T) {
	directory := t.TempDir()
	missing := filepath.Join(directory, "absent.txt")
	code, _, stderr := run("course", "-file", missing)
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "open")

	broken := filepath.Join(directory, "broken.txt")
	// Places 1 and 5 on six bells leave bells with nobody to swap with.
	if err := os.WriteFile(broken, []byte("stage 6\nnotation &-15-15-15,12\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	code, _, stderr = run("course", "-file", broken)
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "broken.txt", "cannot pair off")

	good := filepath.Join(directory, "good.txt")
	if err := os.WriteFile(good, []byte("stage 6\nnotation &-16-16-16,12\n"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	code, _, stderr = run("course", "-file", good, "-notation", "-16")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "either -file or -notation")

	code, _, stderr = run("course", "-file", good, "-stage", "8")
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	wants(t, stderr, "on 6 bells, not 8")
}
