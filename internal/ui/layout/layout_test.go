package layout

import (
	"image"
	"testing"
)

var layouts = map[string]Geometry{"landscape": Landscape, "portrait": Portrait}

// boxes are a page's places that must not overlap one another.
func boxes(g Geometry) map[string]image.Rectangle {
	out := map[string]image.Rectangle{"tabs": g.Tabs, "lead": g.Lead(), "menu": g.MenuControl}
	for i, s := range g.Slots {
		out["slot "+string(rune('1'+i))] = s.Box
	}
	return out
}

// FR-021: nothing overlaps and nothing lies outside the surface; every
// picture sits inside its slot; every rule lies on the page.
func TestEveryPlaceFitsThePageWithoutOverlapping(t *testing.T) {
	t.Parallel()
	for name, g := range layouts {
		page := image.Rect(0, 0, g.Width, g.Height)
		all := boxes(g)
		for a, ra := range all {
			if ra.Empty() || !ra.In(page) {
				t.Errorf("%s: %s %v is empty or off the page", name, a, ra)
			}
			for b, rb := range all {
				if a < b && ra.Overlaps(rb) {
					t.Errorf("%s: %s %v overlaps %s %v", name, a, ra, b, rb)
				}
			}
		}
		for i, s := range g.Slots {
			if !s.Picture.Empty() && !s.Picture.In(s.Box) {
				t.Errorf("%s: slot %d's picture %v is outside its box", name, i, s.Picture)
			}
		}
		for _, r := range g.Rules {
			if !r.From.In(page) || !r.To.In(page.Inset(-1)) {
				t.Errorf("%s: rule %v is off the page", name, r)
			}
		}
		if g.CreditsY >= g.Height || g.Margin+g.CreditsWidth > g.MenuControl.Min.X {
			t.Errorf("%s: the credits run into the menu or off the page", name)
		}
	}
}

// FR-007: six further stories in landscape, four in portrait; FR-008: the
// column stories have room for a picture.
func TestEachLayoutHoldsTheStoriesItsMockUpDraws(t *testing.T) {
	t.Parallel()
	pictures := func(g Geometry) int {
		n := 0
		for _, s := range g.Slots {
			if !s.Picture.Empty() {
				n++
			}
		}
		return n
	}
	if len(Landscape.Slots) != 5 || pictures(Landscape) != 3 {
		t.Errorf("landscape: %d slots, %d with pictures", len(Landscape.Slots), pictures(Landscape))
	}
	if len(Portrait.Slots) != 4 || pictures(Portrait) != 4 {
		t.Errorf("portrait: %d slots, %d with pictures", len(Portrait.Slots), pictures(Portrait))
	}
}

// NFR-LEGIBLE-001: no text on a section page under ReadingPx; the credits
// alone are the size the mock-ups give them.
func TestNoReadingTextIsSmallerThanTheReadingSize(t *testing.T) {
	t.Parallel()
	for name, px := range map[string]int{"subtitle": SubtitlePx, "date": DatePx, "tab": TabPx, "lead": LeadPx, "headline": HeadPx, "summary": SummaryPx} {
		if px < ReadingPx {
			t.Errorf("%s is %d px", name, px)
		}
	}
}

// FR-002: one row sizes each tab to its name, sharing the space left; names
// too wide for one row take equal cells in rows, as a layout of two rows does.
func TestTabsAreSizedToTheirNamesInEachRow(t *testing.T) {
	t.Parallel()
	for name, g := range map[string]Geometry{"landscape": Landscape, "portrait": Portrait} {
		widths := []int{300, 100, 200, 400, 150, 250, 120}
		cells := g.TabCells(widths)
		// Seven tabs in two rows: four in the first, three in the second.
		first, second := cells[:4], cells[4:]
		for _, row := range [][]image.Rectangle{first, second} {
			for i := 1; i < len(row); i++ {
				if row[i].Min.X != row[i-1].Max.X || row[i].Min.Y != row[0].Min.Y {
					t.Errorf("%s: the row's cells do not sit side by side: %v", name, row)
				}
			}
		}
		if second[0].Min.Y <= first[0].Max.Y || second[0].Min.X != g.Tabs.Min.X {
			t.Errorf("%s: the second row is not beneath the first: %v", name, cells)
		}
		share := (g.Tabs.Dx() - 300 - 100 - 200 - 400) / 4
		if first[0].Dx() != 300+share || first[1].Dx() != 100+share {
			t.Errorf("%s: a tab is not its width plus the row's share: %v", name, first)
		}
		for _, r := range cells {
			if !r.In(g.Tabs) {
				t.Errorf("%s: cell %v is outside the tab area", name, r)
			}
		}
		if g.TabCells(nil) != nil {
			t.Errorf("%s: no sections gave tabs", name)
		}
	}
}
