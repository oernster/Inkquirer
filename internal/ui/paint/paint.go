// Package paint draws the newspaper's frames in one layout's geometry: the
// section page and the fault screen; the menu and a story page come through
// the shared screens. It places what the application worded; it words nothing
// itself but its own buttons.
package paint

import (
	"image"
	"slices"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
	"inkquirer/internal/ui/layout"
)

// StoryBackLabel is a story page's way back (FR-013).
const StoryBackLabel = "Back to the paper"

// menuButtons are the menu's buttons in their places (FR-017) but for the last, Close,
// which menuLabels names after the app.
var menuButtons = []string{
	layout.MenuSources: application.SourcesTitle, layout.MenuAbout: screens.AboutLabel, layout.MenuLicence: screens.LicenceLabel,
	layout.MenuBack: screens.BackLabel,
}

// menuLabels are the menu's buttons in their places, Close naming the app.
func (p *Painter) menuLabels() []string {
	return append(slices.Clone(menuButtons), screens.CloseLabel(p.about.Title))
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
func (p *Painter) Menu(under *image.RGBA) *image.RGBA { return p.screens.Menu(under, p.menuLabels()) }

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
	return p.screens.Fault(title, detail, p.g.MenuControl)
}

// newFrame starts a white frame the size of the painter's layout.
func (p *Painter) newFrame() canvas.Canvas { return canvas.NewWhite(p.fonts, p.g.Width, p.g.Height) }
