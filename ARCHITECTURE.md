# Architecture

Status: phase 1 of 4 built and gate-green: the newspaper's rules (domain)
and what it does with them (application), with no screen, network or disk
yet. Fetching the feeds and pictures, the pages and the tablet come in the
phases listed in section 5.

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

## 2. Layers

```
internal/domain        the rules: Story and its picture Offers, Choose and
                       Fallback (which size to fetch), Merge (a section),
                       Arrange (the lead and the stories after it), Credits,
                       Edition (each feed's last stories) and Next, Section,
                       Updated, Stale
internal/application   what the paper does: Refresh (fetch an edition, keep
                       it), Kept (the edition at start), Picture (fetch a
                       picture, falling back), ComposePage (a section page,
                       worded), FrontPage; the StorySource and EditionStore
                       ports
tests/structural       the shared guards over this tree
```

## 3. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/news` | `Feed`, `Category`, `Headline` and `NewestFirstBy`, the order a section's stories take |
| `domain/freshness` | when the masthead's "Updated" time turns red (FR-016), by the rule the dashboard uses |
| `application/catalogue` | the sections: "My feeds" first, then the catalogue's categories (FR-002, FR-019) |
| `application/stamp` | the masthead's date and its "Updated" line |
| `application/story` | the `Pictures` port and `Local`, the owner's time zone |
| `application/logging` | the `Logger` port |
| `archtest` | the structural guards |
| `gate.ps1` | the gate `test.ps1` runs |

## 4. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Picture sizes | every size on offer, each marked named by the feed or guessed (the BBC's larger widths) | one address per story | the choice (FR-009, FR-022) and the fallback (FR-023) are rules, so they live in the domain where they are tested without a network |
| The lead | the first story with a picture, else the first story | always the newest story | FR-006; a page with no pictures still has a lead, its text taking the picture's space (FR-011) |
| A repeated link | the newest copy kept | the first feed's copy | the section is newest first, so the copy kept is the one shown first |
| A failed feed | keeps its last stories; a feed no section holds is dropped | the whole edition refused | FR-015; one broken feed must not blank a section |

## 5. Phases

1. The rules and what the paper does with them (this phase).
2. Fetching: the stories with their pictures from each feed, the BBC's
   larger sizes and the edition kept on the tablet.
3. The pages: the section pages in both layouts, the tabs, tap to read, the
   corner menu and turning with the tablet.
4. On the tablet: the AppLoad launcher, deploying and the owner's check.

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
