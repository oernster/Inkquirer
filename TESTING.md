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

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree, the gate
every reMarkablePro repository runs. The formatting is
checked first and stops it; the rest run at the same time, each told in this
order. Any failure fails the gate:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a
   statement was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through hand-written fakes of its ports |
| `internal/infrastructure` | none | it needs an HTTP server and a disk; its suites use a local test server and a temporary folder; the lines left are failures a healthy disk does not give (the HTML parser failing on a string, a JSON encoding error, a pictures folder that cannot be listed) |
| `internal/ui` | none | measured at 97.5% (`app`), 94.7% (`paint`) and 100% (`layout`); the run loop's lines left are a story page that fails to compose, the context ending while the settings fault shows and a picture load cancelled mid-batch, each a race the fake screen cannot time |

## What each suite proves

`internal/domain` holds each requirement's acceptance example: a section's
feeds taking turns, newest first within each, with a story told twice shown once (FR-005); stories with no link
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
"My feeds" when the user lists any (FR-004, FR-019); an old section marked
stale; the lead's picture asked for at 1536 px, then at the 240 px the
feed named when refused, the failure logged (FR-022, FR-023); every
fetch, a feed or a picture, given no more than 20 s (NFR-NET-001); a
catalogue feed's stories credited by its publisher's name (FR-018); the
sources listed as the catalogue's publishers then "My feeds", a saved
source no section holds logged and dropped, a tap turning a source off
and on with each choice saved, the last source kept on with the note and
a choice that cannot be saved kept with its note (FR-025 to FR-031).
`internal/domain` holds the same rules over sample sections, the user's
section listed last wherever it stands.

`internal/infrastructure/stories` reads a synthetic feed holding each
picture form measured on the real feeds (the BBC's thumbnail, the
Guardian's sizes, the Independent's unsized picture, NASA's image with its
`srcset` in the full HTML, NPR's story with none) and checks the order the
picture is looked for in: Media RSS, the full HTML, the description; a
tracking pixel passed over for the picture after it; a video, an address
that is not https or an unreadable width giving nothing.

`internal/infrastructure/settings` reads the user's feeds in the file's
order, ignoring keys it does not read (FR-019); a missing file and one listing no
feeds each give none without a fault; a file that is not JSON, lists a feed
without an https address or cannot be read is an error naming the file. It
saves the sources turned off under `sourcesOff`, keeping a key it does not
read, every source on as an empty list, making the file and its folder
when there is none (FR-026).

`internal/ui/layout` checks both geometries: every box inside the page and
none overlapping, five story slots in landscape (three with a picture) and
four in portrait, the size table against NFR-LEGIBLE-001, the tabs in two
rows, each tab sized to its name within its row.

`internal/ui/paint` draws the section page in each layout with pictures at
hand, with none and with pictures still coming; the portrait page stale
with "My feeds"; an empty section; the menu, the sources screen in both
layouts, a story page and the fault screen. Each frame must match its golden image in `testdata` pixel for
pixel (the shared `testkit.Golden`); the goldens were inspected against
the landscape drawing and the portrait drawing when written. Each story's
publisher is drawn on the rule above it (FR-032); the page goldens failed
when those names were first drawn. It also checks a
picture cropped about its centre and a page drawn the same twice.

`internal/ui/app` runs the paper on the shared fake screen with a painter
that writes what it drew: the kept edition shown first, then the fetched
one, the next refresh in 30 minutes (FR-004, FR-014, FR-016); a tab showing
its section (FR-003); the lead and a further story opening their story
pages, Back returning (FR-012, FR-013); the menu's Back and Close (FR-017);
a turn redrawing in portrait with taps read against it (FR-020); a picture
pending, then drawn, one that cannot be had leaving its story without
(FR-011); the sources screen turning a source off, saved, its section gone,
the last source refused with the note and a source turned on fetching a
new edition when the screen closes (FR-025 to FR-029); a story made the
lead by a source turned off getting its picture once the screen closes
(FR-011); the saved choice
the paper starts with, one turning every source off dropped (FR-031); a
broken settings file shown with the menu still closing; a panic
drawing or loading pictures shown, not fatal; every picture fetched and the
tablet let go while a story is open (FR-014, FR-016); the run ending with the
window, the context or the menu.

`internal/ui/shot` checks the pictures `cmd/screenshot` writes: the front
page when no section is named, a section the sources on do not have refused,
both layouts drawn even with every feed down and each photo blurred with its
mark across the middle.

`tests/tabs` lays the real catalogue's section names, with "My feeds" and
without, into the tabs of both layouts, two rows in each: every name fits
whole (FR-002, FR-021). It also lays the real catalogue's sources with "My
feeds" on the sources screen of both layouts: each has a button and its
name fits whole beside the box (FR-025).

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
mark not required, the byte limit back at 2 MiB; in phase 3 a tab tap ignored, Close on the
menu not closing, a turn not redrawing, the lead not tappable, arriving
pictures not drawn, the picture loader's recover removed, a missing
settings file taken as a fault, the tabs measured at half their width, the
summary's foot margin dropped) and the test that covers it was seen to
fail. `tests/structural` was seen to fail with a domain file taking
`time.Now` as a value.

## What the tests never do

They never reach the network, the tablet or the clock: times are fixed in
each test and the user's zone is London's. The infrastructure suites talk
to a server on this machine (the shared `testkit`) and write only to a
temporary folder.

## Golden images

A deliberate change to a page is drawn again with `-update`, then each
image in `internal/ui/paint/testdata` is looked at by eye
before it is kept:

```powershell
go test ./internal/ui/paint/ -update
```

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestAPictureFallsBackToTheNamedSize ./internal/application/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.
