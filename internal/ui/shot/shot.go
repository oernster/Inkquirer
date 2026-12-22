// Package shot draws the newspaper's front page once from today's edition in
// both layouts: the pictures in the README and on the project site, written
// by cmd/screenshot.
package shot

import (
	"context"
	"errors"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
	"inkquirer/internal/ui/paint"
)

// Shot is one picture and the file name it is saved under.
type Shot struct {
	Name  string
	Image *image.RGBA
}

// Deps are what a shot needs: the app's own ports.
type Deps struct {
	Stories   application.StorySource
	Store     application.EditionStore
	Pictures  story.Pictures
	Catalogue []news.Category
	Local     story.Local
	Now       time.Time
	Log       logging.Logger
	// About is the app's, for the mark on the masthead.
	About screens.About
	// Section names the section drawn; none draws the front page.
	Section string
	// Off are the sources left out, by name, as the settings file holds them.
	Off []string
}

// ErrNoSection is a section named for a shot that the sources on do not
// have.
var ErrNoSection = errors.New("no such section")

// pick is the section named name among sections: the front page for no
// name, ErrNoSection for one not there.
func pick(sections []news.Category, name string) (int, error) {
	if name == "" {
		return application.FrontPage(sections), nil
	}
	for i, s := range sections {
		if s.Name == name {
			return i, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrNoSection, name)
}

// Draw fetches the edition over every source on, then paints the section
// named (the front page when none is) in the landscape layout and the portrait
// one, in that order, each with its stories' pictures fetched for their spaces
// and redacted.
func Draw(ctx context.Context, d Deps) ([]Shot, error) {
	sections := application.LoadSources(application.Settings{SourcesOff: d.Off}, d.Catalogue, d.Log).Sections()
	at, err := pick(sections, d.Section)
	if err != nil {
		return nil, err
	}
	ed := application.Refresh(ctx, d.Stories, d.Store, d.Log, sections, domain.Edition{}, d.Now)
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []Shot
	for _, l := range []struct {
		name string
		g    layout.Geometry
	}{{"inkquirer-landscape.png", layout.Landscape}, {"inkquirer-portrait.png", layout.Portrait}} {
		p, err := paint.New(l.g, d.About)
		if err != nil {
			return nil, err
		}
		v := application.ComposePage(ed, sections, at, len(l.g.Slots), d.Local, d.Now)
		fitted := map[string]image.Image{}
		fetch := func(s domain.Story, space image.Rectangle) {
			if !s.HasPicture() || space.Empty() {
				return
			}
			if img, ok := application.Picture(ctx, d.Pictures, d.Log, s, space.Dx()); ok {
				fitted[s.Title] = redact(fonts, canvas.Fit(img, space.Size()))
			}
		}
		if v.Page.HasLead {
			fetch(v.Page.Lead, l.g.LeadPicture)
		}
		for n, s := range v.Page.Further {
			if n < len(l.g.Slots) {
				fetch(s, l.g.Slots[n].Picture)
			}
		}
		page := p.Page(v, func(s domain.Story, _ image.Point) paint.Picture {
			return paint.Picture{Image: fitted[s.Title]}
		})
		out = append(out, Shot{Name: l.name, Image: page})
	}
	return out, nil
}
