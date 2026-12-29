package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"
	"time"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
	"inkquirer/internal/ui/paint"
)

var (
	errDown = errors.New("down")
	geo     = layout.Landscape
	now     = time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	topFeed = news.Feed{Name: "Top", URL: "https://example.com/top", Publisher: "Alpha"}
	sciFeed = news.Feed{Name: "Sci", URL: "https://example.com/sci", Publisher: "Beta"}
	// sampleCatalogue has two sections, each one feed of its own publisher.
	sampleCatalogue = []news.Category{{Name: "Top stories", Feeds: []news.Feed{topFeed}}, {Name: "Science", Feeds: []news.Feed{sciFeed}}}
)

// storyOf is a story with a link; it offers a picture when picture is set.
func storyOf(title string, picture bool) domain.Story {
	s := domain.Story{Headline: news.Headline{Title: title, Description: "about " + title, Link: "https://example.com/" + title, Published: now}}
	if picture {
		s.Pictures = []domain.Offer{{URL: "https://example.com/" + title + ".jpg", Width: 1536}}
	}
	return s
}

// fakePainter writes what it drew into the frame: a page reads
// "page:<marked tab>:<lead>:<pictures at hand>:<pending>". Its tabs are equal
// cells of the real geometry, so taps land where the page puts them.
type fakePainter struct {
	g           layout.Geometry
	panicOnPage bool
}

func (p fakePainter) frame(kind string) *image.RGBA {
	return &image.RGBA{Pix: []byte(kind), Rect: image.Rect(0, 0, p.g.Width, p.g.Height)}
}

func (p fakePainter) Page(v application.PageView, pics paint.Pictures) *image.RGBA {
	if p.panicOnPage {
		panic("paint bug")
	}
	marked := ""
	for _, t := range v.Tabs {
		if t.Marked {
			marked = t.Name
		}
	}
	held, pending := 0, 0
	count := func(s domain.Story, space image.Rectangle) {
		pic := pics(s, space.Size())
		if pic.Image != nil {
			held++
		}
		if pic.Pending {
			pending++
		}
	}
	if v.Page.HasLead {
		count(v.Page.Lead, p.g.LeadPicture)
	}
	for i, s := range v.Page.Further {
		if i < len(p.g.Slots) && !p.g.Slots[i].Picture.Empty() {
			count(s, p.g.Slots[i].Picture)
		}
	}
	return p.frame(fmt.Sprintf("page:%s:%s:%d:%d", marked, v.Page.Lead.Title, held, pending))
}

func (p fakePainter) Tabs(tabs []application.Tab) []image.Rectangle {
	widths := make([]int, len(tabs))
	for i := range widths {
		widths[i] = 100
	}
	return p.g.TabCells(widths)
}
func (p fakePainter) Geometry() layout.Geometry { return p.g }
func (p fakePainter) Shared() screens.Geometry  { return p.g.Geometry }
func (p fakePainter) Fault(title, detail string) *image.RGBA {
	return p.frame("fault:" + title + ":" + detail)
}

// Menu frames read "menu", else what is wrong with the page under it.
func (p fakePainter) Menu(under *image.RGBA) *image.RGBA {
	if kind := string(under.Pix); under.Rect.Size() != image.Pt(p.g.Width, p.g.Height) || strings.HasPrefix(kind, "menu") {
		return p.frame("over " + kind)
	}
	return p.frame("menu")
}

func (p fakePainter) Licence(v story.View, page int) *image.RGBA {
	return p.frame(fmt.Sprintf("licence:%s:%d", v.Title, page))
}
func (p fakePainter) About(a screens.About) *image.RGBA { return p.frame("about:" + a.Title) }
func (p fakePainter) Story(v story.View, page int) *image.RGBA {
	return p.frame(fmt.Sprintf("story:%s:%d:%s", v.Title, page, v.Note))
}
func (p fakePainter) StoryPages(v story.View) int               { return max(len(v.Body), 1) }
func (p fakePainter) Choices(string, []string, int) *image.RGBA { return p.frame("choices") }

// Toggles reads "toggles:<x on, o off per source>:<note>".
func (p fakePainter) Toggles(_ string, _ []string, on []bool, note string) *image.RGBA {
	marks := ""
	for _, o := range on {
		marks += map[bool]string{true: "x", false: "o"}[o]
	}
	return p.frame("toggles:" + marks + ":" + note)
}

