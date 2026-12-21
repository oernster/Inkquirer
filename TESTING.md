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
| `internal/infrastructure` | none | it needs an HTTP server and a disk; its suites use a local test server and a temporary folder; the lines left are failures a healthy disk does not give (the HTML parser failing on a string, a JSON encoding error, a pictures folder that cannot be listed) |

## What each suite proves

`internal/domain` holds each requirement's acceptance example: a section
newest first with a repeated link once (FR-005); stories with no link
never taken for one another; the first story with a picture leading, the
first story leading when none has one, at most the room given after it
(FR-006, FR-007, FR-011); each publisher credited once, in order (FR-018);
the smallest picture that fills the space, else the widest, for the
Guardian's sizes and the BBC's (FR-009, FR-022); a BBC picture offered at
its other widths in both address forms, a malformed or unmeasured one left
alone (FR-022); the catalogue's publisher replacing a feed's own title
(FR-018); an NPR picture offered at each measured width below its
original and never above, the lead at 1540 px taking 2048 and a column 240,
an address not of NPR's exact form left alone (FR-024); a failed guessed size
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
feed named when refused, the failure logged (FR-022, FR-023); every
fetch, a feed or a picture, given no more than 20 s (NFR-NET-001); a
catalogue feed's stories credited by its publisher's name (FR-018).

`internal/infrastructure/stories` reads a synthetic feed holding each
picture form measured on the real feeds (the BBC's thumbnail, the
Guardian's sizes, the Independent's unsized picture, NASA's image with its
`srcset` in the full HTML, NPR's story with none) and checks the order the
picture is looked for in: Media RSS, the full HTML, the description; a
tracking pixel passed over for the picture after it; a video, an address
that is not https or an unreadable width giving nothing.

`internal/infrastructure/keep` keeps an edition and reads the same edition
back; starts empty without a fault when nothing is kept; refuses another
format; fetches a picture once, then reads it from the folder; fetches
again a kept picture that no longer decodes; removes on saving each kept
picture the edition no longer offers; refuses a picture over the paper's
4 MiB (NFR-PIC-001) while keeping one the size of New Scientist's largest
measured, 2,315,724 bytes; still draws a picture that cannot be kept, logging the
failure.

Each of those rules was taken out in turn (a repeated link kept, the first
story always leading, the widest picture always chosen, no fallback from a
guess, a failed feed losing its stories, a publisher credited twice, the
front page ignoring "My feeds", a feed fetched once per section, a picture
never falling back, staleness never shown; in phase 2 the BBC's larger
sizes never added, either address form ignored, the catalogue's publisher
ignored, a feed or a picture fetched with no time limit, the description
never looked in, a video taken for a picture, any image taken for a picture,
`srcset` ignored, old pictures never removed, a kept picture never read, a
kept picture never written, the standard limits used in place of the
paper's; after amendment 1 NPR's sizes never added, NPR asked for wider than
the original, the original's width not read from the address, the exact
mark not required, the byte limit back at 2 MiB) and the test that covers it was seen to fail. `tests/structural` was seen to fail with a domain file taking
`time.Now` as a value.

## What the tests never do

They never reach the network, the tablet or the clock: times are fixed in
each test and the owner's zone is London's. The infrastructure suites talk
to a server on this machine (the shared `testkit`) and write only to a
temporary folder.

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestAPictureFallsBackToTheNamedSize ./internal/application/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
