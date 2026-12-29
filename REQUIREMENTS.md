# Inkquirer: Requirements

## 1. Introduction

### 1.1 Purpose

A newspaper for the reMarkable Paper Pro: stories from several RSS feeds laid
out as a printed front page, a page per section, with pictures in colour and
the full text of any story a tap away. The dashboard (InkBoard)
shows a few headlines among the weather; this reads like a paper.

### 1.2 Intended audience

The tablet's user (the only one) and whoever builds and maintains the
application.

### 1.3 Scope

In scope: section pages built from the news feeds in section 3.3, pictures
those feeds name, the full text of a story, shown by an application launched
from the tablet's own interface.

Out of scope (decided, not deferred):

- Weather, air quality, warnings and the battery: the dashboard's job.
- Searching for stories or feeds by typing; any online feed directory.
- Feeds beyond the dashboard's catalogue plus the user's own list (FR-019).
- Choosing feed by feed within a section: sources are chosen by publisher
  (FR-025, decided 2026-12-21).
- Choosing the layout or the picture's angle by hand: both follow the way the
  tablet is held (FR-020, FR-021), as the dashboard's do.
- Keeping past editions: only the latest edition is kept.
- Comments, sharing, bookmarks or anything sent back to a publisher.
- Any change to the reMarkable root partition made by this application.
- Writing, syncing or reading the user's notebooks.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Section | One of the dashboard catalogue's categories (Top stories, UK, World, Technology, Science, Environment, Sport, Business), plus "My feeds" when the user lists any |
| Section page | The page showing one section's stories |
| Lead story | The first story on a section page, drawn largest with its picture |
| Edition | One fetch of every section's feeds and their pictures, kept until the next |
| Picture | An image a feed names for a story, by a media element or an image in its description |
| Story page | The full text of one story, page by page, as the dashboard shows it |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- InkBoard: REQUIREMENTS.md (FR-034 to FR-042) and its feed
  catalogue, whose measurements this document reuses
- The RSS 2.0 specification and the Media RSS extension (`media:content`,
  `media:thumbnail`)
- The layout supplied on 2026-12-21: a newspaper front page on an
  e-reader, with a masthead, a row of section tabs, a lead story with a large
  photograph and further stories in columns beside it
- The approved screens, one per layout: the golden images in `internal/ui/paint/testdata`

## 2. Overall description

### 2.1 Product perspective

A second AppLoad application beside the dashboard, launched on its own. It
shares code with the dashboard through one shared Go module (C-5) rather
than copying it.

### 2.2 User classes

One: the user, who reads the paper and edits the settings file over SSH.

### 2.3 Operating environment

The same tablet and host as the dashboard, measured there on 2026-12-21:
aarch64, xovi with AppLoad 0.6.0, a qtfb surface in RGB565, taps in surface
pixels, Wi-Fi, SSH by key. With `supportsRotation` in its manifest, AppLoad
reports a rotation code on connecting and on every turn and turns the surface
by it; the dashboard keeps one 1620 × 2160 surface and turns each frame
against the code, which was confirmed to fill the screen upright every
way round (dashboard FR-030, FR-043, 2026-12-21).

Measured on 2026-12-21 for this document, with the user agent the app sends
(`Go-http-client/1.1`):

| Feed | Pictures | Form | Sizes offered |
|---|---|---|---|
| BBC (all six catalogue feeds) | every item | `media:thumbnail` | 240 px wide only, in two address forms (amendment 1) |
| The Guardian (all six) | every item | `media:content` | 140, 460 and 700 px wide |
| The Independent UK | every item | `media:content` | one size, about 120 KB |
| New Scientist | every item | `media:thumbnail` | one size, 1800 to 2560 px wide, up to 2.3 MB (amendment 1) |
| NASA | every item | the first image in the item's full HTML (`content:encoded`; amendment 1) | up to fifteen sizes in its `srcset`, 28 to 5472 px wide |
| NPR World, NPR Business | about six items in ten (amendment 1) | an image in the item's full HTML, beside a tracking pixel | one size, 2570 to 8152 px wide, WebP |

Every picture fetched but NPR's was JPEG. The Guardian refused PowerShell's default user
agent with HTTP 403 and served Go's; the reason is not known.

The BBC's feed pictures can be had larger by changing the width in their
address (`.../standard/240/...` to `.../standard/1536/...`), a form the BBC
does not document. Measured on 2026-12-21 over the first five BBC News
stories: widths 800, 1024 and 1536 all answered with a JPEG, the file
growing with the width asked (86 to 186 KB at 1536); the first story's
picture decoded at 240 × 135 and at 1536 × 864. At the landscape lead's
width of 1240 px the 240 px picture is visibly blurred and the 1536 px one
sharp (compared side by side on the tablet, 2026-12-21). Some BBC items
name their picture in a second form, `.../images/ic/240x135/...`; it was
measured to answer at 800 × 450, 1024 × 576 and 1536 × 864.

