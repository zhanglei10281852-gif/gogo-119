# Belfry

Belfry reads place notation and works out what it rings: the rows of a lead, the plain course
and how many leads it takes, the path one bell walks, whether a touch rings any row twice,
and how much of what a listener would call music is in it. It is written in Go with the
standard library only, builds offline, and runs as a single static binary.

This is an independent study project. It is not affiliated with, sponsored by, or endorsed by
any company, guild, association, or organisation, and it implements no published standard. It
exists to make one point concrete: everything a method does follows from one permutation,
and almost every wrong answer about a method comes from letting something that is not a
permutation into the calculation.

Nothing here is a substitute for a real method library. The catalogue is eight entries long,
the music weights and the named rows are this tool's own definitions rather than anybody
else's, and the tool checks every method it ships with rather than asking to be trusted.

## Quick start

```
go build -o belfry ./cmd/belfry

./belfry help
./belfry methods
./belfry course -method plain-bob-minor
./belfry line -method cambridge-surprise-minor -bell 2 -lead
./belfry touch -method plain-bob-minor -plan p-
./belfry search -method plain-bob-minor -length 2
```

Or with Docker, which builds and tests offline and produces a `scratch` image:

```
docker build -t belfry .
docker run --rm --network none belfry methods
docker run --rm --network none belfry course -file /examples/cambridge-surprise-minor.method -heads
```

## Commands

| command    | what it does                                                |
| ---------- | ----------------------------------------------------------- |
| `row`      | read one row and report its structure                       |
| `notation` | read a place notation and ring it once from rounds          |
| `course`   | ring the plain course of a method                           |
| `line`     | the path one bell takes through a plain course              |
| `truth`    | check a course or a touch for repeated rows                 |
| `music`    | score a block for runs and named rows                       |
| `touch`    | ring a method to a plan of calls                            |
| `search`   | look for the shortest true touch over the plans of a length |
| `methods`  | the methods this tool knows, with their checks              |
| `report`   | one figure per package for a method                         |
| `version`  | print the version                                           |
| `help`     | print the command surface                                   |

Every command that needs a method takes it in one of three ways: `-method` for a catalogue
entry, `-notation` with `-stage`, or `-file` for a method written down. Commands that ring a
touch also take `-plan`, one symbol per lead, and `-repeat`.

The file format is one key and its value per line, with `#` for a comment:

```
name Plain Bob Minor
stage 6
notation &-16-16-16,12
call - bob 14
call s single 1234
```

## Exit codes

| code | meaning                                     |
| ---- | ------------------------------------------- |
| `0`  | the command ran and produced an answer      |
| `1`  | the command could not run                   |
| `2`  | the command ran and there was nothing there |

The third code says something. `music -row 13527486` reports that the row carries no run and
has no name, and `search` reports when none of the plans it tried gave a true touch that comes
round. Both are answers a script has to be able to act on, and neither is a failure.

## The methods

| method                     | stage | notation                 | lead | leads | course |
| -------------------------- | ----- | ------------------------ | ---- | ----- | ------ |
| `plain-hunt-minor`         | 6     | `-16`                    | 2    | 6     | 12     |
| `plain-hunt-major`         | 8     | `-18`                    | 2    | 8     | 16     |
| `plain-bob-minimus`        | 4     | `&-14-14,12`             | 8    | 3     | 24     |
| `plain-bob-doubles`        | 5     | `&5.1.5.1.5,125`         | 10   | 4     | 40     |
| `plain-bob-minor`          | 6     | `&-16-16-16,12`          | 12   | 5     | 60     |
| `plain-bob-triples`        | 7     | `&7.1.7.1.7.1.7,127`     | 14   | 6     | 84     |
| `plain-bob-major`          | 8     | `&-18-18-18-18,12`       | 16   | 7     | 112    |
| `cambridge-surprise-minor` | 6     | `&-36-14-12-36-14-56,16` | 24   | 5     | 120    |

Nothing in that table is stored: the lead length comes from reading the notation, and the
lead count and the course length come from ringing it. `belfry methods` prints the table
together with the truth of each course and whether it comes round, which is the whole of
what this tool claims about its own catalogue.

`plain-bob-minor` and `plain-bob-major` carry a bob, written `-`, which rings `14` at the
lead end, and a single, written `s`, which rings `1234`.

## The named rows

These are this tool's definitions, stated so they can be checked rather than looked up.

