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
	if len(Landscape.Slots) != 6 || pictures(Landscape) != 4 {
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
func TestTabsAreSizedToTheirNamesOrSetInRows(t *testing.T) {
	t.Parallel()
	cells := Landscape.TabCells([]int{300, 100, 200})
	share := (Landscape.Tabs.Dx() - 600) / 3
	if cells[0].Dx() != 300+share || cells[1].Min.X != cells[0].Max.X || cells[2].Dx() != 200+share {
		t.Errorf("one row: %v", cells)
	}
	wide := Landscape.TabCells([]int{900, 900, 900})
	if wide[2].Min.Y == wide[0].Min.Y || wide[0].Dx() != wide[1].Dx() {
		t.Errorf("too wide for one row: %v", wide)
	}
	seven := make([]int, 7)
	rows := Portrait.TabCells(seven)
	if rows[3].Min.Y != rows[0].Min.Y || rows[4].Min.Y == rows[0].Min.Y || rows[4].Min.X != rows[0].Min.X {
		t.Errorf("portrait: %v", rows)
	}
	for _, r := range rows {
		if !r.In(Portrait.Tabs) {
			t.Errorf("portrait cell %v is outside the tab area", r)
		}
	}
	if Portrait.TabCells(nil) != nil {
		t.Error("no sections gave tabs")
	}
}