Measured again for amendment 1, on 2026-12-21. NPR's items put a picture,
when they have one, in their full HTML; every item's HTML also holds a
tracking pixel, an image with an address and nothing else. NPR's picture
addresses name the original's size (`.../resize/2570x1713!/...`, 13 seen,
2570 to 8152 px wide); its server answered at 240, 800, 1024, 1536 and
2048 px when the segment named that width alone (17 to 122 KB); it
enlarged a picture asked for wider than its original. New Scientist's
pictures come at one size whatever width is asked for; the largest seen was
2,315,724 bytes at 2520 × 1678.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi, as the dashboard
  does. Its AppLoad launcher is named "The Inkquirer" to match the masthead;
  its folder on the tablet is `/home/root/xovi/exthome/appload/inkquirer`
  (decided 2026-12-21).
- C-2: All application files live under `/home`.
- C-3: No API keys; every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the dashboard already has (the feed reader, the article reader,
  the qtfb screen with its rotation, the text drawing, the corner menu, the story page) is
  shared through one Go module, never copied (house DRY rule). It lives in
  the `reMarkablePro-common` repository, a sibling folder of both
  apps (settled 2026-12-21). Each app reaches it through a `replace`
  directive pointing at that sibling, so a build needs both clones side by
  side; the module path names no account. The dashboard moves to it in the
  same piece of work.
- C-6: Clean architecture as in the dashboard: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100%
  coverage.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The feeds keep naming pictures in the forms measured in 2.3; the BBC keeps answering the larger widths (FR-022; FR-023 covers it stopping) | Maintainer | Checked by hand before each release |
| A-2 | Publishers accept a personal reader fetching their feeds, pages and pictures every refresh, as the dashboard already does | Maintainer | Before release |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't.

### 3.1 Functional requirements

**FR-001 Masthead** (Must; the name and subtitle decided 2026-12-21)
The newspaper shall show a masthead across the top of every section page
holding the paper's name, "The Inkquirer", its subtitle beneath the name,
"An independent perspective", today's date and the time the edition was
fetched.
Acceptance: an edition fetched at 07:15 on Monday 21 December 2026 shows
"The Inkquirer", "An independent perspective", "Monday 21 December 2026"
and "Updated 07:15" in the masthead.

Amendment 1 (2026-12-21): the masthead shall carry
the app's logo at its top left, on the page's margin, as tall as the name
and subtitle as drawn (from the top of the name's letters to the foot of
the subtitle's descenders), the logo trimmed to its solid part so its
transparent margin does not make it look smaller than the text.
Acceptance: in both layouts the logo's top and foot match the text's ink
within a pixel and clear the rule beneath the masthead.

**FR-002 Section tabs** (Must)
The newspaper shall show one tab per section beneath the masthead, the
section on screen marked.
Acceptance: with no feeds of the user's, eight tabs read Top stories, UK,
World, Technology, Science, Environment, Sport and Business; Top stories is
marked at start (amendment 5).

**FR-003 Changing section** (Must)
When the user taps a section tab, the newspaper shall show that section's
page.
Acceptance: a tap on Science shows the Science page with its tab marked.

**FR-004 Front page** (Must; decided 2026-12-21; amended by
amendment 2)
When the newspaper starts, it shall show the first of the catalogue's
sections that has a tab (FR-028), else My feeds.
Acceptance: starting the app shows the Top stories page, with or without
My feeds; with BBC, The Guardian, The Independent and NPR turned off it shows
the UK page, Top stories having no tab; with only My feeds on it shows My feeds.

**FR-005 Section stories** (Must)
The newspaper shall fill a section page from every feed of that section,
newest first, a story whose link has already appeared on the page counted
once.
Acceptance: given Science feeds holding stories published at 09:00, 08:00
and 07:00 across two feeds, the page lists them in that order; the same link
in both feeds appears once.
Amendment 7: the feeds take turns rather than one list newest first. Each
feed's stories go newest first; the feeds go in the order of their newest
story; each turn takes every feed's next story not already taken.
Acceptance: given a feed with stories at 10:00, 09:00 and 08:00 and another
at 02:00 and 01:00, the page lists 10:00, 02:00, 09:00, 01:00, 08:00.
Amendment 13: a story counts as already on the page when it has the link or
the description of one there; so it does when it has the title of one
published less than 12 hours from it. Capitals and spacing are ignored.
Acceptance: two stories with different links and titles but one description
appear once; two episodes of a programme, one title a week apart, both appear.

**FR-006 Lead story** (Must)
The newspaper shall draw the first story with a picture as the lead story:
its picture large, its headline largest on the page and its summary beneath.
Acceptance: on a page whose newest story has no picture and whose second has
one, the second is the lead and the first follows in the columns.

**FR-007 Further stories** (Must)
The newspaper shall draw the stories after the lead in columns beside and
beneath it, each with its headline and as much of its summary as fits: five
in landscape (two under the lead, three in the right-hand column; amendment
5) and four in portrait (two columns of two).
Acceptance: a section with 30 stories shows the lead plus five in landscape
and the lead plus four in portrait, none cut through the middle of a line.

**FR-008 Pictures in the columns** (Should)
Where a further story has a picture and its column has room, the newspaper
shall draw the picture small beside or above its headline.
Acceptance: inspection of the golden image of a section page whose stories
all have pictures.

**FR-009 Picture choice** (Must)
When a feed offers a story's picture in several sizes, the newspaper shall
fetch the smallest at least as wide as the space it fills, else the largest.
Acceptance: a Guardian story offering 140, 460 and 700 px drawn 600 px wide
fetches the 700 px picture; drawn 300 px wide, the 460 px one.

**FR-022 Larger BBC pictures** (Must; decided 2026-12-21,
formerly OQ-6)
When a story's picture is a BBC picture whose address names a width, in
either of its two forms (2.3), the newspaper shall ask for it at the
smallest width at least as wide as the space it fills, among 240, 800, 1024
and 1536, else at 1536.
Acceptance: a BBC picture named at 240 px and drawn 1240 px wide as the lead
is fetched at 1536 px; drawn 200 px wide in a column, at 240 px.

**FR-024 Smaller NPR pictures** (Must; added by amendment 1)
When a story's picture is an NPR picture whose address names its size, the
newspaper shall also offer it at each of 240, 800, 1024, 1536 and 2048 px
narrower than the size named, then choose among them as FR-009 says.
Acceptance: an NPR picture named at 4402 px and drawn 1540 px wide as the
lead is fetched at 2048 px; drawn 200 px wide in a column, at 240 px; a
picture named at 1200 px is never asked for at 1536 or 2048.

**FR-023 Guessed size refused** (Must; the failure path of FR-022, also of
FR-024 by amendment 1)
If a picture asked for at a size the feed did not name cannot be fetched or
decoded, then the newspaper shall fetch the picture at the size the feed
named, else draw the story as FR-011 says.
Acceptance: with the 1536 px address answering HTTP 404, the lead is drawn
with the 240 px picture and the failure is logged.

**FR-010 Picture in the item's HTML** (Should; amended by amendment 1,
formerly "Picture in the description")
Where a story names no media picture but its full HTML or its description
holds a picture, the newspaper shall use the first picture, looking in the
full HTML first; an image with no alt text, no width and no list of sizes
is not a picture.
Acceptance: a NASA item whose full HTML holds images is drawn with the
first; an NPR item whose only image is its tracking pixel is drawn as text
only and the pixel is never fetched.

