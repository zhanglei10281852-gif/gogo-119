# Belfry release report

This report records what was checked for this release. Every result below was produced by
running the command shown, on `linux/amd64` for the container checks and on the development
host for the Go toolchain checks.

## Size

Effective lines are counted after removing blank lines and lines that are only comments.

| part                              | effective lines |
| --------------------------------- | --------------- |
| production Go (`cmd`, `internal`) | 2583            |
| tests (`*_test.go`)               | 2516            |

Per file:

| file                            | production | tests |
| ------------------------------- | ---------- | ----- |
| `cmd/belfry/main.go`            | 8          | –     |
| `internal/cli/cli.go`           | 915        | 402   |
| `internal/method/method.go`     | 419        | 479   |
| `internal/music/music.go`       | 197        | 284   |
| `internal/notation/notation.go` | 275        | 305   |
| `internal/report/report.go`     | 137        | 111   |
| `internal/row/row.go`           | 252        | 378   |
| `internal/touch/touch.go`       | 174        | 254   |
| `internal/truth/truth.go`       | 206        | 303   |

## Toolchain checks

| check                    | result                                                    |
| ------------------------ | --------------------------------------------------------- |
| `gofmt -l internal cmd`  | no output                                                 |
| `go vet ./...`           | no findings                                               |
| `go test ./... -count=1` | ok for all eight packages, `cmd/belfry` has no test files |

What the packages cover:

- `row`: the bell symbols in both directions over the digits and the letters, in either case,
  with their rejections; rounds and backrounds on six and on twelve with five bad stages;
  parsing with surrounding space and mixed case and seven rejections; validation over a bell
  twice, a bell missing, a bell of zero, a bell above the stage, too few bells and the empty
  row, together with the demonstration that such a row still prints; clone independence;
  equality including rows of different stages; the place of a bell and the bell in a place with
  their rejections; permuting rounds by a row, permuting by rounds, permuting by an inverse to
  reach rounds, and two rejections; the inverse of an inverse; cycles counted over every bell
  with the treble as a cycle of its own; the order of rounds, of backrounds, of a five cycle and
  of a mixed one, with the check that applying a row its own order of times reaches rounds and
  not before; parity over one, two and three swaps, over backrounds on six and on four, and the
  fact that a row and its inverse share it; comparison including rows of different lengths;
  distance from rounds over the identity, one swap and backrounds with three rejections; and the
  rendered description.
- `notation`: a cross in three spellings; places read in any order and printed in order; the
  places of a change coming back as a slice the caller owns; eleven rejections covering a place
  above the back, a place made twice, a cross on an odd stage, an odd gap at the front, in the
  middle and at the back, and three bad stages; the demonstration that the rule is about
  pairing off rather than about how many places there are, over six even sets on six bells and
  five odd sets on five; applying a cross and a place change by hand, applying a change twice to
  get back, the row it was given being left alone, and the result being a row; the row a change
  reaches from rounds; separators by cross, by full stop and by space, with `x` and `-` and a
  leading plus sign reading the same; the palindromic form over a lead of twelve changes checked
  against the same lead written out in full, over a single change, and over a doubles lead of
  ten; the reflection sitting about the last change of the block; nine rejections of whole
  notations; the palindromic test over four cases; applying a list of changes with the half lead
  of Plain Bob Minor coming out as backrounds; and the product of a list with its order.
- `method`: building a method from notation with five rejections; validation of a method that
  was assembled rather than parsed; one lead of Plain Bob Minor against its half lead and its
  lead head, with the check that the row it started from is not among the rows it gives back;
  the lead head and the number of leads being the order of that one row; the plain course being
  sixty rows ending in rounds with rounds appearing once and the course being the leads end to
  end; the lead heads being distinct and starting at rounds; hunt bells for a method that has
  one and for plain hunt written as two changes, which has none; the treble's path over a lead
  checked place by place, and the second's path; the path over a whole course covering every
  place for every bell; the extremes and the moved change count of a path; the calls of a method
  with their notation and a rejection; a called lead differing from the plain one only at the
  lead end; the catalogue being ordered and every entry ringing a true plain course that comes
  round in as many leads as its lead head claims; the eight course lengths this tool rings; the
  file format with comments, blank lines, a missing name and keys in either case; and thirteen
  rejections of bad files.
