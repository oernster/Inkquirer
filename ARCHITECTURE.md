# Architecture

Status: all four phases built and gate-green: the newspaper's rules
(domain), what it does with them (application); fetching the stories,
their pictures and the edition kept on the tablet (infrastructure); the
section pages in both layouts, the tabs, tap to read, the corner menu and
turning with the tablet (ui); the AppLoad launcher with its build and
deploy (section 5); choosing the sources by publisher (amendment 2). How
the tablet's time zone is kept is in section 6.

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md) (baselined,
version 1, with its amendments) and the approved pages are the
golden images in `internal/ui/paint/testdata`. What was chosen over what
and what it costs, in plain words, is in
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard (forbidden imports; `time.Now` and the like, called or taken as a value) |
| I-3 | No user-specific data in source, tests or docs | the same guard (no user data) |
| I-4 | No Go file over 400 lines; none in the 381 to 399 band | the same guard (line counts) |
| I-5 | A failed feed never empties its section: it keeps its last stories (FR-015) | `internal/domain/domain_test.go` (`TestAFailedFeedKeepsItsLastStories`) |
| I-6 | Code the dashboard already has is shared through `remarkablepro-common`, never copied (C-5) | review; the shared pieces are listed in section 3 |
| I-7 | Every fetch, a feed or a picture, gives up after 20 s (NFR-NET-001) | `internal/application/application_test.go` (`boundedBy`, over every fetch the fakes see) |
| I-8 | A tracking pixel is never fetched | `internal/infrastructure/stories/stories_test.go` (`TestThePictureIsLookedForInTurn`) |
| I-9 | A panic while drawing, refreshing or loading pictures is logged and said on the screen; it never ends the paper | `internal/ui/app/loop_test.go` (`TestAFaultIsShownNotFatal`) |
| I-10 | Every section name of the real catalogue fits its tab whole, in both layouts, with "My feeds" or without | `tests/tabs/tabs_test.go` |
| I-11 | The section pages, the menu, the sources screen, a story page and the fault screen draw exactly as their goldens | `internal/ui/paint/paint_test.go`, through the shared `testkit.Golden` |
| I-12 | The last source on cannot be turned off; a section with no source on has no tab | `internal/domain/sources_test.go`, `internal/ui/app/sources_test.go` |

## 2. Layers

```
internal/domain             the rules: Story and its picture Offers, Choose and
                            Fallback (which size to fetch), Widen (the BBC's
                            larger and NPR's smaller sizes), Credited (the
                            publisher's name),
                            Merge (a section), Arrange (the lead and the
                            stories after it), Credits, Edition (each feed's
                            last stories) and Next, Section, Updated, Stale;
                            the sources (SourceNames, Chosen: the sections
                            from sources on)
internal/application        what the paper does: Refresh (fetch an edition,
                            keep it), Kept (the edition at start), Picture
                            (fetch a picture, falling back), ComposePage (a
                            section page, worded), FrontPage, Sources (the
                            choice loaded, a tap on the sources screen); the
                            StorySource, EditionStore and SettingsStore
                            ports; FetchTimeout
internal/infrastructure/
  stories                   StorySource: each item of a feed as a story, with
                            every size of its picture on offer
  keep                      EditionStore: the edition as one JSON file, its
                            pictures kept beside it; Pictures, the picture
                            source that reads a kept picture before fetching
  settings                  SettingsStore: the user's own feeds and the
                            sources turned off from the settings file; saves
                            only "sourcesOff", keeping the rest
internal/ui/
  layout                    the page's geometry in each layout, from the
                            approved drawings: masthead, tabs (TabCells), the lead,
                            the story slots and the rules; the size table
  paint                     the painter: the section page (Page, Tabs), the
                            fault screen; the menu, the sources screen and
                            the story page are the shared screens' with the
                            paper's labels
  app                       the run loop: draws, refreshes every 30 minutes,
                            loads the pictures, answers taps and turns
  shot                      one section drawn in both layouts for the README
                            and the site, each photo blurred and marked
cmd/inkquirer               the composition root
cmd/screenshot              writes shot's pictures from a live edition
files.go                    the files built in from the repository's root for About
                            and Licence: the manifest, assets/app-icon.png and LICENSE
                            (a package can embed only files at or below its folder;
                            only the composition root imports it)
cmd/genicon                 writes the launcher icon: the logo, scaled
appload/                    the AppLoad manifest: "The Inkquirer" (C-1)
tests/structural            the shared guards over this tree
tests/tabs                  the real catalogue's names against the tabs
```

### 2.1 Where a story's picture comes from

Read in this order, as the catalogue's feeds were measured to give them on
2026-12-21:

1. Media RSS: `media:content` (the Guardian at 140, 460 and 700 px; the
   Independent at one size, unstated) and `media:thumbnail` (the BBC at
   240 px; New Scientist at one size up to 2560 px). Video and sound named
   the same way are passed over.