**FR-011 No picture** (Must)
If a story has no picture (none named, none fetched, none decoded), then the
newspaper shall draw the story without one, its text taking the space.
Acceptance: an NPR story naming no picture is drawn as text only; a picture answering HTTP 404
leaves its story drawn as text only and the failure logged.

**FR-012 Tap to read** (Must)
When the user taps a story's headline, summary or picture, the newspaper
shall show its story page as the dashboard does (dashboard FR-034 to FR-038:
the full text a page at a time, Next, Previous, the summary with a reason
when the text cannot be read).
Acceptance: a tap on the lead story's picture opens its story page.

**FR-013 Back to the paper** (Must)
When the user taps "Back to the paper" on a story page, the newspaper shall
show the section page the story was opened from, unchanged.
Acceptance: from a Sport story, Back shows the Sport page with Sport marked.

**FR-014 Refresh** (Must; interval decided 2026-12-21)
The newspaper shall fetch a new edition at start and then every 30 minutes,
drawing it once every section is fetched. The tablet sleeps within seconds of
the last touch, which stops the newspaper; so it is woken for each edition that
falls due and kept awake while an edition, a picture or a story is fetched
(Decision, 2026-12-22).
Acceptance: a run of two hours fetches four editions after the first.

**FR-015 Failed feed** (Must)
If a feed cannot be fetched, then the newspaper shall keep that feed's
stories from the previous edition and log the failure.
Acceptance: with one Science feed answering HTTP 500, the Science page still
shows that feed's previous stories.

**FR-016 Cached edition** (Must)
When the newspaper starts, it shall draw the last edition kept on the tablet,
pictures included, before the first fetch completes.
Acceptance: started with the network off, the newspaper shows the previous
edition with its "Updated" time in red.

**FR-017 Corner menu** (Must; amended 2026-12-21: "Turn the screen" removed,
since a half turn by hand on top of AppLoad's own turn reads upside down;
amended by amendment 2: "Choose sources" added)
The newspaper shall offer the dashboard's corner menu: Choose sources, Close
the newspaper, Back.
Acceptance: Close the newspaper ends the app and returns to the tablet's
interface; Back shows the page as it was, as does a minute with no choice;
Choose sources shows the sources screen (FR-025).
Amendment 8: the menu shall offer About and Licence between Choose sources
and Close the newspaper. About shall show the app's name, its logo
(`assets/app-icon.png`), "by Oliver Ernster", "© Oliver Ernster 2026" and
the open source projects the build ships, with Back. Licence shall show the
licence the app is released under, page by page, with its web address.
Acceptance: About shows "The Inkquirer" above the logo; Licence opens on page
1 of the GNU General Public License, version 3; Back on either shows the menu
again; a minute with no tap on About (ten minutes on Licence, as on a story
page) shows the page as it was.
Amendment 14: the menu shall open as a panel over the lower right corner of the
page showing, the rest of which stays in sight, with Back at its top and Close at
its foot.
Acceptance: the page shows round the menu in both layouts, also once the tablet
is turned with it open.
Amendment 11: About shall show the paper's subtitle, "An independent
perspective", under its name, as the masthead does (FR-001).
Acceptance: About shows "The Inkquirer" with "An independent perspective"
under it, above the logo, in both layouts.

