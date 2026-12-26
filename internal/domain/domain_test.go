package domain

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/freshness"
	"remarkablepro-common/domain/news"
)

var morning = time.Date(2026, 12, 21, 7, 0, 0, 0, time.UTC)

func story(title string, hour int, link string, pics ...Offer) Story {
	return Story{
		Headline: news.Headline{Title: title, Published: morning.Add(time.Duration(hour) * time.Hour), Link: link},
		Pictures: pics,
	}
}

func titles(stories []Story) []string {
	out := make([]string, len(stories))
	for i, s := range stories {
		out[i] = s.Title
	}
	return out
}

// FR-005: Science feeds holding stories at 09:00, 08:00 and 07:00 across two
// feeds list them in that order; the same link in both appears once.
func TestASectionIsNewestFirstWithEachLinkOnce(t *testing.T) {
	t.Parallel()
	first := []Story{story("seven", 0, "https://example.com/7"), story("nine", 2, "https://example.com/9")}
	second := []Story{story("eight", 1, "https://example.com/8"), story("nine again", 2, "https://example.com/9")}
	if got, want := titles(Merge(first, second)), []string{"nine", "eight", "seven"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("section %q, want %q", got, want)
	}
}

// FR-005 amendment 7: the feeds take turns, so a publisher posting often
// cannot fill the page; the feed with the newest story goes first.
func TestFeedsTakeTurns(t *testing.T) {
	t.Parallel()
	busy := []Story{story("busy 1", 10, "https://example.com/b1"), story("busy 2", 9, "https://example.com/b2"), story("busy 3", 8, "https://example.com/b3")}
	quiet := []Story{story("quiet 2", 1, "https://example.com/q2"), story("quiet 1", 2, "https://example.com/q1")}
	none := []Story{}
	got := titles(Merge(quiet, none, busy))
	if want := []string{"busy 1", "quiet 1", "busy 2", "quiet 2", "busy 3"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("section %q, want %q", got, want)
	}
}

func TestStoriesWithoutALinkAreNeverTakenForOneAnother(t *testing.T) {
	t.Parallel()
	got := Merge([]Story{story("a", 1, ""), story("b", 0, " ")})
	if want := []string{"a", "b"}; !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("section %q, want %q", titles(got), want)
	}
}

// FR-005 amendment 13: one story published twice under two addresses and two
// titles, its description the same, is on the page once; so is one two feeds
// give the same title. The feed's turn goes to its next story.
func TestAStoryToldTwiceIsOnThePageOnce(t *testing.T) {
	t.Parallel()
	told := func(s Story, description string) Story {
		s.Description = description
		return s
	}
	first := []Story{
		told(story("storm: villages cut off", 5, "https://example.com/1"), "Eleven villages cut off"),
		told(story("storm: roads shut", 4, "https://example.com/2"), "Eleven villages cut off"),
		story("museum opens", 1, "https://example.com/3"),
	}
	second := []Story{story("Museum opens", 3, "https://example.org/4"), story("crabs march", 2, "https://example.org/5")}
	if got, want := titles(Merge(first, second)), []string{"storm: villages cut off", "Museum opens", "crabs march"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("section %q, want %q", got, want)
	}
}

// FR-006: the newest story has no picture and the second has one, so the
// second leads and the first follows.
func TestTheFirstStoryWithAPictureLeads(t *testing.T) {
	t.Parallel()
	pic := Offer{URL: "https://example.com/p.jpg", Width: 700}
	stories := []Story{story("words", 3, "a"), story("picture", 2, "b", pic), story("more", 1, "c")}
	p := Arrange(stories, 6)
	if !p.HasLead || p.Lead.Title != "picture" {
		t.Fatalf("lead %+v", p.Lead)
	}
	if got, want := titles(p.Further), []string{"words", "more"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("further %q, want %q", got, want)
	}
}

// FR-007 and FR-011: thirty stories with no pictures fill the lead plus six;
// the first story leads, its text taking the picture's place.
func TestAPageHoldsTheLeadAndAsManyMoreAsFit(t *testing.T) {
	t.Parallel()
	var stories []Story
	for i := range 30 {
		stories = append(stories, story(string(rune('a'+i%26)), 30-i, ""))
	}
	p := Arrange(stories, 6)
	if p.Lead.Title != "a" || len(p.Further) != 6 || p.Further[0].Title != "b" {
		t.Fatalf("lead %q, further %q", p.Lead.Title, titles(p.Further))
	}
	if p := Arrange(nil, 6); p.HasLead || p.Credits() != nil {
		t.Fatalf("an empty section gave %+v", p)
	}
}

