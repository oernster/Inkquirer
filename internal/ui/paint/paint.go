// Package paint draws the newspaper's frames in one layout's geometry: the
// section page and the fault screen; the menu and a story page come through
// the shared screens. It places what the application worded; it words nothing
// itself but its own buttons.
package paint

import (
	"image"
	"image/draw"
	"slices"

	xdraw "golang.org/x/image/draw"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkquirer/internal/application"
	"inkquirer/internal/ui/layout"
)

// StoryBackLabel is a story page's way back (FR-013).
const StoryBackLabel = "Back to the paper"

// menuButtons are the menu's buttons in their places (FR-017); Close is
// named by menuLabels.
var menuButtons = []string{
	layout.MenuSources: application.SourcesTitle, layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel,
	layout.MenuBack: screens.BackLabel,
}

// menuLabels are the menu's buttons in their places, Close naming the app.
func (p *Painter) menuLabels() []string {
	labels := slices.Clone(menuButtons)
	labels[layout.MenuClose] = screens.CloseLabel(p.about.Title)
	return labels
}

// Painter draws frames in one layout's geometry. It parses the embedded fonts
// once and keeps the faces it has made.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	about   screens.About // the app's name for Close; its mark for the masthead
}

// New parses the embedded fonts for a painter drawing in g, its menu's
// Close button naming the app about describes and its masthead carrying
// the app's mark. A failure is a build defect,
// since the font files are part of the binary.
func New(g layout.Geometry, about screens.About) (*Painter, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	return &Painter{g: g, fonts: fonts, screens: screens.NewPainter(g.Geometry, fonts), about: about}, nil
}

// Geometry is the layout this painter draws in, which taps on its frames are
// read against.
func (p *Painter) Geometry() layout.Geometry { return p.g }

// Shared is where the shared screens' parts sit in this painter's layout.
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }

// Menu draws the corner menu (FR-017).
func (p *Painter) Menu() *image.RGBA { return p.screens.Menu(p.menuLabels()) }

// About draws the About screen (FR-017 amendment 8).
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list screen. The newspaper shows none; the shared
// screens' drawer offers it all the same.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Toggles draws the sources screen (FR-025).
func (p *Painter) Toggles(title string, labels []string, on []bool, note string) *image.RGBA {
	return p.screens.Toggles(title, labels, on, note)
}

// Story draws a story page, its way back naming the paper (FR-012, FR-013).
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, StoryBackLabel)
}

// Licence draws a page of the licence, whose Back goes back to the menu
// (FR-017 amendment 8).
func (p *Painter) Licence(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

// StoryPages is how many pages a story takes in this layout.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Fault draws a screen that states a problem in words, so a failure is never
// a blank or frozen page. The menu button stays, so the paper can be closed.
func (p *Painter) Fault(title, detail string) *image.RGBA {
	c := p.newFrame()
	mid := p.g.Width / 2
	c.Text(title, mid, layout.FaultTitleY, layout.FaultPx, true, theme.Black, canvas.Middle)
	lines := text.WrapWords(detail, c.Fits(p.g.Width-2*p.g.Margin, layout.ReadingPx, false), layout.FaultLines)
	for i, line := range lines {
		c.Text(line, mid, layout.FaultTitleY+(i+2)*layout.SummaryStep, layout.ReadingPx, false, theme.Black, canvas.Middle)
	}
	screens.MenuControl(c, p.g.MenuControl)
	return c.Img
}

// newFrame starts a white frame the size of the painter's layout.
func (p *Painter) newFrame() canvas.Canvas { return canvas.NewWhite(p.fonts, p.g.Width, p.g.Height) }

// Fit is img cut to size's shape about its centre and scaled to size: a
// picture filling its space on the page, as a newspaper crops one. An empty
// picture gives a white one.
func Fit(img image.Image, size image.Point) *image.RGBA {
	out := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(out, out.Bounds(), image.NewUniform(theme.White), image.Point{}, draw.Src)
	b := img.Bounds()
	if b.Empty() || size.X <= 0 || size.Y <= 0 {
		return out
	}
	crop := b
	if b.Dx()*size.Y > b.Dy()*size.X {
		w := b.Dy() * size.X / size.Y
		crop = image.Rect(b.Min.X+(b.Dx()-w)/2, b.Min.Y, b.Min.X+(b.Dx()-w)/2+w, b.Max.Y)
	} else {
		h := b.Dx() * size.Y / size.X
		crop = image.Rect(b.Min.X, b.Min.Y+(b.Dy()-h)/2, b.Max.X, b.Min.Y+(b.Dy()-h)/2+h)
	}
	xdraw.BiLinear.Scale(out, out.Bounds(), img, crop, draw.Over, nil)
	return out
}