**FR-018 Credits** (Must)
Each section page shall name the publishers whose stories it shows.
Acceptance: a page drawn from BBC and New Scientist stories credits
"Stories: BBC, New Scientist. Pictures belong to their publishers."

**FR-019 Own feeds** (Should)
Where the settings file lists feeds of the user's (as the dashboard's
`feeds` key), the newspaper shall add a "My feeds" section, first among the
tabs.
Acceptance: a settings file listing two feeds shows nine tabs, My feeds
first.

**FR-025 Sources screen** (Must; added by amendment 2)
When the user chooses "Choose sources" in the menu, the newspaper shall
list every publisher in the catalogue, in the order the catalogue first
names them, then "My feeds" where the user lists feeds (FR-019), each
marked as chosen or not, followed by Back.
Acceptance: with nothing turned off and no feeds of the user's, the screen
lists the catalogue's eleven publishers, BBC first, all marked chosen, then
Back.

**FR-026 Turning a source on or off** (Must; added by amendment 2)
When the user taps a source on the sources screen, the newspaper shall
turn it off if it was chosen, else on, save the choice in the settings file
and show the screen again with the mark changed.
Acceptance: a tap on The Guardian shows it unmarked; after a restart it is
still unmarked and no section shows a Guardian story.

**FR-027 Last source kept** (Must; the failure path of FR-026)
If the user taps the only source still chosen, then the newspaper shall
leave it chosen and say on the screen "At least one source stays on."
Acceptance: with only NASA chosen, a tap on NASA leaves it marked and shows
the line.

**FR-028 Sections from chosen sources** (Must; added by amendment 2)
The newspaper shall fill each section from the feeds of chosen sources only
(narrowing FR-005) and give a tab only to a section with at least one such
feed.
Acceptance: with The Guardian off, World draws on BBC, NPR and The
Independent, Sport on BBC and The Independent; with BBC and The Guardian
off, Top stories draws on The Independent and NPR, UK on The Independent, The i
Paper, Metro, The Mirror and The Standard. With every source but NASA off, only Science has a tab.

**FR-029 Fetching a source turned on** (Must; added by amendment 2)
The newspaper shall fetch only the feeds of chosen sources; when the user
turns a source on, it shall fetch a new edition at once (FR-014).
Acceptance: with NPR off, no NPR address is fetched; turning NPR on fetches
a new edition, after which World and Business show NPR stories.

**FR-030 Choice not saved** (Must; the failure path of FR-026)
If the settings file cannot be written, then the newspaper shall keep the
choice until it closes, say on the sources screen that it was not saved
and log the reason.
Acceptance: with the settings folder read-only, a tap on NPR unmarks it,
the screen says the choice was not saved and the log names the file.

**FR-032 Story publisher** (Must; added by amendment 6)
The newspaper shall name each story's publisher on the rule above it, the
lead's above its picture, at the credits' size.
Acceptance: inspection of the section page goldens: every story with a
publisher shows its name in bold on the rule above it, the rule broken
around it; no story loses a line.

**FR-031 Unusable saved choice** (Must; added by amendment 2)
If the settings file turns off every source, then the newspaper shall
treat every source as chosen and log that it did; a source the catalogue
no longer holds is ignored.
Acceptance: a file turning off all eleven publishers shows all eight sections
and logs it; a file turning off "Example Times" changes nothing.

**FR-020 Layout follows the tablet** (Must; added 2026-12-21)
When AppLoad reports a rotation, the newspaper shall draw whatever is showing
(a section page, a story page or the menu) again in the landscape layout for
codes 1 and 2 and in the portrait layout for codes 0 and 3, as the dashboard
does (dashboard FR-030, FR-043). Taps from then on are read against that
layout; a story page keeps its page, else shows its last.
Acceptance: a test per screen turning a fake screen and then tapping a
control of the new layout; on the tablet, each screen fills the screen
upright held each of the four ways.

**FR-021 Portrait section page** (Must; added 2026-12-21, its
mock-up approved the same day)
While the layout is portrait, the newspaper shall lay out a section page for
a surface 1620 wide by 2160 high: the masthead, the section tabs in two rows
(each tab sized to its name in its row; amendment 5), the lead story with its picture across the full width, then the
further stories in two columns.
Acceptance: inspection of the portrait golden image against
the portrait drawing; nothing overlapping and
nothing outside the surface. The tabs take two rows because the seven labels
measure 1556 px in DejaVu Sans Bold at 52 px, more than the 1540 px between
the margins.