- `truth`: validation over the empty block, a block of two stages and a block holding something
  that is not a row; the stage and length of a block; the counts holding every row of the block
  including its last, adding up to the length, and counting a repeated row twice; truth over
  plain hunt on six, over one repeat, over a single row, over two rows that differ in two bells
  and over a block rung twice end to end; coming round and the count of rounds over a whole
  block and half of one; repeats with their order, their counts and the positions of the first
  two ringings, including two rows tied on count coming back in row order; factorials from three
  to seven with four rejections; the extent on three rung as plain hunt, a false block of the
  same rows, and twelve rows on six which are not an extent; the parity split; the summary over
  a true block and a false one for every field it carries; the descriptions of both; and joins
  over two halves that share nothing, a half and a whole that share six rows, and three
  rejections.
- `music`: the six named rows on six and on eight against their printed forms; every named row
  on every stage from three to sixteen being a row of that stage, with four name rejections and
  three stage rejections; the names being in order; recognising every named row and refusing to
  name four rows that have no shape, including the case where two definitions coincide on four
  bells; the leading run over ten rows including a run of the whole stage, a run of three and a
  row with no run; the rule that a run is at least two bells, and that a run of two scores
  nothing at the default minimum but counts when asked for; a block of every named row on six
  for its named count, its per name counts, its longest run and its front runs, with rounds
  scoring nothing; a block with nothing in it scoring nothing; four rejections in `Analyse`;
  hits carrying the row and the position they were found at and coming back in a settled order;
  the score per hundred rows; and the rendered description.
- `touch`: plans read with full stops, spaces and either case, with four rejections and the case
  of a method that takes no calls; a plain course rung from an empty plan for its length, its
  leads, its truth, its plan string, its call counts and its lead heads starting and finishing
  at rounds; a bob at every other lead of Plain Bob Minor giving a hundred and twenty changes in
  ten leads, true, with five bobs called at the even leads; a bob at every lead coming round in
  six leads but ringing thirty-six rows twice; a repeat count of one and of three, the second of
  which does come round; four rejections in `Compose`; the truth summary and the music report of
  a touch with a rejection; and the search over three plans finding the seventy-two, skipping a
  plan the method cannot ring, and reporting when none of the plans is usable.
- `report`: table rendering, right alignment and trailing padding, short rows, rune counting for
  multi byte headers, the fixed digit float and scientific formats, the boolean, integer and
  integer list formats, and the bar cell.
- `cli`: the usage screen with no arguments, `help` in three spellings, `version` in three
  spellings, an unknown command, per command help, an unknown flag, `row` from a row, from a
  name and from a stage alone with six rejections, `notation` from the catalogue and from a place
  notation with five rejections, `course` over a short method row by row, over a long one as lead
  heads, and with `-heads`, `line` over a lead and over a course with two rejections, `truth`
  over a plain course and over a false touch with a rejection, `music` over a course, over a row
  with nothing in it, and over a named row, with three rejections, `search` with three
  rejections, `methods`, `report` over a method with calls and over one without, and reading a
  method from a file with five rejections.

## Container checks

| check                                                                                                        | result                                                                                                 |
| ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| `docker build --platform linux/amd64 -t belfry:verify .`                                                     | succeeded; the builder stage ran `go vet ./...` and `go test ./...` with `GOPROXY=off` and both passed |
| `docker run --rm --network none belfry:verify version`                                                       | version line plus the study tool notice, exit 0                                                        |
| `docker run --rm --network none belfry:verify methods`                                                       | the same eight rows as the host run, every course true and coming round                                |
| `docker run --rm --network none belfry:verify course -file /examples/cambridge-surprise-minor.method -heads` | five lead heads, 24 changes a lead, 120 a course, true, comes round                                    |
| `docker run --rm --network none belfry:verify truth -file /examples/plain-bob-major.method -plan p-`         | 224 rows, 224 distinct, true, comes round, rounds rung once                                            |
| `docker run --rm --network none belfry:verify course -file /examples/cannot-pair-off.method`                 | refused the notation and said which bells cannot pair off, exit 1                                      |
| `docker run --rm --network none belfry:verify search -method plain-bob-minor -length 2`                      | the same nine plans as the host run, five of them usable, shortest 72 changes                          |

