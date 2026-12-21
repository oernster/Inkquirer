package paint

import (
	"fmt"
	"image"
	"image/color"
	"inkquirer"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"testing"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/application/stamp"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/testkit"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
)

var layouts = map[string]layout.Geometry{"landscape": layout.Landscape, "portrait": layout.Portrait}

// appAbout is the app's About from its own manifest and logo, as main
// reads it.
func appAbout(t *testing.T) screens.About {
	t.Helper()
	a, err := screens.NewAbout(inkquirer.Manifest, inkquirer.Logo)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func painterIn(t *testing.T, g layout.Geometry) *Painter {
	t.Helper()
	p, err := New(g, appAbout(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return p
}

// samplePicture is a generated picture: a sky over a field with a dark
// frame, 1536 by 864 like a BBC lead.
func samplePicture() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 1536, 864))
	for y := range 864 {
		for x := range 1536 {
			c := color.RGBA{uint8(90 + x/16), uint8(140 + y/12), 220, 0xff}
			if y > 560 {
				c = color.RGBA{60, uint8(120 + x/24), 50, 0xff}
			}
			if x < 12 || y < 12 || x >= 1524 || y >= 852 {
				c = color.RGBA{20, 20, 20, 0xff}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

var picture = samplePicture()

// sampleStory is story n of a sample section, with a picture or none.
func sampleStory(n int, withPicture bool) domain.Story {
	titles := []string{
		"Council approves plan for a new library beside the river after a long consultation",
		"Rail line reopens",
		"Researchers describe a small fish that walks along the sea floor on its fins",
		"Market closes higher",
		"Village hall restored by volunteers over three winters",
		"A short one",
		"Weather turns colder at the weekend with frost expected in the north",
	}
	s := domain.Story{
		Headline: news.Headline{
			Title:       titles[n%len(titles)],
			Description: "Sample summary text that runs on for several lines so the page shows how much of it fits beneath the headline before it is cut short.",
			Link:        fmt.Sprintf("https://example.com/story/%d", n),
		},
		Publisher: []string{"Sample Press", "Example News"}[n%2],
	}
	if withPicture {
		s.Pictures = []domain.Offer{{URL: fmt.Sprintf("https://example.com/picture/%d.jpg", n), Width: 1536}}
	}
	return s
}

// sampleCatalogue names seven sample sections; the UI never reads the real
// catalogue, an adapter's (tests/tabs checks that its names fit).
var sampleCatalogue = func() []news.Category {
	var out []news.Category
	for _, name := range []string{"Top stories", "UK", "World", "Technology", "Science", "Sport", "Business"} {
		out = append(out, news.Category{Name: name})
	}
	return out
}()

// sampleView is a section page of a sample edition: tabs from the sample
// catalogue, the first marked unless own is set, which adds "My feeds" and
// marks Science.
func sampleView(withPictures, stale, own bool) application.PageView {
	sections := catalogue.Categories(nil, sampleCatalogue)
	marked := 0
	if own {
		sections = catalogue.Categories([]news.Feed{{Name: "Mine", URL: "https://example.com/feed"}}, sampleCatalogue)
		marked = 5
	}
	v := application.PageView{
		Name: application.Name, Subtitle: application.Subtitle,
		Date: "Monday 21 December 2026", Updated: stamp.UpdatedPrefix + "07:15", Stale: stale,
	}
	for i, c := range sections {
		v.Tabs = append(v.Tabs, application.Tab{Name: c.Name, Marked: i == marked})
	}
	v.Page = domain.Page{Lead: sampleStory(0, withPictures), HasLead: true}
	for i := 1; i <= len(layout.Landscape.Slots); i++ {
		v.Page.Further = append(v.Page.Further, sampleStory(i, withPictures && i != 3))
	}
	v.Credits = application.CreditsPrefix + "Sample Press, Example News" + application.CreditsSuffix
	return v
}

// atHand has every offered picture fetched; a story offering none has none.
func atHand(s domain.Story, size image.Point) Picture {
	if !s.HasPicture() {
		return Picture{}
	}
	return Picture{Image: Fit(picture, size)}
}

func pending(s domain.Story, _ image.Point) Picture { return Picture{Pending: s.HasPicture()} }
func none(domain.Story, image.Point) Picture        { return Picture{} }

// FR-001 to FR-011, FR-018, FR-021: a section page in each layout, inspected
// against its mock-up.
func TestASectionPageMatchesItsGolden(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		testkit.Golden(t, "page-"+name, p.Page(sampleView(true, false, false), atHand))
		testkit.Golden(t, "page-"+name+"-text-only", p.Page(sampleView(false, false, false), none))
		testkit.Golden(t, "page-"+name+"-pending", p.Page(sampleView(true, false, false), pending))
	}
	stale := sampleView(true, true, true)
	testkit.Golden(t, "page-portrait-stale-own", painterIn(t, layout.Portrait).Page(stale, atHand))
	empty := application.PageView{Name: application.Name, Subtitle: application.Subtitle,
		Date: "Monday 21 December 2026", Updated: stamp.NotUpdated, Tabs: sampleView(false, false, false).Tabs}
	testkit.Golden(t, "page-landscape-empty", painterIn(t, layout.Landscape).Page(empty, none))
}

// FR-017, FR-012: the menu and a story page are the shared screens, with the
// paper's own labels.
func TestTheMenuStoryAndFaultMatchTheirGoldens(t *testing.T) {
	p := painterIn(t, layout.Landscape)
	testkit.Golden(t, "menu", p.Menu())
	v := story.View{Title: sampleStory(2, false).Title, Published: "Monday 21 December 2026 07:00",
		Body: []story.Block{{Text: sampleStory(2, false).Description}, {Picture: picture, Caption: "A generated picture."}}}
	testkit.Golden(t, "story", p.Story(v, 0))
	if p.StoryPages(v) < 1 {
		t.Error("a story has no pages")
	}
	testkit.Golden(t, "fault", p.Fault("The newspaper hit a problem", "Sample detail of what went wrong, long enough to wrap onto a second line of the fault screen."))
	if got := p.Choices("Title", []string{"One"}, 0); got.Rect.Dx() != layout.Landscape.Width {
		t.Errorf("choices drawn %v", got.Rect)
	}
	if p.Shared().Layout != layout.Landscape.Layout || p.Geometry().Width != layout.Landscape.Width {
		t.Error("a painter answered another layout")
	}
}

// FR-025, FR-027: the sources screen in both layouts, the catalogue's
// publishers then the owner's feeds, one turned off and the refusal said.
func TestTheSourcesScreenMatchesItsGoldens(t *testing.T) {
	// The catalogue's sources with My feeds: more than the large grid holds.
	labels := []string{"BBC", "The Guardian", "The Independent", "The i Paper", "Metro", "The Mirror",
		"The Standard", "NPR", "Wired", "New Scientist", "NASA", catalogue.OwnFeeds}
	on := make([]bool, len(labels))
	for i := range on {
		on[i] = i != 1
	}
	for name, g := range layouts {
		testkit.Golden(t, "sources-"+name, painterIn(t, g).Toggles(application.SourcesTitle, labels, on, application.KeepOneNote))
	}
}

// A picture is cut to its space's shape about its centre: a picture four
// columns wide fitted to a square keeps its two middle columns.
func TestAPictureIsCroppedAboutItsCentre(t *testing.T) {
	t.Parallel()
	cols := []color.RGBA{{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {255, 255, 0, 255}}
	wide := image.NewRGBA(image.Rect(0, 0, 400, 100))
	for x := range 400 {
		for y := range 100 {
			wide.Set(x, y, cols[x/100])
		}
	}
	got := Fit(wide, image.Pt(100, 100))
	if l, r := got.RGBAAt(5, 50), got.RGBAAt(94, 50); l.G < 200 || r.B < 200 {
		t.Errorf("kept %v at the left and %v at the right", l, r)
	}
	tall := Fit(image.NewRGBA(image.Rect(0, 0, 100, 400)), image.Pt(200, 100))
	if tall.Rect.Size() != image.Pt(200, 100) {
		t.Errorf("a tall picture fitted to %v", tall.Rect)
	}
	if blank := Fit(image.NewRGBA(image.Rectangle{}), image.Pt(10, 10)); blank.RGBAAt(5, 5) != (color.RGBA{255, 255, 255, 255}) {
		t.Error("an empty picture was not white")
	}
}

// A page is drawn the same way twice: nothing on it reads the clock.
func TestAPageIsTheSameEachTimeItIsDrawn(t *testing.T) {
	p := painterIn(t, layout.Landscape)
	v := sampleView(false, false, false)
	if a, b := p.Page(v, none), p.Page(v, none); string(a.Pix) != string(b.Pix) {
		t.Error("the same page drew differently")
	}
}

// TestEveryMenuLabelFitsItsButton checks, in both layouts, that each of the
// menu's labels, Close with the app's name among them, is narrower than its
// button (FR-017 amendment 10).
func TestEveryMenuLabelFitsItsButton(t *testing.T) {
	for name, g := range layouts {
		p := painterIn(t, g)
		c := canvas.New(p.fonts, 1, 1)
		for i, label := range p.menuLabels() {
			if w, r := c.TextWidth(label, screens.MenuPx, true), g.Menu[i]; w >= r.Dx() {
				t.Errorf("%s: %q is %d wide in a %d button", name, label, w, r.Dx())
			}
		}
	}
}