### 3.2 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-LEGIBLE-001 | No text on a section page smaller than the dashboard's 52 px reading size, credits, publisher labels (FR-032) and picture captions aside | The painter's size table and a test over it |
| NFR-PIC-001 | No picture download over 4 MiB is read; it is treated as missing (FR-011). Raised from 2 MiB by amendment 1 | A test with an oversize body |
| NFR-PIC-002 | No picture is decoded whose header states more than 4000 × 4000 pixels | A test with a forged header |
| NFR-STORE-001 | Retired by amendment 12 | |
| NFR-NET-001 | Each fetch, feed or picture, gives up after 20 s | A test against a server that never answers |
| NFR-LOG-001 | The log is capped as the dashboard's is | The shared runtime's test |

The limits in NFR-PIC-001 and NFR-PIC-002 are sized from
the measurements in 2.3; NFR-PIC-001 was raised to take New
Scientist's largest picture seen, 2.3 MB (amendment 1). A whole edition
measured 3.3 MB on 2026-12-21.

### 3.3 External interfaces

- The dashboard's feed catalogue: 33 RSS feeds in eight categories, each
  measured on 2026-12-21 to give headlines with links and readable article
  text.
- The publishers' article pages, read as the dashboard reads them.
- The publishers' picture servers, JPEG as measured but for NPR's WebP.
- AppLoad's qtfb protocol, as the dashboard uses it.

### 3.4 Data requirements

- The settings file holds the user's own feeds and the sources turned off
  (FR-026), by name; no rotation (FR-020) and no location. The refresh
  interval is fixed at 30 minutes (FR-014). Sources are stored as turned
  off rather than chosen, so a publisher added to the catalogue later
  starts chosen. The newspaper writes only its own key, keeping the rest of
  the file, as the dashboard does when the user picks a feed (C-5).
- The kept edition holds, per feed, its stories and the time fetched, plus
  each picture used; it is replaced whole by the next edition.

## 4. Other requirements

### 4.1 Legal

Stories, pictures and article text belong to their publishers. The app shows
them on one person's tablet for that person's reading, names each publisher
(FR-018) and keeps only the latest edition. The repository holds no copied
story, picture or article: tests use sample text and generated pictures.

### 4.2 Localisation

English only; dates in the tablet's configured time zone, 24-hour times.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a publisher
changing its feed or picture form (A-1), which shows as text-only stories
rather than a failure.

## Appendix B: Open questions

Settled on 2026-12-21 and written into the requirements: the
front page is Top stories (FR-004); the refresh is every 30 minutes
(FR-014); the shared module is the `reMarkablePro-common` repository (C-5);
the newspaper turns with the tablet (FR-020); the portrait section page is
the portrait drawing (FR-021); the landscape section page is
the landscape drawing, its tabs in two rows and three stories in its right-hand
column since amendment 5; a page holds five further stories in landscape and
four in portrait (FR-007, formerly OQ-3); the paper
is called "The Inkquirer" (FR-001, formerly OQ-1); BBC pictures are asked
for at the width they fill, falling back to the width the feed names
(FR-022, FR-023, formerly OQ-6); New Scientist's pictures are taken up
to 4 MiB and NPR's are asked for at the size they fill (amendment 1).

Open: none.

- OQ-7 (raised by amendment 2) is closed by amendment 3: front-page feeds
  of other publishers joined the catalogue, each measured first.

## Appendix C: Traceability

Each requirement against what verifies it: the test that fails when it
breaks; for a measure no test can take, the method in its own row.
Tests named "common" live in the `reMarkablePro-common` module.