// FR-018: a page from BBC and New Scientist stories credits both, once each,
// in order.
func TestCreditsNameEachPublisherOnce(t *testing.T) {
	t.Parallel()
	bbc, ns, anon := story("x", 3, "1"), story("y", 2, "2"), story("z", 1, "3")
	bbc.Publisher, ns.Publisher = "BBC", "New Scientist"
	again := bbc
	again.Link = "4"
	p := Arrange([]Story{bbc, ns, anon, again}, 6)
	if got, want := p.Credits(), []string{"BBC", "New Scientist"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("credits %q, want %q", got, want)
	}
}

// FR-009 and FR-022: the Guardian's 140, 460 and 700 and the BBC's 240 to
// 1536 each give the smallest at least as wide as the space, else the widest.
func TestThePictureIsTheSmallestThatFills(t *testing.T) {
	t.Parallel()
	guardian := []Offer{{URL: "g140", Width: 140}, {URL: "g460", Width: 460}, {URL: "g700", Width: 700}}
	bbc := []Offer{{URL: "b240", Width: 240}, {URL: "b800", Width: 800, Guessed: true},
		{URL: "b1024", Width: 1024, Guessed: true}, {URL: "b1536", Width: 1536, Guessed: true}}
	for _, c := range []struct {
		offers []Offer
		width  int
		want   string
	}{
		{guardian, 600, "g700"}, {guardian, 300, "g460"}, {guardian, 2000, "g700"},
		{bbc, 1240, "b1536"}, {bbc, 200, "b240"},
		{[]Offer{{URL: "unsized"}}, 600, "unsized"},
	} {
		got, ok := Choose(c.offers, c.width)
		if !ok || got.URL != c.want {
			t.Errorf("%d px from %v: %q, want %q", c.width, c.offers, got.URL, c.want)
		}
	}
	if _, ok := Choose(nil, 600); ok {
		t.Error("a story with no picture offered one")
	}
}

// FR-022: a BBC picture the feed names at 240 px is also offered, guessed,
// at 800, 1024 and 1536, its address changed in that one place; the lead at
// 1240 px takes 1536 and a 200 px column the named 240. Nothing else is
// widened: another host, a width the BBC was not measured at, an address
// with no width.
func TestABBCPictureIsOfferedAtItsLargerWidths(t *testing.T) {
	t.Parallel()
	const at = "https://ichef.bbci.co.uk/ace/standard/%d/cpsprodpb/c84d/live/sample.jpg"
	named := Offer{URL: fmt.Sprintf(at, 240), Width: 240}
	offers := Widen([]Offer{named})
	want := []Offer{named}
	for _, w := range []int{800, 1024, 1536} {
		want = append(want, Offer{URL: fmt.Sprintf(at, w), Width: w, Guessed: true})
	}
	if !reflect.DeepEqual(offers, want) {
		t.Fatalf("widened to %+v", offers)
	}
	if lead, _ := Choose(offers, 1240); lead.Width != 1536 {
		t.Errorf("the lead took %+v", lead)
	}
	if column, _ := Choose(offers, 200); column != named {
		t.Errorf("a column took %+v", column)
	}
	// The width-by-height form keeps the named proportion (measured to answer
	// at each size, 2026-12-21).
	const by = "https://ichef.bbci.co.uk/images/ic/%s/p0ptfyc9.jpg"
	got := Widen([]Offer{{URL: fmt.Sprintf(by, "240x135")}})
	want = []Offer{{URL: fmt.Sprintf(by, "240x135")}}
	for _, s := range []struct {
		w    int
		size string
	}{{800, "800x450"}, {1024, "1024x576"}, {1536, "1536x864"}} {
		want = append(want, Offer{URL: fmt.Sprintf(by, s.size), Width: s.w, Guessed: true})
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the width-by-height form widened to %+v", got)
	}
	for _, o := range []Offer{
		{URL: "https://example.com/ace/standard/240/a.jpg", Width: 240},
		{URL: fmt.Sprintf(at, 300), Width: 300},
		{URL: "https://ichef.bbci.co.uk/images/a.jpg", Width: 240},
		{URL: "https://ichef.bbci.co.uk/ace/standard/wide/a.jpg"},
		{URL: "https://ichef.bbci.co.uk/ace/standard/240x135/a.jpg"},
		{URL: fmt.Sprintf(by, "240")},
		{URL: fmt.Sprintf(by, "240x0")},
		{URL: fmt.Sprintf(by, "240xtall")},
		{URL: fmt.Sprintf(by, "300x169")},
	} {
		if got := Widen([]Offer{o}); len(got) != 1 {
			t.Errorf("%s was widened to %+v", o.URL, got)
		}
	}
}

