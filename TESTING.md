# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the dashboard is tested in its own repository,
`remarkablepro-common`, with its own gate; this suite tests how the
newspaper uses it. Run both after changing the shared module.

## The gate

```powershell
.\test.ps1
```

`test.ps1` runs the shared module's `gate.ps1` over this tree, the gate
every reMarkablePro repository runs. It runs these in order, stopping at
the first failure:

1. `gofmt -l` over `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor
   and naming every function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through hand-written fakes of its ports |

## What each suite proves

`internal/domain` holds each requirement's acceptance example: a section
newest first with a repeated link once (FR-005); stories with no link
never taken for one another; the first story with a picture leading, the
first story leading when none has one, at most the room given after it
(FR-006, FR-007, FR-011); each publisher credited once, in order (FR-018);
the smallest picture that fills the space, else the widest, for the
Guardian's sizes and the BBC's (FR-009, FR-022); a failed guessed size
falling back to the size the feed named, a failed named size to nothing
(FR-023); a failed feed keeping its last stories, a feed no section holds
dropped, the update time and its staleness following the section's latest
fetch (FR-015, FR-016).

`internal/application` drives the paper through fakes: a refresh fetching
each feed once however many sections hold it, logging a failure and keeping
the edition (FR-014, FR-015), an edition that cannot be kept logged; the
kept edition read at start, an unreadable one logged (FR-016); a section
page worded as the mock-ups word it, masthead, tabs, lead and credits
(FR-001, FR-002, FR-006, FR-018); the paper opening on Top stories, after
"My feeds" when the owner lists any (FR-004, FR-019); an old section marked
stale; the lead's picture asked for at 1536 px, then at the 240 px the
feed named when refused, the failure logged (FR-022, FR-023).

Each of those rules was taken out in turn (a repeated link kept, the first
story always leading, the widest picture always chosen, no fallback from a
guess, a failed feed losing its stories, a publisher credited twice, the
front page ignoring "My feeds", a feed fetched once per section, a picture
never falling back, staleness never shown) and the test that covers it was
seen to fail. `tests/structural` was seen to fail with a domain file taking
`time.Now` as a value.

## What the tests never do

They never reach the network, the tablet or the clock: times are fixed in
each test and the owner's zone is London's.

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestAPictureFallsBackToTheNamedSize ./internal/application/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
