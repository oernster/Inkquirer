// Package tabs checks the real catalogue against the page's tabs: a check
// the UI's own tests cannot make, since the UI never reads an adapter.
package tabs

import (
	"testing"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/ui/canvas"

	"inkquirer/internal/application"
	"inkquirer/internal/ui/layout"
	"inkquirer/internal/ui/paint"
)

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
		p, err := paint.New(g)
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