// source answers each feed's stories; a feed listed in down gets errDown.
type source struct {
	stories map[string][]domain.Story
	down    map[string]bool
}

func (s source) Stories(_ context.Context, url string) ([]domain.Story, error) {
	if s.down[url] {
		return nil, errDown
	}
	return s.stories[url], nil
}

// store holds the kept edition.
type store struct {
	mu    sync.Mutex
	kept  domain.Edition
	saved int
}

func (s *store) Load() (domain.Edition, error) { return s.kept, nil }
func (s *store) Save(domain.Edition) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saved++
	return nil
}

// fakePictures answers every picture after gate opens, refusing those in bad; a
// link in boom panics.
type fakePictures struct {
	gate chan struct{}
	bad  map[string]bool
	boom string
}

func (p fakePictures) Picture(ctx context.Context, link string) (image.Image, error) {
	if p.gate != nil {
		select {
		case <-p.gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if link == p.boom {
		panic("decoder bug")
	}
	if p.bad[link] {
		return nil, errDown
	}
	return image.NewRGBA(image.Rect(0, 0, 4, 3)), nil
}

type articles struct{}

func (articles) Article(context.Context, string) ([]story.Part, error) {
	return []story.Part{{Text: "The full text."}}, nil
}

// settings answers its feeds and sources off; saves land in saved when set.
type settings struct {
	own   []news.Feed
	off   []string
	err   error
	saved *[][]string
}

func (s settings) Read() (application.Settings, error) {
	return application.Settings{Own: s.own, SourcesOff: s.off}, s.err
}

func (s settings) SaveSourcesOff(off []string) error {
	if s.saved != nil {
		*s.saved = append(*s.saved, off)
	}
	return nil
}

type logger struct {
	mu    sync.Mutex
	lines []string
}

func (l *logger) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// rig is a running app: its screen, the waits it asked for and the ticks
// that end them; done is closed when Run returns.
type rig struct {
	screen *testkit.Screen
	waits  chan time.Duration
	ticks  chan time.Time
	done   chan struct{}
	cancel context.CancelFunc
	store  *store
}

// start runs the app on deps changed by each option.
func start(t *testing.T, options ...func(*Deps)) *rig {
	t.Helper()
	r := &rig{screen: testkit.NewScreen(geo.Layout), waits: make(chan time.Duration, 8), ticks: make(chan time.Time),
		done: make(chan struct{}), store: &store{}}
	d := Deps{
		Settings: settings{},
		Stories:  source{stories: map[string][]domain.Story{topFeed.URL: {storyOf("Fresh", false)}, sciFeed.URL: {storyOf("Fish", false)}}},
		Store:    r.store, Pictures: fakePictures{}, Articles: articles{}, StoryPictures: fakePictures{},
		Catalogue: sampleCatalogue,
		Local:     func(t time.Time) time.Time { return t.UTC() },
		Now:       func() time.Time { return now },
		Log:       &logger{},
		Painters:  Painters{Landscape: fakePainter{g: layout.Landscape}, Portrait: fakePainter{g: layout.Portrait}},
		Screen:    r.screen,
		After: func(d time.Duration) <-chan time.Time {
			r.waits <- d
			return r.ticks
		},
		Awake: (&testkit.Holds{}).Hold,
	}
	for _, o := range options {
		o(&d)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	t.Cleanup(cancel)
	go func() {
		New(d).Run(ctx)
		close(r.done)
	}()
	return r
}

// expect fails unless the next frame shown is want.
func (r *rig) expect(t *testing.T, want string) {
	t.Helper()
	if got := r.screen.Wait(t); got.Kind != want {
		t.Fatalf("frame %q, want %q", got.Kind, want)
	}
}

// refresh lets the first refresh happen, which waits for nothing.
func (r *rig) refresh(t *testing.T) {
	t.Helper()
	if d := <-r.waits; d != 0 {
		t.Fatalf("the first refresh waited %v", d)
	}
	r.ticks <- now
}

// ended fails unless Run returns.
func (r *rig) ended(t *testing.T) {
	t.Helper()
	select {
	case <-r.done:
	case <-time.After(testkit.WaitLimit):
		t.Fatal("the run did not end")
	}
}

// kept is an edition holding one story for the Top feed.
func kept(s domain.Story) domain.Edition {
	return domain.Edition{}.Next([]domain.Fetch{{URL: topFeed.URL, Stories: []domain.Story{s}}}, now.Add(-time.Hour))
}

func centre(r image.Rectangle) image.Point { return image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2) }
