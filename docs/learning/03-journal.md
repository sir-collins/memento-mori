# Build journal

A chronological log of how this app got built: what we did, why we did it
that way, and what tripped us up. `01-progress.md` tracks *what's done*. This
file tracks *how we got there*.

## 2026-11-25: Project 0, setting up

The idea came out of a conversation with an LLM: a *memento mori* tracker
that shows a whole life as a grid of weeks. It suits a first Go project
because the core is pure, deterministic date maths, and that's easy to
unit-test before any HTTP, database or UI gets involved.

**Stack decisions**

- **Go with the standard library only** for the backend. Go 1.22 added
  method and path-parameter routing to `net/http`, so a framework (Gin, Echo,
  Chi) would mostly hide the things worth learning: handlers, middleware as
  plain function wrapping, explicit errors.
- **A deep React stack** for the frontend, on purpose: TanStack
  Router/Query/Form/Table/Virtual, Zustand for client state, shadcn/ui,
  Zod. The split to learn is *server state* (TanStack Query owns whatever came
  from the API) vs *client state* (Zustand owns settings the user typed).
- **Monorepo** (`api/` + `web/` in one repo) so a feature that touches both
  sides lands as one branch and one PR, and so Project 6 can `embed` the
  built frontend into the Go binary.

**Carrying the working rules over.** The rules from n-fundamentals-pro
(explain before coding, a branch per step, ask before every commit/push/PR,
no attribution trailers, progress + journal on every step) lived in Claude
memories tied to that project's folder. A session in a new folder doesn't
see them, so they're now in this repo's `CLAUDE.md`.

**Gotcha: Go compiled from source.** `brew install go` on this Intel Mac
found no prebuilt bottle for this macOS version and compiled Go from source,
which took several minutes instead of seconds. Nothing was broken. It just
looked like a hang.

**Lesson:** for project rules to survive, they need to live in the project
(`CLAUDE.md`), not in tool memory tied to one folder.

## 2026-11-25: Project 0, publishing to GitHub

All the setup files went into `main` as a single commit
(`Add initial project structure and documentation`) instead of the planned
"initial commit + setup PR". That's fine for a repo's first commit: there's
no `main` on the remote yet for a PR to target. The repo is public at
`sir-collins/memento-mori`. This wrap-up (ticking the last box) is the first
change that goes through the normal branch → PR → merge flow.

**Gotcha: `gh repo create` needs a visibility flag when run non-interactively.**
Run via `!` inside Claude Code, `gh` can't show its prompts, so it fails with
"`--public`, `--private`, or `--internal` required". Pass the flag (and
`--push` to push `main` in the same command).

## 2026-11-28: Project 0, rebuilding on WSL

The Intel Mac crashed, so the project moved to WSL2 (Ubuntu 26.04) on a
fresh clone. The repo itself was safe on GitHub, which is the whole point
of publishing early. Only the tools had to come back. git, `gh` (already
logged in), node and npm were present; Go was the one gap.

**Why the official tarball, not `apt install golang`.** Ubuntu's Go package
often lags behind the current release. A Go toolchain is just one
self-contained folder, so go.dev's recommended install is: download the
tarball, check its SHA-256 against the one go.dev publishes, unpack it into
`/usr/local/go`, and put it on `PATH`. Upgrading later is "delete the folder,
unpack the new one". We matched the Mac's version (1.27.4).

**GOROOT vs GOPATH.** `GOROOT` (`/usr/local/go`) is where Go *itself* lives:
compiler and standard library. `GOPATH` (`~/go`) is where Go keeps
downloaded modules and, in `~/go/bin`, binaries from `go install`. That's
why both `bin` folders went onto `PATH` in `~/.bashrc`. Since Go modules,
your own code does *not* need to live inside GOPATH.

**Gotcha: `sudo` doesn't work through Claude Code's `!` prefix.** `!`
runs commands without an interactive terminal, so sudo fails with "A
terminal is required to authenticate". Anything that asks for a password
has to run in a separate WSL terminal.

