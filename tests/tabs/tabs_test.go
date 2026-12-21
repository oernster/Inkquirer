// Package tabs checks the real catalogue against the page's tabs: a check
// the UI's own tests cannot make, since the UI never reads an adapter.
package tabs

import (
	"testing"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
	"inkquirer/internal/ui/layout"
	"inkquirer/internal/ui/paint"
)

// FR-025: every source of the real catalogue, with My feeds, is named whole
// on its button of the sources screen, in both layouts.
func TestEverySourceNameFitsItsButton(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	measure := canvas.New(fonts, 1, 1)
	own := []news.Feed{{Name: "Mine", URL: "https://example.com/feed"}}
	names := application.LoadSources(application.Settings{Own: own}, feeds.Catalogue, nil).Names
	px := screens.ChoicePxFor(len(names))
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		buttons := g.ChoiceButtons(len(names))
		if len(buttons) != len(names)+1 {
			t.Fatalf("%s: %d buttons for %d sources and Back", g.Layout, len(buttons), len(names))
		}
		for i, name := range names {
			if w, space := measure.TextWidth(name, px, true), screens.ToggleLabelSpace(buttons[i]); w > space.Dx() {
				t.Errorf("%s: %q is %d px in %d px", g.Layout, name, w, space.Dx())
			}
		}
	}
}

// FR-002, FR-019, FR-021: every section name of the real catalogue fits its
// tab whole, with the owner's feeds or without, in both layouts; landscape
// keeps one row.
func TestEveryTabNameFitsItsCell(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	measure := canvas.New(fonts, 1, 1)
	own := []news.Feed{{Name: "Mine", URL: "https://example.com/feed"}}
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p, err := paint.New(g, screens.About{})
		if err != nil {
			t.Fatal(err)
		}
		for _, mine := range [][]news.Feed{nil, own} {
			var tabs []application.Tab
			for _, c := range catalogue.Categories(mine, feeds.Catalogue) {
				tabs = append(tabs, application.Tab{Name: c.Name})
			}
			cells := p.Tabs(tabs)
			for i, cell := range cells {
				if w := measure.TextWidth(tabs[i].Name, layout.TabPx, true); w > cell.Dx() {
					t.Errorf("%s: %q is %d px in a %d px cell", g.Layout, tabs[i].Name, w, cell.Dx())
				}
				if g.TabRows == 1 && cell.Min.Y != cells[0].Min.Y {
					t.Errorf("%s: %q left the one row", g.Layout, tabs[i].Name)
				}
			}
		}
	}
}