| ID | Verified by |
|---|---|
| FR-001 | `TestASectionPageIsWorded` (`internal/application/application_test.go`); `TestAFailedFeedKeepsItsLastStories` (`internal/domain/domain_test.go`) |
| FR-002 | `TestASectionPageIsWorded` (`internal/application/application_test.go`); `TestTabsAreSizedToTheirNamesInEachRow` (`internal/ui/layout/layout_test.go`); `TestEveryTabNameFitsItsCell` (`tests/tabs/tabs_test.go`) |
| FR-003 | `TestATabShowsItsSection` (`internal/ui/app/loop_test.go`) |
| FR-004 | `TestThePaperOpensOnTopStories` (`internal/application/application_test.go`); `TestThePaperOpensOnTheKeptEditionThenRefreshes` (`internal/ui/app/loop_test.go`); `TestTheSavedChoiceIsTheOneThePaperStartsWith` (`internal/ui/app/sources_test.go`) |
| FR-005 | `TestASectionIsNewestFirstWithEachLinkOnce` (`internal/domain/domain_test.go`); `TestFeedsTakeTurns` (`internal/domain/domain_test.go`); `TestAStoryToldTwiceIsOnThePageOnce` (`internal/domain/domain_test.go`); `TestWhatCountsAsARepeat` (common `domain/news/repeats_test.go`) |
| FR-006 | `TestASectionPageIsWorded` (`internal/application/application_test.go`); `TestTheFirstStoryWithAPictureLeads` (`internal/domain/domain_test.go`) |
| FR-007 | `TestAPageHoldsTheLeadAndAsManyMoreAsFit` (`internal/domain/domain_test.go`); `TestEachLayoutHoldsTheStoriesItsMockUpDraws` (`internal/ui/layout/layout_test.go`) |
| FR-008 | `TestEachLayoutHoldsTheStoriesItsMockUpDraws` (`internal/ui/layout/layout_test.go`) |
| FR-009 | `TestThePictureIsTheSmallestThatFills` (`internal/domain/domain_test.go`); `ui/app`: `TestANewLeadGetsItsPictureWhenASourceTurnsOff` |
| FR-022 | `TestAPictureFallsBackToTheNamedSize` (`internal/application/application_test.go`); `TestThePictureIsTheSmallestThatFills` (`internal/domain/domain_test.go`); `TestABBCPictureIsOfferedAtItsLargerWidths` (`internal/domain/domain_test.go`) |
| FR-024 | `TestAnNPRPictureIsOfferedAtSmallerWidths` (`internal/domain/domain_test.go`) |
| FR-023 | `TestAPictureFallsBackToTheNamedSize` (`internal/application/application_test.go`); `TestAFailedGuessFallsBackToTheNamedSize` (`internal/domain/domain_test.go`) |
| FR-010 | `TestThePictureIsLookedForInTurn` (`internal/infrastructure/stories/stories_test.go`) |
| FR-011 | `TestAPageHoldsTheLeadAndAsManyMoreAsFit` (`internal/domain/domain_test.go`); `TestAPictureThatCannotBeHadOrKept` (`internal/infrastructure/keep/keep_test.go`); `TestPicturesArriveAfterThePage` (`internal/ui/app/loop_test.go`); `TestANewLeadGetsItsPictureWhenASourceTurnsOff` (`internal/ui/app/sources_test.go`) |
| FR-012 | `TestTappingAStoryOpensItAndBackReturns` (`internal/ui/app/loop_test.go`); `TestAFurtherStoryOpensFromItsSlot` (`internal/ui/app/loop_test.go`); `TestTheMenuStoryAndFaultMatchTheirGoldens` (`internal/ui/paint/paint_test.go`) |
| FR-013 | `TestTappingAStoryOpensItAndBackReturns` (`internal/ui/app/loop_test.go`) |
| FR-014 | `TestTheTabletIsHeldAwakeWhileFetching` (`internal/ui/app/awake_test.go`); `TestAWaitWakesTheTablet` (common `infrastructure/awake/awake_test.go`); `TestRefreshFetchesEachFeedOnceAndKeepsFailedFeeds` (`internal/application/application_test.go`); `TestThePaperOpensOnTheKeptEditionThenRefreshes` (`internal/ui/app/loop_test.go`) |
| FR-015 | `TestRefreshFetchesEachFeedOnceAndKeepsFailedFeeds` (`internal/application/application_test.go`); `TestAFailedFeedKeepsItsLastStories` (`internal/domain/domain_test.go`) |
| FR-016 | `TestTheKeptEditionIsReadAtStart` (`internal/application/application_test.go`); `TestAnOldSectionIsMarkedStale` (`internal/application/application_test.go`); `TestAFailedFeedKeepsItsLastStories` (`internal/domain/domain_test.go`); `TestTheKeptEditionIsTheOneSaved` (`internal/infrastructure/keep/keep_test.go`); `TestPicturesAreKeptWhileTheEditionOffersThem` (`internal/infrastructure/keep/keep_test.go`); `TestThePaperOpensOnTheKeptEditionThenRefreshes` (`internal/ui/app/loop_test.go`); `TestPicturesArriveAfterThePage` (`internal/ui/app/loop_test.go`) |
| FR-017 | `TestTheMenuGoesBackOrClosesThePaper` (`internal/ui/app/loop_test.go`); `TestTheMenuShowsAboutAndLicence` (`internal/ui/app/loop_test.go`); `TestTheMenuStoryAndFaultMatchTheirGoldens` (`internal/ui/paint/paint_test.go`); `TestEveryMenuLabelFitsItsButton` (`internal/ui/paint/paint_test.go`) |
| FR-018 | `TestASectionPageIsWorded` (`internal/application/application_test.go`); `TestCreditsNameEachPublisherOnce` (`internal/domain/domain_test.go`); `TestACatalogueFeedIsCreditedByItsPublishersName` (`internal/domain/domain_test.go`); `TestASectionPageMatchesItsGolden` (`internal/ui/paint/paint_test.go`) |
| FR-019 | `TestThePaperOpensOnTopStories` (`internal/application/application_test.go`); `TestTheSourcesComeFromTheCatalogueAndTheUsersFeeds` (`internal/application/sources_test.go`); `TestTheUsersFeedsAreRead` (`internal/infrastructure/settings/settings_test.go`); `TestEveryTabNameFitsItsCell` (`tests/tabs/tabs_test.go`) |
| FR-025 | `TestTheSourcesComeFromTheCatalogueAndTheUsersFeeds` (`internal/application/sources_test.go`); `TestTheSourcesAreListedInTheOrderFirstNamed` (`internal/domain/sources_test.go`); `TestTheSourcesScreenMatchesItsGoldens` (`internal/ui/paint/paint_test.go`); `TestEverySourceNameFitsItsButton` (`tests/tabs/tabs_test.go`); `TestSourcesAreTurnedOffAndOnFromTheMenu` (`internal/ui/app/sources_test.go`) |
| FR-026 | `TestATapTurnsASourceOffThenOnAndSavesIt` (`internal/application/sources_test.go`); `TestANameTurnsOffAndOnButTheLastStaysOn` (common `domain/choice/choice_test.go`); `TestTheSourcesTurnedOffAreSavedAndReadBack` (`internal/infrastructure/settings/settings_test.go`); `TestTheSavedChoiceIsTheOneThePaperStartsWith` (`internal/ui/app/sources_test.go`); `TestSourcesAreTurnedOffAndOnFromTheMenu` (`internal/ui/app/sources_test.go`) |
| FR-027 | `TestTheLastSourceStaysOn` (`internal/application/sources_test.go`); `TestANameTurnsOffAndOnButTheLastStaysOn` (common `domain/choice/choice_test.go`); `TestTheSourcesScreenMatchesItsGoldens` (`internal/ui/paint/paint_test.go`); `TestSourcesAreTurnedOffAndOnFromTheMenu` (`internal/ui/app/sources_test.go`) |
| FR-028 | `TestATapTurnsASourceOffThenOnAndSavesIt` (`internal/application/sources_test.go`); `TestSectionsHoldOnlyTheSourcesOn` (`internal/domain/sources_test.go`); `TestANewLeadGetsItsPictureWhenASourceTurnsOff` (`internal/ui/app/sources_test.go`); `TestSourcesAreTurnedOffAndOnFromTheMenu` (`internal/ui/app/sources_test.go`) |
| FR-029 | `TestATapTurnsASourceOffThenOnAndSavesIt` (`internal/application/sources_test.go`); `TestSourcesAreTurnedOffAndOnFromTheMenu` (`internal/ui/app/sources_test.go`) |
| FR-030 | `TestAChoiceThatCannotBeSavedIsKeptAndSaid` (`internal/application/sources_test.go`) |
| FR-032 | `TestASectionPageMatchesItsGolden` (`internal/ui/paint/paint_test.go`) |
| FR-031 | `TestTheSourcesComeFromTheCatalogueAndTheUsersFeeds` (`internal/application/sources_test.go`); `TestASavedChoiceThatCannotBeUsedIsDropped` (common `domain/choice/choice_test.go`); `TestTheSavedChoiceIsTheOneThePaperStartsWith` (`internal/ui/app/sources_test.go`) |
| FR-020 | `TestATurnRedrawsAndTapsFollowTheNewLayout` (`internal/ui/app/loop_test.go`) |
| FR-021 | `TestEveryPlaceFitsThePageWithoutOverlapping` (`internal/ui/layout/layout_test.go`); `TestASectionPageMatchesItsGolden` (`internal/ui/paint/paint_test.go`); `TestEveryTabNameFitsItsCell` (`tests/tabs/tabs_test.go`) |
| NFR-LEGIBLE-001 | `TestNoReadingTextIsSmallerThanTheReadingSize` (`internal/ui/layout/layout_test.go`) |
| NFR-PIC-001 | `TestAPictureThatCannotBeHadOrKept` (`internal/infrastructure/keep/keep_test.go`) |
| NFR-PIC-002 | `TestAnAppsOwnLimitsHold` (common `infrastructure/picture/picture_test.go`) |
| NFR-STORE-001 | Retired. |
| NFR-NET-001 | `TestRefreshFetchesEachFeedOnceAndKeepsFailedFeeds` (`internal/application/application_test.go`); `TestAPictureFallsBackToTheNamedSize` (`internal/application/application_test.go`) |
| NFR-LOG-001 | `TestLogRotatesAnOversizedFile` (common `infrastructure/runtime/runtime_test.go`) |