**Gotcha: a wrapped paste becomes two commands.** The long scratchpad path
wrapped onto a second line when pasted, so bash tried to *execute* the
tarball ("Permission denied"). The fix was to move the file to
`~/Downloads` so the command fits on one line.

**Deferred:** `golangci-lint` gets installed in Project 1, when linting
comes up on the roadmap.

## 2026-11-30: Project 1, Step 1: the Go module and layout

First Go code. Nothing clever yet, just the skeleton the rest of the
backend hangs on:

```
api/
├── go.mod
├── cmd/server/main.go
└── internal/life/doc.go
```

**The module lives in `api/`, not the repo root.** `web/` will be its own npm
project, so each half of the monorepo gets its own toolchain root. Go
commands (`go build ./...`, `go test ./...`) run from `api/`.

**Module path `github.com/sir-collins/memento-mori/api`.** Every import path
inside the module starts with it, so the domain package is imported as
`github.com/sir-collins/memento-mori/api/internal/life`. It looks like a URL
because that's where `go get` would find it. A short local name like
`memento-mori/api` also builds, but it could never be fetched.

**Packages are folders; capitals are exports.** Every `.go` file in a folder
shares one package. A capitalised name (`BuildSummary`) is visible to other
packages, and a lowercase one isn't. There are no `public`/`private` keywords.

**`cmd/<name>` holds programs.** A folder with `package main` and `func
main()` builds into an executable, so `cmd/server` becomes `server`. `main`
stays thin: the logic goes in packages that tests can import.

**`internal/` is enforced by the compiler.** Only code under the folder that
*contains* `internal/` (here `api/`) can import it. Another module
importing `.../api/internal/life` fails to build. For an app, putting nearly
everything under `internal/` is the normal choice: we can reshape it freely.

**The package comment lives in `doc.go`.** Per the commenting standards,
each package gets exactly one `// Package life ...` comment, and a
dedicated file gives it an obvious home. `go doc ./internal/life` prints it.

**Gotcha: `go mod init` writes the full patch version.** `go.mod` says
`go 1.27.4`, not `go 1.27`. Since Go 1.21, the `go` line is a real minimum
toolchain requirement, and `go mod init` fills in the exact version you're
running. That's fine for us; it only matters for people on older Go.

**No `go.sum` yet.** That file records checksums of outside dependencies.
We only use the standard library, so there's nothing to record.

## 2026-11-30: Project 1, Step 2: Go basics in `life`

The `life` package got its vocabulary, but no date maths yet: a `Summary`
struct, a `WeekStatus` enum, one method, one sentinel error and the first
tests. `go test ./...` has something to run for the first time.

**Structs and zero values.** `Summary` is just five `int` fields. Go has no
constructors and no `undefined`: `Summary{}` is a valid value with every
count at 0, so types are designed so that "all zeros" means something
sensible ("nothing computed yet"). No `json:"..."` tags: JSON is an HTTP
concern, and Project 2 decides whether the API reuses this type.

**Typed strings instead of an `enum` keyword.** `type WeekStatus string`
plus three constants. We picked strings over `iota` ints because these
values will leave the program as JSON (`"status":"past"`) and read well in
logs. The type stops a plain `string` *variable* from being passed by
accident, but `WeekStatus("banana")` still compiles. Hence `Valid()`.

**Methods are functions with a receiver.** `func (s WeekStatus) Valid()
bool`. The `(s WeekStatus)` is the receiver, Go's `this`. It's a *value*
receiver (a copy), which suits a small value that's never modified.
Pointer receivers come when something must change in place.

**Errors are values.** `ValidateTargetYears` returns an `error`, and `nil`
means success. `ErrInvalidTargetYears` is a *sentinel*: a package-level
variable callers compare against with `errors.Is`. `errors.Is` also sees
through wrapping (`fmt.Errorf("parse request: %w", err)`), and there's a
test proving it. Project 2 will turn that error into a `400`.