2. Else the first picture in the item's full HTML (`content:encoded`, where
   NASA and NPR put theirs), then in its description (FR-010): its `src` at
   its stated width and every size its `srcset` offers (NASA offers up to
   fifteen). An image with no alt text, no width and no `srcset` is not a
   picture: NPR begins every item's HTML with a tracking pixel of exactly
   that shape.
3. A BBC picture named at 240, 800, 1024 or 1536 px is then offered at the
   others too, guessed (FR-022), in both of the BBC's address forms
   (`.../standard/240/...` and `.../images/ic/240x135/...`, its height kept
   in proportion); each was measured to answer at every one of those widths.
   An NPR picture, named at its original's size
   (`.../resize/4402x2934!/...`, measured 2570 to 8152 px wide), is offered
   at each of 240, 800, 1024, 1536 and 2048 px narrower than the original,
   never wider, since NPR's server enlarges (FR-024); the named offer takes
   the original's width from its address.

### 2.2 The kept edition

One folder holds `edition.json` (format 1: each feed's address, the time
it was fetched and its stories with their offers) and `pictures/`, each
picture as the publisher sent it, named by the SHA-256 of its address.
The JSON is written whole or not at all (the shared `atomic.Write`); saving
an edition then removes every kept picture it no longer offers, so the
folder holds one edition (3.4). A picture is read from the folder before
the network, so an edition drawn once is drawn again with the network off
(FR-016); one kept file that no longer decodes is fetched again.

Measured on 2026-12-21 over the whole catalogue with each section's lead at
1540 px and six stories after it at 200 px, after amendment 1: every
picture offered was drawn (48), 5.5 MB kept;
drawn again, none was fetched.

### 2.3 The run loop

`app.Run` reads the settings (a broken file is a fault screen that names
it) and keeps the sections of the sources on (FR-028), then draws the kept edition's front page at once (FR-004,
FR-016), then refreshes straight away and every 30 minutes after (FR-014),
waking the tablet when it sleeps and keeping it awake while it fetches.
One goroutine loads pictures: every section's in both layouts, the page on
screen first, then its layout's other sections, then the other layout's. A
picture arrives fitted to its space; the loop redraws when one belongs to
the page on screen. Its channel has room for every page's pictures, so the
loading goes on to the end while a story or the menu is open. Until a picture
comes its space is held blank (FR-011), so a page never waits on the network. A picture that could not be had leaves its
story without one and is tried again at the next refresh; one the edition
no longer shows is let go.

A tap is read against the layout on screen: the menu control (with the
shared 24 px margin), then a tab, then a story's box, which opens the
shared story screen until Back or its timeout (FR-012, FR-013). Refreshes
falling due while a story or the menu is open still happen.

Choose sources shows the shared toggle screen until Back or its timeout
(FR-025). Each tap turns a source on or off and saves it at once (FR-026);
the section on screen stays when it keeps a source, else the front page
shows (FR-004). When the screen closes having turned a source on, a new
edition is fetched straight away (FR-029), since the kept edition holds
only the feeds of sources that were on. Otherwise the pictures are loaded
again for the pages as they now stand: a source turned off can make another
story a section's lead, whose picture was fetched only at a smaller size.

