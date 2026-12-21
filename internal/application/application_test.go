package application

import (
	"context"
	"errors"
	"fmt"
	"image"
	"reflect"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/application/stamp"
	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
)

var (
	errDown     = errors.New("down")
	fetchedAt   = time.Date(2026, 12, 21, 7, 15, 0, 0, time.UTC)
	topStories  = news.Category{Name: "Top stories", Feeds: []news.Feed{{Name: "Sample", URL: "https://example.com/top", Publisher: "Sample Press"}}}
	science     = news.Category{Name: "Science", Feeds: []news.Feed{{Name: "One", URL: "https://example.com/one"}, {Name: "Two", URL: "https://example.com/two"}}}
	theSections = []news.Category{topStories, science}
)

// Winter, so the owner's zone (London) reads as UTC.
func london(t *testing.T) func(time.Time) time.Time {
	t.Helper()
	zone, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	return func(at time.Time) time.Time { return at.In(zone) }
}

type logLines struct{ lines *[]string }

func newLog() logLines { return logLines{lines: new([]string)} }
func (l logLines) Printf(format string, args ...any) {
	*l.lines = append(*l.lines, fmt.Sprintf(format, args...))
}

// fakeSource answers each feed's stories by address; a missing address fails.
type fakeSource struct {
	stories map[string][]domain.Story
	asked   *[]string
	given   *[]time.Duration
}

func (f fakeSource) Stories(ctx context.Context, url string) ([]domain.Story, error) {
	*f.asked = append(*f.asked, url)
	*f.given = append(*f.given, timeGiven(ctx))
	s, ok := f.stories[url]
	if !ok {
		return nil, errDown
	}
	return s, nil
}

type fakeStore struct {
	kept    domain.Edition
	loadErr error
	saveErr error
	saved   *domain.Edition
}

func (f fakeStore) Load() (domain.Edition, error) { return f.kept, f.loadErr }
func (f fakeStore) Save(e domain.Edition) error {
	*f.saved = e
	return f.saveErr
}

// fakePictures answers a picture for every address but those refused.
type fakePictures struct {
	refused map[string]bool
	asked   *[]string
	given   *[]time.Duration
}

func (f fakePictures) Picture(ctx context.Context, link string) (image.Image, error) {
	*f.asked = append(*f.asked, link)
	*f.given = append(*f.given, timeGiven(ctx))
	if f.refused[link] {
		return nil, errDown
	}
	return image.NewRGBA(image.Rect(0, 0, 1, 1)), nil
}

// timeGiven is how long a fetch was given; zero when it was given no limit.
func timeGiven(ctx context.Context) time.Duration {
	if d, ok := ctx.Deadline(); ok {
		return time.Until(d)
	}
	return 0
}

// boundedBy fails the test unless every fetch was given a limit no longer than
// FetchTimeout (NFR-NET-001).
func boundedBy(t *testing.T, given []time.Duration) {
	t.Helper()
	for _, d := range given {
		if d <= 0 || d > FetchTimeout {
			t.Fatalf("a fetch was given %v, want at most %v", d, FetchTimeout)
		}
	}
}

func sample(title, link, publisher string, hour int, pics ...domain.Offer) domain.Story {
	return domain.Story{
		Headline:  news.Headline{Title: title, Link: link, Published: fetchedAt.Add(time.Duration(hour) * time.Hour)},
		Publisher: publisher, Pictures: pics,
	}
}

// FR-014 and FR-015: one fetch per feed, however many sections hold it; a
// failed feed is logged and keeps its last stories; the edition is kept.
func TestRefreshFetchesEachFeedOnceAndKeepsFailedFeeds(t *testing.T) {
	t.Parallel()
	asked, given, saved, log := []string{}, []time.Duration{}, domain.Edition{}, newLog()
	twice := append(theSections, news.Category{Name: "Again", Feeds: science.Feeds[:1]})
	last := domain.Edition{}.Next([]domain.Fetch{{URL: science.Feeds[1].URL, Stories: []domain.Story{sample("old", "o", "", 0)}}}, fetchedAt)
	src := fakeSource{stories: map[string][]domain.Story{
		topStories.Feeds[0].URL: {sample("top", "t", "", 1)},
		science.Feeds[0].URL:    {sample("one", "1", "", 1)},
	}, asked: &asked, given: &given}
	next := Refresh(context.Background(), src, fakeStore{saved: &saved}, log, twice, last, fetchedAt.Add(time.Hour))
	if len(asked) != 3 {
		t.Fatalf("asked %q, want each feed once", asked)
	}
	boundedBy(t, given)
	if top := next.Section(topStories.Feeds); top[0].Publisher != "Sample Press" {
		t.Fatalf("a catalogue feed gave its story the publisher %q", top[0].Publisher)
	}
	if got := next.Section(science.Feeds); len(got) != 2 || got[0].Title != "one" || got[1].Title != "old" {
		t.Fatalf("science %+v", got)
	}
	if !reflect.DeepEqual(saved, next) {
		t.Fatal("the new edition was not kept")
	}
	if len(*log.lines) != 1 || !strings.Contains((*log.lines)[0], "Two") {
		t.Fatalf("log %q", *log.lines)
	}
}

func TestAnEditionThatCannotBeKeptIsLogged(t *testing.T) {
	t.Parallel()
	saved, log := domain.Edition{}, newLog()
	Refresh(context.Background(), fakeSource{asked: new([]string), given: new([]time.Duration)}, fakeStore{saved: &saved, saveErr: errDown}, log, nil, domain.Edition{}, fetchedAt)
	if len(*log.lines) != 1 || !strings.Contains((*log.lines)[0], "keeping") {
		t.Fatalf("log %q", *log.lines)
	}
}