**Clamp, don't reject.** Only a target age outside 1–120 is an error. A
future birthdate or an age past the target is a legitimate state (all
weeks future / all weeks past) and gets clamped in `BuildSummary` later.

**Gotcha: a sentinel's message can't easily use a constant.**
`errors.New("... " + strconv.Itoa(MaxTargetYears))` works, but it hides a
simple value behind code. We kept the literal `120` in the message, with a
comment saying to update both together.

**Preview of table-driven tests.** The validation test is already a slice of
`{name, input, want}` cases run through `t.Run`, so each case shows up as
its own subtest (`TestValidateTargetYears/upper_bound`). The dedicated
testing step goes deeper.

## 2026-12-01: Project 1, Step 3: dates, UTC midnight and DST

Three small unexported helpers in `api/internal/life/date.go`: `dateOnly`,
`daysBetween` and `birthdayInYear`. Every later step depends on them.

**An instant is not a date.** A `time.Time` is an exact moment plus a
location used for display. The app works in *calendar dates* (a birthdate,
"today"). Go has no date type, so the convention is: **a date is midnight
UTC on that day.** Every date inside `life` has that form.

**The DST trap.** `int(b.Sub(a).Hours() / 24)` assumes 24-hour days. In New
York, 8 March 2026 had 23 hours, so midnight 7 March → midnight 9 March is
47 hours, and the naive count says **1** day. UTC has no DST, so once both
ends are UTC midnight, dividing by `24 * time.Hour` is exact. A test
(`TestNaiveDayCountLosesADayAcrossDST`) records the failure on purpose.

**The `Truncate` trap.** `t.UTC().Truncate(24 * time.Hour)` looks like
"date only", but it converts first. 01:00 on 1 December in Nairobi is 22:00
on 30 November in UTC, so you get yesterday. `dateOnly` reads `t.Date()` *in
t's own zone* and rebuilds it with `time.Date(..., time.UTC)`. Whoever calls
`life` decides whose "today" it is by passing `now` in that person's zone.

**Decision: 29 February birthdays fall on 28 February in common years.**
`AddDate` would quietly roll over to 1 March (the legal rule in some
countries). We chose 28 February so the birthday stays in February, and
wrote it explicitly in `birthdayInYear`, with a doc comment and tests for
2027 (common), 2100 (century, not leap) and 2400 (divisible by 400).

**`Equal`, not `==`.** `==` compares a `Time`'s internals: location and the
monotonic clock reading `time.Now()` attaches. Two values for the same
instant can fail `==`. The tests use `Equal`.

**`_ "time/tzdata"` in the tests.** `time.LoadLocation` reads the OS zone
database. WSL has one, but a minimal container may not. The blank import
(`_` = import for its side effect only) builds the database into the test
binary.

**Gotcha: hand-aligned comments.** Two `// UTC±n` comments on neighbouring
lines got an extra space added by hand, to line them up. The two lines were
already the same length, so `gofmt` (which aligns consecutive trailing
comments itself) took the space back out. `gofmt -l .` caught it and
`gofmt -w` fixed it. The lesson: let the tool format, don't hand-align. An
editor that formats on save avoids this entirely.

## 2026-12-04: Project 1, Step 4: `BuildSummary`

The first public function that does real work:
`BuildSummary(birthDate, now, targetYears) (Summary, error)`.

**The row model and the week-53 rule.** Each grid row is one year of age,
from a birthday to the day before the next. A row has 52 weeks; 52 × 7 =
364, so the last week takes the 1–2 leftover days. In code it's one cap:
`week = min(days/7, WeeksPerYear-1)`. There is never a week 53, so the grid
is always exactly `targetYears × 52` cells and every row starts on a birthday.
`min` is a built-in since Go 1.21.

**One place decides where today is.** The unexported `weekPosition(birth,
today) (age, week)` does the locating. Step 5 will reuse it to mark the
current cell, so the counter and the grid can't disagree.