## Appendix D: Amendments

**Amendment 1** (2026-12-21). Reason:
fetching every catalogue feed with the phase 2 code found the picture forms
in 2.3 had changed or been misread; two limits left pictures undrawn.

- 2.3: the BBC's second address form, New Scientist's sizes, NASA's
  pictures in the full HTML and NPR's pictures with their tracking pixel,
  each as measured.
- FR-010: the full HTML is looked in before the description; a tracking
  pixel is not a picture.
- FR-022: both BBC address forms.
- FR-024 added: NPR's pictures asked for at the size they fill, never wider
  than the original, since its originals reach 8152 px and its server
  enlarges.
- FR-023: covers every guessed size, the BBC's and NPR's.
- NFR-PIC-001: 2 MiB to 4 MiB, so New Scientist's pictures are drawn.

**Amendment 2** (2026-12-21). Reason: a request to
choose the paper's sources from the menu, since the paper opens on a page
drawn from the BBC alone.

- FR-017: "Choose sources" added to the corner menu.
- FR-025 to FR-031 added: the sources screen, turning a source on or off,
  the last source kept, sections drawn from chosen sources only, fetching a
  source turned on, a choice that cannot be saved and a saved choice that
  cannot be used.
- FR-004: the paper opens on the first catalogue section with a tab.
- 1.3: choosing feed by feed is out of scope.
- 3.4: the settings file holds the sources turned off, written by the app.
- OQ-7 raised: front-page feeds beyond the BBC's.

### Amendment 3: more feeds (approved 2026-12-21)