## 3. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/news` | `Feed` (with the catalogue's publisher), `Category`, `Headline`, `NewestFirstBy`, the order a section's stories take; `Told`, which keeps a story from being on a page twice |
| `domain/choice` | which sources are on: the choice as saved, a tap on one, the last one staying (FR-027, FR-031) |
| `domain/freshness` | when the masthead's "Updated" time turns red (FR-016), by the rule the dashboard uses |
| `application/catalogue` | the sections: "My feeds" first, then the catalogue's categories (FR-002, FR-019) |
| `application/stamp` | the masthead's date and its "Updated" line |
| `application/story` | the `Pictures` port and `Local`, the user's time zone |
| `application/logging` | the `Logger` port |
| `infrastructure/feeds` | the RSS parser (`FetchChannel`, `Headline`) and the catalogue |
| `infrastructure/markup` | finding a picture in an item's HTML |
| `infrastructure/picture` | fetching a picture as sent (`Bytes`) and decoding it within the paper's own limits |
| `infrastructure/kept` | the kept pictures: read from the folder before the network, those no longer offered removed |
| `infrastructure/atomic` | writing the edition file whole or not at all |
| `infrastructure/feeds` (`Entry`, `Listed`) | the settings file's `feeds` key, in the dashboard's shape |
| `infrastructure/jsonkey` | saving `sourcesOff` while keeping every other key, as the dashboard saves its feed |
| `infrastructure/article` | a story page's text (FR-012) |
| `infrastructure/awake` | waking the tablet for a refresh, keeping it awake while fetching |
| `infrastructure/qtfb`, `infrastructure/runtime`, `infrastructure/launch` | the screen, the log and the clock; the app's folders |
| `domain/surface`, `domain/text` | the two layouts; cutting text at a word |
| `infrastructure/pngfile`, `ui/atlas/shots` | writing `cmd/screenshot`'s pictures |
| `ui/theme` | the colours, `On` choosing black or white on each |
| `ui/canvas` | drawing, `Fit` cropping a picture to its space, with DejaVu Sans and DejaVu Serif (bold, italic) |
| `ui/screens` | the menu, the toggle screen (`Toggles`, `Session.Toggle`), the story page, About and Licence, whose Back returns to the menu (`Session.MenuWith`, FR-017 amendment 8), the menu control and its tap margin (`MenuHit`) |
| `testkit` | the golden image check and the fake screen |
| `infrastructure/genicon`, `ui/screens` (`IconSize`) | the logo scaled into the launcher icon at AppLoad's size |
| `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | the steps `build.ps1` and `deploy.ps1` (or `build.sh` and `deploy.sh`) run |
| `archtest` | the structural guards |
| `gate.ps1`, `gate.sh` | the gate `test.ps1` (or `test.sh`) runs |

## 4. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Picture sizes | every size on offer, each marked named by the feed or guessed (the BBC's larger widths) | one address per story | the choice (FR-009, FR-022) and the fallback (FR-023) are rules, so they live in the domain where they are tested without a network |
| The BBC's and NPR's sizes | a rule in the domain over each measured address form | the infrastructure rewriting addresses as it reads them | FR-022 and FR-024 are rules with examples, so they are held at 100% like the others |
| Picture limits | 4 MiB and 4000 px a side, the paper's own (NFR-PIC-001, NFR-PIC-002) | the shared standard limits | the byte limit was raised to take New Scientist's pictures, which come at one size only (amendment 1) |
| A publisher's name | named in the shared catalogue ("BBC", "The Guardian"); a feed the user adds is credited by its own title | the feed's own title for every feed | the titles are "BBC News", "UK news \| The Guardian", "NPR Topics: World"; FR-018 credits "BBC" |
| Telling feeds apart | `Feed.Same`, by name and address | comparing whole feeds | the dashboard saves a choice by name and address; with the publisher added, a whole comparison would no longer find it |
| A kept picture | the bytes as sent, read again through the same limits | the decoded picture encoded again | no quality lost; a file grown or damaged on disk is refused like a bad download |
| The lead | the first story with a picture, else the first story | always the newest story | FR-006; a page with no pictures still has a lead, its text taking the picture's space (FR-011) |
| A repeated story (FR-005 amendment 13) | the copy taken first kept | every copy shown | the feeds take turns (FR-005 amendment 7), so the copy kept is the one shown first; a copy already taken does not spend its feed's turn |
| A failed feed | keeps its last stories; a feed no section holds is dropped | the whole edition refused | FR-015; one broken feed must not blank a section |
| Drawing and pictures | the page drawn at once, pictures loaded after on one goroutine, in memory | fetching a page's pictures before drawing it | a slow publisher must not hold the page; the kept files make the second load quick |
| The subtitle | 52 px like all reading text, the masthead's baselines moved up to make room (shared by both layouts) | the approved drawings' 38 px | NFR-LEGIBLE-001 exempts only credits and captions; decided 2026-12-21: 52 px, with the mock-ups brought in line |
| Text placement | measured off the approved drawings (`LeadTop`, `HeadTop`, `SummaryGap`, `Foot`) | baselines derived from the font sizes | the first goldens set the summary against the rule beneath it; the mock-ups leave 20 px |
| The real catalogue in UI tests | a sample catalogue in the painter's tests; the real names checked from `tests/tabs` | importing the catalogue into the UI's tests | the UI never reads an adapter (I-1), tests included |

## 5. Phases

1. The rules and what the paper does with them.
2. Fetching: the stories with their pictures from each feed, the BBC's
   larger sizes and the edition kept on the tablet.
3. The pages: the section pages in both layouts, the tabs, tap to read, the
   corner menu and turning with the tablet.
4. On the tablet: the AppLoad launcher, deploying and the check by hand.

## 6. The time zone

- The dates and times follow the tablet's own zone, read by Go from
  `/etc/localtime` (xochitl runs with no `TZ`). Decision
  (2026-12-21): the tablet's zone is set rather than a setting added.
  Measured that day: the zone was UTC by default; once set, a Go program
  on the tablet read 1 July noon UTC as 13:00 BST. `/etc` on the Paper Pro
  is an overlay held in memory, so the zone is lost at reboot until a
  xovi pre-start script sets it again (DEVELOPMENT.md, "The time zone");
  with the shared module's autostart that happens by itself.

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