The final image is `scratch` and contains only the binary and `examples/`.

## Command smoke tests

The exit code column is the observed code.

| command                                                     | observed result                                                                              | exit |
| ----------------------------------------------------------- | -------------------------------------------------------------------------------------------- | ---- |
| `version`                                                   | version line plus the study tool notice                                                      | 0    |
| `help`                                                      | ten commands, the exit codes, the eight methods, the six named rows                          | 0    |
| `methods`                                                   | eight methods, every plain course true and coming round                                      | 0    |
| `row -row 142635`                                           | even, order 5, cycles `(1)(24653)`, inverse `135264`, 8 places moved from rounds, no name    | 0    |
| `row -name kings -stage 8`                                  | `75312468`, even, order 4, cycles `(1764)(25)(3)(8)`, 18 places moved from rounds            | 0    |
| `row -stage 6`                                              | rounds, order 1, name rounds                                                                 | 0    |
| `notation -method plain-bob-minor`                          | twelve changes from rounds, half lead `654321`, lead head `135264`, palindromic, hunt bell 1 | 0    |
| `notation -method plain-bob-doubles`                        | ten changes, lead head `13524`, palindromic                                                  | 0    |
| `course -method plain-bob-minimus`                          | 24 rows over 3 leads, backrounds at row 4, true, comes round, 12 even and 12 odd             | 0    |
| `course -method plain-bob-doubles`                          | 40 rows over 4 leads, true, comes round                                                      | 0    |
| `course -method cambridge-surprise-minor`                   | 120 rows over 5 leads of 24, true, comes round                                               | 0    |
| `course -method plain-bob-triples -heads`                   | six lead heads, 84 changes a course                                                          | 0    |
| `course -method plain-bob-major`                            | printed the lead heads and said the course is longer than it prints                          | 0    |
| `course -file examples/sixths-place-lead-end.method -heads` | one lead, lead head rounds, every bell a hunt bell, 12 changes a course                      | 0    |
| `line -method plain-bob-minor -bell 1 -lead`                | path `1 2 3 4 5 6 6 5 4 3 2 1 1`, moved in 10 changes, made a place in 2                     | 0    |
| `line -method cambridge-surprise-minor -bell 2 -lead`       | 25 places, moved in 20 changes, made a place in 4, covering places 1 to 6                    | 0    |
| `truth -method plain-bob-minor`                             | 60 rows, 60 distinct, true, comes round, rounds once, not an extent on 720                   | 0    |
| `truth -method plain-bob-minor -plan p-`                    | 120 rows, 120 distinct, true, comes round                                                    | 0    |
| `truth -method plain-bob-minor -plan --`                    | 72 rows, 36 distinct, 36 rows rung more than once, false, rounds twice                       | 0    |
| `truth -method plain-bob-major -plan ppps`                  | 768 rows, 768 distinct, true, comes round                                                    | 0    |
| `music -method plain-bob-minor`                             | 5 runs at the front, 1 named row, longest run 6, backrounds found once                       | 0    |
| `music -method plain-bob-major`                             | 9 runs at the front, longest run 8, backrounds found once                                    | 0    |
| `music -row 13527486`                                       | no run of 4 or more and no named row                                                         | 2    |
| `music -row 13572468`                                       | one named row, queens                                                                        | 0    |
| `touch -method plain-bob-minor -plan p-`                    | 120 changes, 10 leads, 5 bobs called at leads 2 4 6 8 10, true, comes round                  | 0    |
| `touch -method plain-bob-minor -plan ss`                    | 72 changes, 6 leads, 6 singles, true, comes round                                            | 0    |
| `search -method plain-bob-minor -length 2`                  | nine plans, five usable, shortest the plan `ssssss` at 72 changes in 6 leads                 | 0    |
| `search -method plain-bob-major -length 2`                  | nine plans, five usable, shortest the plan `ssssssssss` at 160 changes in 10 leads           | 0    |
| `report -method plain-bob-minor`                            | twelve rows over six packages, including the touch `p-` at 120 changes                     | 0    |
| `report -method cambridge-surprise-minor`                   | ten rows, no touch row because the method carries no calls                                | 0    |
| `course -h`                                                 | the flag list on standard output                                                             | 0    |
| `course -nope`                                              | `flag provided but not defined: -nope` and the flag list                                     | 1    |
| `quarter`                                                   | `unknown command "quarter"` and the usage screen                                             | 1    |
| `row -row 112345`                                           | the row has bell 1 twice                                                                     | 1    |
| `row -name queens`                                          | a named row needs `-stage`                                                                   | 1    |
| `notation -notation -15- -stage 6`                          | the three bells between place 1 and place 5 cannot pair off                                  | 1    |
| `notation -method stedman-triples`                          | the method is not in the catalogue, and the eight that are were listed                       | 1    |
| `line -method plain-bob-minor -bell 7`                      | bell 7 is not one of the six bells                                                           | 1    |
| `truth -method plain-bob-minor -plan pq`                    | Plain Bob Minor has no call `q`, and the symbols it takes were listed                        | 1    |
| `music -min 1`                                              | a run has to be at least two bells long                                                      | 1    |
| `touch -method plain-hunt-minor -plan -`                    | Plain Hunt Minor has no call `-`                                                             | 1    |
| `search -method plain-hunt-minor -length 2`                 | the method has no calls, so there is nothing to search over                                  | 1    |
| `search -method plain-bob-minor -length 7`                  | a plan length of 7 is outside the range 1 to 6                                               | 1    |
| `course -file examples/cannot-pair-off.method`              | named the file, the line and the bells that cannot pair off                                  | 1    |