// FR-024: an NPR picture named at its original's 4402 px is also offered at
// each measured width below it; the lead at 1540 px takes 2048, a 200 px
// column 240. One named at 1200 px is never asked for wider. Nothing else
// is touched: another host, a size not marked exact, a malformed size.
func TestAnNPRPictureIsOfferedAtSmallerWidths(t *testing.T) {
	t.Parallel()
	const at = "https://npr.brightspotcdn.com/dims3/default/strip/false/crop/4402x2934+0+0/resize/%s/quality/85/format/webp/?url=sample.jpg"
	named := Offer{URL: fmt.Sprintf(at, "4402x2934!")}
	offers := Widen([]Offer{named})
	want := []Offer{{URL: named.URL, Width: 4402}}
	for _, w := range NPRWidths() {
		want = append(want, Offer{URL: fmt.Sprintf(at, fmt.Sprint(w)), Width: w, Guessed: true})
	}
	if !reflect.DeepEqual(offers, want) {
		t.Fatalf("widened to %+v", offers)
	}
	if lead, _ := Choose(offers, 1540); lead.Width != 2048 || !lead.Guessed {
		t.Errorf("the lead took %+v", lead)
	}
	if column, _ := Choose(offers, 200); column.Width != 240 {
		t.Errorf("a column took %+v", column)
	}
	small := Widen([]Offer{{URL: fmt.Sprintf(at, "1200x800!")}})
	if widest := slices.MaxFunc(small, byWidth); widest.Width != 1200 || widest.Guessed || len(small) != 4 {
		t.Errorf("a 1200 px original was offered as %+v", small)
	}
	for _, o := range []Offer{
		{URL: "https://example.com/resize/4402x2934!/a.jpg"},
		{URL: fmt.Sprintf(at, "4402x2934")},
		{URL: fmt.Sprintf(at, "wide!")},
		{URL: fmt.Sprintf(at, "4402x0!")},
		{URL: "https://npr.brightspotcdn.com/dims3/a.jpg"},
	} {
		if got := Widen([]Offer{o}); !reflect.DeepEqual(got, []Offer{o}) {
			t.Errorf("%s was widened to %+v", o.URL, got)
		}
	}
}

// FR-018: the catalogue's name for a feed's publisher replaces the feed's own
// title; with none named, the title stands.
func TestACatalogueFeedIsCreditedByItsPublishersName(t *testing.T) {
	t.Parallel()
	own := []Story{{Publisher: "Science | Sample"}}
	if got := Credited(own, "Sample"); got[0].Publisher != "Sample" || own[0].Publisher != "Science | Sample" {
		t.Fatalf("credited %+v, the feed's own stories now %+v", got, own)
	}
	if got := Credited(own, ""); got[0].Publisher != "Science | Sample" {
		t.Fatalf("with no name, %+v", got)
	}
}

// FR-023: a guessed size that fails falls back to the size the feed named;
// a named size that fails has nothing further.
func TestAFailedGuessFallsBackToTheNamedSize(t *testing.T) {
	t.Parallel()
	named := Offer{URL: "b240", Width: 240}
	big := Offer{URL: "b1536", Width: 1536, Guessed: true}
	offers := []Offer{named, big}
	if got, ok := Fallback(offers, 1240, big); !ok || got != named {
		t.Fatalf("after the guess failed: %+v %v, want the named size", got, ok)
	}
	if _, ok := Fallback(offers, 1240, named); ok {
		t.Fatal("a failed named size offered something further")
	}
}

// FR-015: a failed feed keeps its stories from the last edition; a fetched
// one takes its new stories; FR-001 and FR-016: the update time and its
// staleness come from the section's feeds.
func TestAFailedFeedKeepsItsLastStories(t *testing.T) {
	t.Parallel()
	science := []news.Feed{{Name: "One", URL: "https://example.com/1"}, {Name: "Two", URL: "https://example.com/2"}}
	var empty Edition
	if !empty.Updated(science).IsZero() || empty.Stale(science, morning) {
		t.Fatal("an empty edition is neither updated nor stale")
	}
	first := empty.Next([]Fetch{
		{URL: science[0].URL, Stories: []Story{story("old one", 0, "o1")}},
		{URL: science[1].URL, Stories: []Story{story("old two", 0, "o2")}},
		{URL: "https://example.com/unheld", Err: errors.New("down")},
	}, morning)
	later := morning.Add(RefreshInterval)
	second := first.Next([]Fetch{
		{URL: science[0].URL, Err: errors.New("HTTP 500")},
		{URL: science[1].URL, Stories: []Story{story("new two", 1, "n2")}},
	}, later)
	if got, want := titles(second.Section(science)), []string{"new two", "old one"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("section %q, want %q", got, want)
	}
	if _, held := second.Feeds["https://example.com/unheld"]; held {
		t.Fatal("a feed that never answered was given an edition")
	}
	if got := second.Updated(science); !got.Equal(later) {
		t.Fatalf("updated %v, want %v", got, later)
	}
	// Feed One was last fetched in the morning, feed Two an interval later:
	// just past two intervals from the morning, One alone is stale.
	check := morning.Add(freshness.StaleAfterCycles*RefreshInterval + time.Minute)
	if !second.Stale(science[:1], check) || second.Stale(science, check) {
		t.Fatal("staleness should follow the section's latest fetch")
	}
}
