# Progress

Tracking status against [00-roadmap.md](./00-roadmap.md).

## Project 0: Setup (done)

- [x] Install Go via Homebrew: `go1.27.4 darwin/amd64` (built from source, no bottle)
- [x] Repo at `~/Projects/memento-mori`, monorepo layout (`api/`, `web/`, `docs/`)
- [x] `CLAUDE.md` with the working rules (learning mode, branch per step,
      ask before git actions, no attribution trailers, docs on every step)
- [x] `docs/02-commenting-standards.md`, adapted for Go doc comments + TSDoc
- [x] Roadmap, progress and journal in `docs/learning/`
- [x] GitHub repo `sir-collins/memento-mori` (public). Everything landed on `main`
      as one commit; `gh repo create --public --source=. --remote=origin --push`
      published it. This wrap-up went through branch `project-0-step-1-setup-wrapup` + PR
- [x] Rebuilt the dev environment on WSL2 (Ubuntu 26.04, x86_64) after the Intel
      Mac died: re-cloned to `~/projects/memento-mori`; git, gh (logged in),
      node 26/npm 11 were already present. Go `go1.27.4 linux/amd64` installed from
      the official go.dev tarball (SHA-256 verified) into `/usr/local/go`;
      `~/.bashrc` adds `/usr/local/go/bin` and `$HOME/go/bin` to `PATH`.
      `golangci-lint` deferred until Project 1 needs it

## Project 1: Go Foundations & the Pure Domain (in progress)

- [x] Step 1: `go mod init` + standard layout. Module
      `github.com/sir-collins/memento-mori/api` in `api/go.mod` (`go 1.27.4`).
      `api/cmd/server/main.go` is a thin `package main` that prints a line;
      `api/internal/life/doc.go` holds only the `// Package life` comment.
      Checked with `go build ./...`, `go vet ./...`, `go run ./cmd/server`,
      `gofmt -l .` and `go doc ./internal/life`
- [x] Step 2: Go basics in `life`. `summary.go`: `Summary` struct (no JSON tags
      yet), consts `WeeksPerYear = 52` / `MaxTargetYears = 120`,
      `ValidateTargetYears`. `week.go`: `WeekStatus` typed string (`past`,
      `current`, `future`) with a value-receiver `Valid()` method. `errors.go`:
      sentinel `ErrInvalidTargetYears`. `life_test.go`: first tests, covering the
      bounds via `errors.Is`, `%w` wrapping and `Valid()`. All in `api/internal/life/`
- [x] Step 3: `time.Time` + normalising dates to UTC midnight.
      `api/internal/life/date.go` (unexported): `dateOnly` (local calendar date →
      UTC midnight), `daysBetween` (exact across DST), `birthdayInYear` +
      `isLeapYear`. **Decision:** a 29 Feb birthday falls on **28 Feb** in common
      years. `date_test.go` covers Nairobi/LA local dates, the NY 2026 DST change,
      leap and century years, and imports `time/tzdata`
- [x] Step 4: `BuildSummary(birthDate, now, targetYears) (Summary, error)` in
      `api/internal/life/summary.go`. Rows start on each birthday; the week within a
      row is `min(days/7, 51)`, so the 1–2 leftover days fold into week 52 (the
      week-53 rule). The unexported `weekPosition` does the locating, and Step 5 will
      reuse it so the grid and counter agree. Future births and ages past the target
      are clamped (`CurrentWeek` 0). `summary_test.go`: 13 cases + an invariant check
      (lived + current + remaining = total) + invalid targets. Coverage 100%.
      `docs/02-commenting-standards.md` example now returns `(Summary, error)`
- [x] Step 5: `BuildWeeks(birthDate, now, targetYears) ([]Week, error)` in
      `api/internal/life/week.go`. `Week` has `Index`, `Year`, `WeekOfYear`, and
      `Start`/`End` as UTC-midnight dates. **Decision:** `End` is **inclusive**.
      Rows start on birthdays; weeks 1–51 are 7 days and week 52 runs to the day
      before the next birthday (8 or 9 days). Statuses come from `BuildSummary`'s
      counts (`statusAt`), so the grid always matches the counter.
      `week_test.go`: property checks (size, no gaps, rows on birthdays, week
      lengths, current cell contains today) over 5 lives, a fixed 29 Feb row,
      clamping and an invalid target. Coverage 100%
- [ ] Step 6: tooling pass: `golangci-lint`, coverage, `go vet`/`gofmt`; then the
      Project 1 wrap-up (README) ← up next

## Project 2: JSON API

## Project 3: Frontend Foundation

## Project 4: Interactive Grid

## Project 5: Persistence & Notes

## Project 6: Ship It

## Project 7: Stretch (v2)