## Known limitations

- The catalogue is eight methods and the calls are two, given only for Plain Bob Minor and
  Plain Bob Major. This is a study tool, not a method library, and it has no way to look
  anything up: every method it knows is a place notation written into `method.Catalogue` or
  read from a file.
- The named rows and the music weights are this tool's own definitions. They are set out in
  the README and in the package comment of `internal/music` so that they can be checked, but
  they are not anybody else's scoring scheme and no score printed here is comparable with a
  score from elsewhere.
- Music is counted at the two ends of the row only. Runs in the middle, and the many other
  things a listener notices, are not counted at all.
- `search` is a brute force walk over every plan of the length asked for, which is three to
  the power of the length for a method with two calls, and each plan is rung out in full. The
  length is capped at six for that reason, and the search says nothing about plans that mix
  lengths or that call at anything other than a lead end.
- Calls are rung at lead ends only, and a call replaces the last change of the lead. Calls that
  work differently are outside what this tool can express.
- A plan is repeated as a whole. `-repeat 0` stops only when rounds comes up at the end of a
  whole pass through the plan, so a plan of two leads whose method comes round after five will
  ring the course twice: `truth -method plain-bob-minor -plan pp` gives 120 rows and reports
  itself false, which is the right answer to the question as asked rather than a fault.
- `PlainCourse` and `Compose` give up after 64 and 128 leads respectively. A lead head on
  sixteen bells can have an order in the thousands, and this tool will refuse to ring it rather
  than take the time.
- Extents are only counted up to ten bells, because past that the number of rows is larger than
  anything this tool would be asked about. `truth` prints the extent length and whether the
  block is one only when it can work the length out.
- Truth is the only property of a composition checked here. Whether a touch is in a form anybody
  would accept, and whether the calls could be called in the tower, are not questions this tool
  asks.
- `course` prints the rows only up to 100 of them and prints lead heads beyond that, so the row
  by row output of a longer method has to be asked for a lead at a time with `notation`.

## Provenance

Belfry was written from scratch for this repository. There is no upstream project and no
upstream fix commit behind any part of it, so any process that requires a real upstream repair
as evidence does not apply here and is left for human review.