| name             | what it is                                                   | on eight   |
| ---------------- | ------------------------------------------------------------ | ---------- |
| `rounds`         | the bells in order                                           | `12345678` |
| `backrounds`     | rounds reversed                                              | `87654321` |
| `queens`         | the odd bells in order, then the even bells in order         | `13572468` |
| `reverse-queens` | the even bells in order, then the odd bells in order         | `24681357` |
| `kings`          | the odd bells backwards, then the even bells in order        | `75312468` |
| `tittums`        | the first half of the bells interleaved with the second half | `15263748` |

On four bells the definitions of queens and tittums land on the same row, `1324`, which is a
property of the definitions rather than a mistake.

## The ideas worth knowing before reading the code

**A change can only swap neighbours, and that is a rule with teeth.** Place notation says
which bells stayed where they were: `16` on six bells means the bells in the first and sixth
places made places and the other four swapped in pairs. So the bells that do not make a place
have to pair off, which means there must be an even number of them between any two places and
at either end. `15` on six bells breaks the rule: three bells sit between the places and one
of them has nobody to swap with. A notation like that does not describe a change at all, and
applying it anyway produces something that is not a permutation of what went in. That is why
`notation.Change.Validate` is called before a change is ever used, and why
`examples/cannot-pair-off.method` is in the repository.

**The number of leads is not a choice.** A lead does not finish where it started; it finishes
at the lead head, and the next lead starts from there. So the plain course is as long as it
takes the lead head to come back to rounds, and that is the order of one permutation. Plain
Bob Minor has a lead head of `135264`, whose cycles are `(1)(23564)`, so its order is five and
the course is five leads of twelve. Nothing here stores that number: `PlainCourse` rings leads
until rounds comes up, and a notation whose lead head never returns is reported rather than
rung forever.

**Where a block starts and stops decides whether it is true.** A touch comes round to the row
it started from, so if a block held both the row it started from and the row it came round to,
every true touch would report itself false by exactly one row. The convention here is that a
block holds the rows rung after the row it started from, so a plain course of Plain Bob Minor
is sixty rows ending in rounds and holding rounds once. Every count in `internal/truth`
follows from that one decision, and an off by one anywhere in it turns a true course false
while leaving the list of repeated rows empty, which is a self contradiction worth watching
for.

**Front and back are different questions.** A run is a few bells striking in order at one end
of the row, and the end matters: the back bells are the heavy ones and a run of four at the
back is what a listener hears. `32145678` on eight has three bells running down at the front
and five running up at the back, and those are not the same piece of music. A scorer that
answers the same number for both is not scoring the back at all, so `LeadingRun` and
`TrailingRun` are separate functions and the report prints them in separate columns.

**A row with a bell missing still prints.** `112345` formats, compares and counts exactly like
a row, and it will travel a long way through a calculation before anything notices. So
`row.Parse` validates, and `row.Validate` is a public function that everything holding rows
calls on its input rather than assuming.

**Nothing hands out a slice the caller does not own.** A lead is rung by taking a method's
changes and replacing one of them for a call. Doing that in place would rewrite the method
itself, and the next plain lead would ring the call: the touch would still print, still come
round sometimes, and be wrong. Every function here that produces or modifies a sequence
returns one of its own.

## Tests

```
go vet ./...
go test ./...
```

Every package has its own tests, and `internal/cli` checks the exit code and the printed
fields of every command. The container build runs `go vet` and `go test` before it builds the
binary, with the module proxy off.

## Repository layout

```
cmd/belfry/         the entry point
internal/           the packages listed below
examples/           methods written down, including one that is refused
Dockerfile          offline multi-stage build, scratch final image
RELEASE_REPORT.md   what was verified for this release
```

| package             | what lives there                                                         |
| ------------------- | ------------------------------------------------------------------------ |
| `internal/row`      | rows, their symbols, validation, permuting, inverses, cycles, parity     |
| `internal/notation` | changes, the pairing rule, place notation and its palindromic form       |
| `internal/method`   | a lead, the plain course, lead heads, hunt bells, paths, the file format |
| `internal/truth`    | counting rows, repeats, extents and joins                                |
| `internal/music`    | named rows, runs at each end, scoring a block                            |
| `internal/touch`    | plans of calls, ringing them, and searching over them                    |
| `internal/report`   | aligned tables and fixed digit number formatting                         |
| `internal/cli`      | the command surface, the method catalogue flags and the exit codes       |

No license is granted or implied by this repository.
