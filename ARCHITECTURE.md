# Architecture

Status: phases 1 and 2 of 4 built and gate-green: the newspaper's rules
(domain), what it does with them (application); fetching the stories,
their pictures and the edition kept on the tablet (infrastructure). The
pages and the tablet come in the phases listed in section 5; what is still
open is in section 6.

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md) (baselined,
version 1) and the approved page layouts in
[LAYOUT-MOCKUP.svg](LAYOUT-MOCKUP.svg) (landscape) and
[PORTRAIT-MOCKUP.svg](PORTRAIT-MOCKUP.svg) (portrait).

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

## 2. Layers

```
internal/domain             the rules: Story and its picture Offers, Choose and
                            Fallback (which size to fetch), Widen (the BBC's
                            larger sizes), Credited (the publisher's name),
                            Merge (a section), Arrange (the lead and the
                            stories after it), Credits, Edition (each feed's
                            last stories) and Next, Section, Updated, Stale
internal/application        what the paper does: Refresh (fetch an edition,
                            keep it), Kept (the edition at start), Picture
                            (fetch a picture, falling back), ComposePage (a
                            section page, worded), FrontPage; the StorySource
                            and EditionStore ports; FetchTimeout
internal/infrastructure/
  stories                   StorySource: each item of a feed as a story, with
                            every size of its picture on offer
  keep                      EditionStore: the edition as one JSON file, its
                            pictures kept beside it; Pictures, the picture
                            source that reads a kept picture before fetching
tests/structural            the shared guards over this tree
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
1540 px and six stories after it at 200 px: 46 pictures drawn, 3.3 MB kept
(NFR-STORE-001 allows 50 MiB); drawn again, none fetched but the two the
limits refuse (section 6).

## 3. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/news` | `Feed` (with the catalogue's publisher), `Category`, `Headline` and `NewestFirstBy`, the order a section's stories take |
| `domain/freshness` | when the masthead's "Updated" time turns red (FR-016), by the rule the dashboard uses |
| `application/catalogue` | the sections: "My feeds" first, then the catalogue's categories (FR-002, FR-019) |
| `application/stamp` | the masthead's date and its "Updated" line |
| `application/story` | the `Pictures` port and `Local`, the owner's time zone |
| `application/logging` | the `Logger` port |
| `infrastructure/feeds` | the RSS parser (`FetchChannel`, `Headline`) and the catalogue |
| `infrastructure/markup` | finding a picture in an item's HTML |
| `infrastructure/picture` | fetching a picture as sent (`Bytes`) and decoding it within the paper's own limits |
| `infrastructure/atomic` | writing the edition file whole or not at all |
| `archtest` | the structural guards |
| `gate.ps1` | the gate `test.ps1` runs |

## 4. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Picture sizes | every size on offer, each marked named by the feed or guessed (the BBC's larger widths) | one address per story | the choice (FR-009, FR-022) and the fallback (FR-023) are rules, so they live in the domain where they are tested without a network |
| The BBC's sizes | a rule in the domain over the two measured address forms | the infrastructure rewriting addresses as it reads them | FR-022 is a rule with an example, so it is held at 100% like the others |
| A publisher's name | named in the shared catalogue ("BBC", "The Guardian"); a feed the owner adds is credited by its own title | the feed's own title for every feed | the titles are "BBC News", "UK news \| The Guardian", "NPR Topics: World"; FR-018 credits "BBC" |
| Telling feeds apart | `Feed.Same`, by name and address | comparing whole feeds | the dashboard saves a choice by name and address; with the publisher added, a whole comparison would no longer find it |
| A kept picture | the bytes as sent, read again through the same limits | the decoded picture encoded again | no quality lost; a file grown or damaged on disk is refused like a bad download |
| The lead | the first story with a picture, else the first story | always the newest story | FR-006; a page with no pictures still has a lead, its text taking the picture's space (FR-011) |
| A repeated link | the newest copy kept | the first feed's copy | the section is newest first, so the copy kept is the one shown first |
| A failed feed | keeps its last stories; a feed no section holds is dropped | the whole edition refused | FR-015; one broken feed must not blank a section |

## 5. Phases

1. The rules and what the paper does with them.
2. Fetching: the stories with their pictures from each feed, the BBC's
   larger sizes and the edition kept on the tablet (this phase).
3. The pages: the section pages in both layouts, the tabs, tap to read, the
   corner menu and turning with the tablet.
4. On the tablet: the AppLoad launcher, deploying and the owner's check.

## 6. Open

- New Scientist serves each picture at one size only, measured up to
  2,315,724 bytes at 2520 × 1678 (asking for a width changes nothing), over
  NFR-PIC-001's proposed 2 MiB; such a story is drawn without its picture.
- NPR's pictures are full size (measured 2570 to 4402 px wide); one over
  NFR-PIC-002's 4000 px is refused. NPR's picture server was measured to
  answer at a width asked for (800 and 1536 px), which would be a guessed
  size like the BBC's.
- REQUIREMENTS 2.3 records NPR as giving no pictures and NASA's as being in
  the description; both were measured otherwise (2.1 above) and wait for an
  amendment with the two decisions above.
- A picture refused or not fetched is tried again each time its page is
  drawn; phase 3 draws first and fetches after, so a page never waits on it.

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