**Clamp, don't reject.** A future birthdate gives every week remaining, and
an age at or past the target gives every week lived; both have
`CurrentWeek` 0. Only a bad target age is an error.

**`(T, error)` and zero values.** On error, `BuildSummary` returns
`Summary{}` with the error, and callers must not use the summary. A test
checks both halves.

**Guard clauses.** The odd cases come first, each with an early `return`:
invalid target, future birth, past the target. The normal calculation then
reads top to bottom, unindented, with no `else`.

**Passing `now` in.** `BuildSummary` never calls `time.Now()`, so a test
can pin "today" to 13 March 1991 and get the same answer forever.

**Testing a property, not just examples.** Besides 13 fixed cases (week
boundaries on days 6/7, days 357 and 364 in week 52, the first birthday as
week 53, 29 February births, a Los Angeles evening that crosses a week
boundary in UTC, future birth, the target birthday), every case checks
`lived + (current ? 1 : 0) + remaining == total`. `go test -cover` reports
100% of statements.

**Gotcha: pick test dates that actually discriminate.** A time-zone test
only proves something if the local date and the UTC date land in *different*
weeks. The first date considered (30 November) was day 261 vs 262 of the
row, which is the same week either way, so the test would have passed even
with the bug. 27 November (day 258 vs 259) sits on a boundary. We worked
the day numbers out separately in Python before writing the expected values.

**Coverage isn't correctness.** 100% means every line ran, not that every
answer is right. The invariant and the boundary cases are what give
confidence.

## 2026-12-22: Project 1, Step 5: one cell per week

`BuildWeeks(birthDate, now, targetYears) ([]Week, error)` returns the whole
grid: one `Week` per cell with its index, row, week-of-row, date range and
status. That's the data the frontend will draw.

**Inclusive `End`.** These are dates, not moments in time, and "14–20 March" is
how a person reads a week, so `End` is the week's last day. The next cell
starts the day after. An exclusive end is common in code, but our arithmetic
already lives in `daysBetween`, so readability won.

**The week-53 rule, visible in the data.** Weeks 1–51 are 7 days. Week 52
runs to the day before the next birthday: 8 days in a 365-day row, 9 in a
366-day one.

**Gotcha: a 366-day row doesn't need a 29 February inside it.** For someone
born on 29 February, the row from 28 Feb 2003 to 28 Feb 2004 contains no
leap day, yet it's 366 days long: the *next* birthday moves from the 28th to
the 29th. Checking the dates in Python before writing the test caught this.
The doc comment now says "when the row is 366 days long" rather than
"when it contains a leap day".

**Status comes from the counter.** `BuildWeeks` calls `BuildSummary` and
reads each cell's status off its counts (`statusAt`). The grid can't
disagree with the counter, and the clamping (future birth, past the target)
comes for free. (The Step 4 note said Step 5 would reuse `weekPosition`
directly; going through `BuildSummary` reuses it one level up, which is
simpler.)

**Slices: length vs capacity.** `make([]Week, 0, s.TotalWeeks)` creates an
empty slice with room for every cell, so `append` never has to allocate a
bigger array and copy. Preallocate when you know the size.

**Range over an int (Go 1.22+).** `for year := range targetYears` counts
0..targetYears-1, the modern way to write a counting loop.

**Range loops copy.** `for _, w := range weeks` gives a *copy* of each
`Week`. Changing `w.Status` would change nothing in the slice; you'd write
`weeks[i].Status = ...`. The tests only read, so copies are fine there.

**Property tests, and proving they bite.** Rather than listing thousands of
expected cells, the tests check rules every grid must satisfy, across five
lives: right size, indexes in order, no gaps or overlaps in time, rows
starting on birthdays, week lengths of 7 / 8–9, past-cell count ==
`WeeksLived`, and exactly one current cell whose range contains today. To
check the tests can actually fail, we briefly broke week 52's end date: the
gap check failed immediately ("week 52 ends 1991-03-12, week 53 starts
1991-03-14"). Then we restored the file.
