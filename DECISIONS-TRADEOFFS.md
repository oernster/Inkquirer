# Decisions and trade-offs

The deliberate choices The Inkquirer rests on: what was chosen, over what, what it gains and what it
costs. The detail is in [ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is
recorded once, in reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md);
only the newspaper's own choices are here.

## What it is

**A newspaper, not a list of headlines.** Each section is laid out as a printed page, with a lead
story, a large picture and a few stories around it. It reads as a paper does; a page holds six
stories in landscape and five in portrait, so most of what the feeds carry is never seen.

**News alone.** Weather, warnings and the battery are left to the dashboard app rather than repeated
here. Each app stays simple; anyone who wants both has to run one or the other.

**Only the latest edition.** Each one replaces the last whole. The store stays small and needs no
looking after; a story missed this morning may be gone by the afternoon.

**Nothing to send and nothing to save.** There is no search, sharing, comment or bookmark, so there
is nothing to type and nothing is posted to a publisher. A story worth keeping has to be found again
on another device.

## Where the news comes from

**Published feeds, chosen by measuring them.** The paper reads the feeds publishers offer, from a
built-in list in which every one was found to give links, readable stories or both pictures and text
where it has them. What is offered worked when it was added. A publisher with no usable feed is
missing and the list changes only with a new version.

**The reader's own feeds as a section.** They are listed in a settings file and gathered under a tab
of their own rather than mixed into the built-in sections. Any secure feed can be tried; a feed
nobody measured may give poor pictures or no text.

**Sources chosen by publisher, not feed by feed.** One screen turns a publisher on or off
everywhere. It is one decision for each name; a reader cannot keep a publisher's sport and drop its
business pages.

**What is turned off is remembered, not what is on.** A publisher added to the list later then
appears by itself. Nobody misses a newcomer; a reader who wanted only a chosen few will find one
more among them.

## Filling a page

**Feeds take turns, rather than newest first.** Each publisher's next story is taken in rotation,
since the one that posted most often used up every place on a page. A page shows several voices; an
older story can stand above a newer one and a quiet publisher's story from yesterday may have a
place.

**The lead is the first story with a picture.** A page needs its large picture more than it needs
the very latest story at the top. The newest story may be found in a column instead. When no story
has a picture the first one leads and its words take the space.

**A story told twice is shown once on a page.** The same link or the same description counts as one
story, as does the same title within half a day, which leaves a programme's weekly episodes alone.
Two different stories sharing a title on one day would lose one; a story that belongs to two
sections still appears in both.

**Environment apart from Science.** One broad feed was mostly storms and floods, so it was given a
section rather than being left to lead the science page or dropped. The tabs then need two rows,
which takes height from the lead's picture and leaves three stories in the landscape column.

**Every story under its publisher's name.** A page that mixes sources says where each story came
from, on the rule above it as well as in the credits. The name is smaller than reading text, since a
full line would have cost each story a line of its own.

## Pictures

**The smallest picture that fills its space.** Publishers offer sizes from a thumbnail to a poster,
so the one asked for is the first at least as wide as the space. Less is fetched and kept for the
same page; where nothing is wide enough the widest is stretched and looks soft.

**Better sizes asked for by a guess.** Two publishers name one size in their feeds, while their
servers were measured to answer at others. The paper asks for the width it needs, which gives a
sharp lead picture from one and spares a huge download from the other. The addresses are
undocumented and may stop working; the size named in the feed is then used.

**Tracking images are never fetched.** An image that states no description, width or choice of sizes
is not taken for a picture, so a publisher is not told that a story was looked at. A real picture
that said nothing of itself would be missed.

## Editions

**A new edition every half hour.** The interval is fixed rather than a setting, so there is one less
thing to get wrong. The tablet is woken for each edition and kept awake while it is fetched, since a
sleeping tablet stops the paper altogether. It costs battery, which has not been measured with the
tablet being woken.

**The whole edition or the old one.** The page changes once every feed has answered, never a section
at a time. The paper on screen is always complete; one slow publisher holds up the rest for as long
as its time limit and a tap made meanwhile waits.

**The page first, its pictures after.** The words are drawn at once and each picture's place is held
blank until it comes. Reading never waits for a slow picture server; the page is redrawn when
pictures arrive.

**A feed that fails keeps its last stories.** One broken feed does not empty a section or cost the
edition. Its stories may be older than the time at the top of the page, which is that of the
section's latest fetch.

**Every section's pictures, in both layouts.** They are fetched with the edition rather than when a
page is opened. Any page can then be turned to with the network gone, held either way; pictures are
downloaded for pages nobody opens.

**Without a network, the pages but not the full stories.** The kept edition opens with its pictures,
its time in red once it is old. A story's full text is fetched only when it is tapped, so without a
connection only its summary can be read.

## Reading

**The full story from the publisher's own page.** Its text and pictures are drawn as pages of the
paper rather than shown as a web page. There are no adverts or menus to wade through; it depends on
how each publisher builds its pages and a page that cannot be read gives the feed's summary with the
reason.

**Dates in the tablet's own time zone.** The paper follows the system rather than having a setting
of its own, so it needs no settings file at all. The tablet runs on universal time until it is told
otherwise and forgets the change when it restarts, so a small script has to set it again.

## The publishers' work

**One reader, one tablet.** Stories, text and pictures belong to their publishers. The paper names
them, keeps only the latest edition and carries no story or photograph in its source; its tests use
made-up text and generated pictures. A fault with a real page therefore has to be reproduced from
its shape.

**Photographs hidden in the project's own pictures.** Pictures of the app show a live page with each
photo blurred and marked, rather than showing a publisher's work outside the app. They are honest
about the layout and poor at showing how good the colour is.