// FR-016: the kept edition is drawn at start; one that cannot be read starts
// the paper empty, logged.
func TestTheKeptEditionIsReadAtStart(t *testing.T) {
	t.Parallel()
	kept := domain.Edition{}.Next([]domain.Fetch{{URL: "u", Stories: []domain.Story{sample("kept", "k", "", 0)}}}, fetchedAt)
	if got := Kept(fakeStore{kept: kept}, newLog()); !reflect.DeepEqual(got, kept) {
		t.Fatalf("kept %+v", got)
	}
	log := newLog()
	if got := Kept(fakeStore{loadErr: errDown}, log); got.Feeds != nil || len(*log.lines) != 1 {
		t.Fatalf("unreadable edition gave %+v, log %q", got, *log.lines)
	}
}

// FR-001, FR-002, FR-006 and FR-018: an edition fetched at 07:15 on Monday
// 21 December 2026 gives the masthead, the tabs with Science marked, the lead
// and the credits as the mock-ups word them.
func TestASectionPageIsWorded(t *testing.T) {
	t.Parallel()
	pic := domain.Offer{URL: "https://example.com/p.jpg", Width: 700}
	ed := domain.Edition{}.Next([]domain.Fetch{
		{URL: science.Feeds[0].URL, Stories: []domain.Story{sample("words", "w", "BBC News", 2)}},
		{URL: science.Feeds[1].URL, Stories: []domain.Story{sample("picture", "p", "New Scientist", 1, pic)}},
	}, fetchedAt)
	v := ComposePage(ed, theSections, 1, 6, london(t), fetchedAt.Add(time.Hour))
	if v.Name != Name || v.Subtitle != Subtitle || v.Date != "Monday 21 December 2026" || v.Updated != "Updated 07:15" || v.Stale {
		t.Fatalf("masthead %+v", v)
	}
	if want := []Tab{{Name: "Top stories"}, {Name: "Science", Marked: true}}; !reflect.DeepEqual(v.Tabs, want) {
		t.Fatalf("tabs %+v", v.Tabs)
	}
	if v.Page.Lead.Title != "picture" || len(v.Page.Further) != 1 {
		t.Fatalf("page %+v", v.Page)
	}
	if want := "Stories: New Scientist, BBC News. Pictures belong to their publishers."; v.Credits != want {
		t.Fatalf("credits %q, want %q", v.Credits, want)
	}
}

// FR-004 and FR-019: the paper opens on Top stories, after "My feeds" when
// the owner lists any; a section out of range shows the front page; an empty
// section is not updated and has no credits.
func TestThePaperOpensOnTopStories(t *testing.T) {
	t.Parallel()
	own := catalogue.Categories([]news.Feed{{Name: "Mine", URL: "https://example.com/mine"}}, theSections)
	if FrontPage(theSections) != 0 || FrontPage(own) != 1 || FrontPage(nil) != 0 || FrontPage(own[:1]) != 0 {
		t.Fatal("front page is not Top stories")
	}
	v := ComposePage(domain.Edition{}, own, len(own), 4, london(t), fetchedAt)
	if !v.Tabs[1].Marked || v.Updated != stamp.NotUpdated || v.Credits != "" || v.Page.HasLead {
		t.Fatalf("page %+v", v)
	}
	if v := ComposePage(domain.Edition{}, nil, 0, 4, london(t), fetchedAt); v.Tabs != nil || v.Updated != stamp.NotUpdated {
		t.Fatalf("no sections gave %+v", v)
	}
}

// FR-016: a section last fetched more than two intervals ago is stale.
func TestAnOldSectionIsMarkedStale(t *testing.T) {
	t.Parallel()
	ed := domain.Edition{}.Next([]domain.Fetch{{URL: topStories.Feeds[0].URL, Stories: []domain.Story{sample("x", "x", "", 0)}}}, fetchedAt)
	if !ComposePage(ed, theSections, 0, 6, london(t), fetchedAt.Add(2*time.Hour)).Stale {
		t.Fatal("a two-hour-old section is not stale")
	}
}

// FR-022 and FR-023: the lead asks for the 1536 px guess; refused, it takes
// the named 240 px picture, the failure logged; a story with no picture
// has none, as does one whose every size is refused.
func TestAPictureFallsBackToTheNamedSize(t *testing.T) {
	t.Parallel()
	named := domain.Offer{URL: "b240", Width: 240}
	guess := domain.Offer{URL: "b1536", Width: 1536, Guessed: true}
	s := sample("lead", "l", "BBC News", 0, named, guess)
	given := []time.Duration{}
	asked, log := []string{}, newLog()
	pics := fakePictures{refused: map[string]bool{"b1536": true}, asked: &asked, given: &given}
	if _, ok := Picture(context.Background(), pics, log, s, 1240); !ok || !reflect.DeepEqual(asked, []string{"b1536", "b240"}) {
		t.Fatalf("ok %v, asked %q", ok, asked)
	}
	boundedBy(t, given)
	if len(*log.lines) != 1 || !strings.Contains((*log.lines)[0], "b1536") {
		t.Fatalf("log %q", *log.lines)
	}
	asked = nil
	pics.refused["b240"] = true
	if _, ok := Picture(context.Background(), pics, newLog(), s, 1240); ok || len(asked) != 2 {
		t.Fatalf("with both refused: ok %v, asked %q", ok, asked)
	}
	if _, ok := Picture(context.Background(), pics, newLog(), sample("words", "w", "", 0), 1240); ok {
		t.Fatal("a story with no picture gave one")
	}
}