Reason: with BBC and The Guardian off, Top stories had no feed and Sport
and Technology none either (OQ-7). Thirty-five candidate feeds were
measured through the paper's own story, picture and article readers; eight
from publishers already in the catalogue passed and were added: the front
pages of The Guardian, The Independent and NPR to Top stories; The
Independent to World, Technology, Sport and Business; NPR to Technology.
New publishers that passed (iNews, Metro, the Mirror, the Evening
Standard, Wired) wait, since the sources screen shows eight choices and
the catalogue's six publishers with My feeds take seven.

- FR-028: acceptance restated for the wider catalogue.
- OQ-7 closed.

### Amendment 4: new publishers (2026-12-21)

Reason: a request for every new feed measured under amendment 3 to
join the paper. Five publishers were added: The i Paper, Metro, The Mirror
and The Standard to UK; Wired to Technology. That makes eleven publishers,
twelve sources with My feeds, more than the eight one list screen held.

- FR-025: the sources screen shows up to 15 sources. Past eight, its
  buttons sit three to a row in landscape and two in portrait, shorter,
  with labels at the 52 px reading size; up to eight it is as before.
  Acceptance: the catalogue's eleven publishers with My feeds each have a
  button, named whole, in both layouts, with Back and the note inside the
  frame.
- A story page leaves out a paragraph whose words are all links, such as
  The Standard's "News | UK" above its headline (measured 2026-12-21); no
  paragraph of the other sites measured that day was lost by it.

### Amendment 5: an Environment section (chosen 2026-12-21)

Reason: the Science page led with a flood in Ecuador. Its BBC feed,
"science_and_environment", measured that day as mostly disasters, weather
and nature, with about eight science stories in its first thirty. Decision: a
section of its own for it over dropping it.

- The catalogue gains Environment, after Science: the BBC's science and
  environment feed (moved from Science), The Guardian's environment feed and
  NPR's climate feed, each measured through the paper's readers that day.
  Science keeps The Guardian, New Scientist and NASA. The Independent's
  environment and climate addresses gave no stories; NPR's environment feed
  was three days stale.
- FR-002: eight sections. With My feeds the nine tab names measure 2196 px
  at 52 px, more than landscape's 2080 px row, so landscape takes two rows
  of tabs as portrait does. In both, a row's tabs are sized to their
  names: nine equal cells in portrait are 298 px, less than "Environment"
  at 375 px.
- FR-007: the two tab rows push the landscape page down 92 px. The lead's
  picture gives up that height; the right-hand column holds three stories
  of up to three headline lines rather than four, chosen over
  four with two lines.

### Amendment 6: each story's publisher (approved 2026-12-21)

Reason: the dashboard misled, one source named on its
headlines beside several in its credits; the same was to be put
right in the paper, whose page mixes publishers. A 52 px line per story
would cost each story a headline or summary line, so the name sits on the
rule above the story at the credits' 30 px; chosen after
seeing it drawn.

- FR-032 added.
- NFR-LEGIBLE-001: publisher labels join the credits as text below 52 px.

### Amendment 7: feeds take turns (2026-12-21)

Reason: newest first across a whole section let the publisher posting most
often fill the page; on the day measured, every Top stories slot went to
The Independent while BBC News, The Guardian and NPR were on. The request was
for the page not to come from one source alone.

- FR-005: the feeds take turns; its first acceptance example keeps its order.

### Amendment 8: About and Licence (2026-12-21)

Reason: a request for an About screen naming the app, its author and
the open source projects it is built on, plus a way to read its licence.

- FR-017: the menu gains About and Licence.

### Amendment 9: the logo as the launcher icon

Reason: a request for each app's own logo as its icon in AppLoad.

- C-1: AppLoad shall show the logo (`assets/app-icon.png`) as The
  Inkquirer's icon, in place of the small front page drawn in code.
  Acceptance: AppLoad lists The Inkquirer with the logo as its icon.

### Amendment 10: Close names the app

Reason: a request for the menu to name the app it closes.

- FR-017: "Close the newspaper" shall read "Close" with the app's name from
  its AppLoad manifest, "Close The Inkquirer"; it closes the app as before.
  Acceptance: the menu shows "Close The Inkquirer" and every label fits its
  button in both layouts.

### Amendment 11: the subtitle on About

Reason: the dashboard's About shows its subtitle under its name; the paper's
showed none. Decision (2026-12-21): show it.

- FR-017: About shows "An independent perspective" under "The Inkquirer",
  the same words as the masthead, held once in the application layer.

### Amendment 12: no storage limit

Reason: the 50 MiB limit on the kept edition answered no need. The tablet has
the space; each edition removes the pictures it no longer offers, so the
folder does not grow from one to the next. A whole edition measured 5.5 MB.

- NFR-STORE-001: retired. NFR-PIC-001 still bounds each picture.

### Amendment 13: a story told twice (2026-12-26)

Reason: a feed was measured publishing one story twice, under two links and
two titles with one description, so matching links alone let both through. A
title alone is not enough: a BBC programme's episodes share its name.

- FR-005: a repeated description counts as the same story; so does a title
  repeated within 12 hours.
