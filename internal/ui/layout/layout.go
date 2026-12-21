// Package layout is the only home for a section page's geometry. Landscape
// is the page on LAYOUT-MOCKUP.svg, Portrait the one on PORTRAIT-MOCKUP.svg,
// both approved by the owner (FR-007, FR-021). The menu and story screens are
// the shared ones, whose geometry a Geometry embeds.
package layout

import (
	"image"

	"remarkablepro-common/ui/screens"
)

// The menu's buttons, top to bottom (FR-017): their places in Menu.
const (
	MenuSources = iota
	MenuAbout
	MenuLicence
	MenuClose
	MenuBack
	// MenuButtons is how many buttons the menu has.
	MenuButtons
)

// Text sizes in pixels and the distance between the baselines of two lines.
// Nothing on a section page is smaller than ReadingPx but the credits
// (NFR-LEGIBLE-001).
const (
	ReadingPx   = 52
	NamePx      = 110
	SubtitlePx  = ReadingPx
	DatePx      = ReadingPx
	TabPx       = ReadingPx
	LeadPx      = 68
	LeadStep    = 78
	HeadPx      = 56
	HeadStep    = 67
	SummaryPx   = ReadingPx
	SummaryStep = 62
	CreditsPx   = 30
	// PublisherPx names a story's publisher on the rule above it, the size
	// of the credits it repeats (amendment 6).
	PublisherPx = CreditsPx
	FaultPx     = 64
)

// The masthead's baselines, the same in both layouts. With the subtitle at
// ReadingPx they were moved up from the mock-ups' 121 and 186 so the
// subtitle's ink clears the name above it and the rule at 198 below.
const (
	nameY     = 107
	subtitleY = 179
	dateY     = 250
)

// The lead's headline takes at most LeadLines lines (FR-006).
const LeadLines = 2

// Where text sits in a story's box, as the mock-ups measure it: the first
// headline baseline LeadTop below the lead text's top, HeadTop below a
// slot's; the summary's first baseline SummaryGap below the last headline's;
// no baseline nearer the box's foot than Foot.
const (
	LeadTop    = 68
	HeadTop    = 50
	SummaryGap = 58
	Foot       = 20
)

// Line widths: a rule under the masthead and the tabs, a thin one elsewhere.
const (
	Thick = 3
	Thin  = 2
)

// PictureGap is the space between a story's text and the picture beside it.
const PictureGap = 20

// TabGap is the space between two rows of tabs and between their cells;
// TabBaseline is a tab name's baseline below its cell's top.
const (
	TabGap      = 12
	TabBaseline = 58
)

// FaultTitleY is the fault screen's title baseline; its detail follows at
// most FaultLines lines.
const (
	FaultTitleY = 600
	FaultLines  = 6
)

// Rule is a straight line across the page.
type Rule struct {
	From, To image.Point
	Width    float64
}

// Slot is where one further story goes (FR-007): its box, which a tap anywhere
// in opens the story (FR-012); at most Lines lines of headline; the place a
// picture is drawn, empty where the slot has no room for one (FR-008).
type Slot struct {
	Box     image.Rectangle
	Lines   int
	Picture image.Rectangle
}

// Geometry is every place on one layout's section page, in frame pixels.
// Baselines are the y of a line of text.
type Geometry struct {
	screens.Geometry

	// Margin is the left and right margin of the page.
	Margin int
	// The masthead's baselines: the name and subtitle, centred, then the
	// date and the time updated on one line.
	NameY, SubtitleY, DateY int
	// Tabs holds the section tabs in TabRows rows, each tab sized to its
	// name within its row.
	Tabs    image.Rectangle
	TabRows int
	// The lead's picture and its text beneath it; without a picture the text
	// takes both (FR-011).
	LeadPicture, LeadText image.Rectangle
	Slots                 []Slot
	// Rules are the page's fixed lines.
	Rules []Rule
	// CreditsY is the credits' baseline; CreditsWidth the room they have.
	CreditsY, CreditsWidth int
	// MenuControl is the corner menu's button (FR-017).
	MenuControl image.Rectangle
}

// Lead is the lead story's box: its picture and text, which a tap anywhere in
// opens (FR-012).
func (g Geometry) Lead() image.Rectangle { return g.LeadPicture.Union(g.LeadText) }

// TabCells places tabs of the given widths in the tab area's TabRows rows,
// the first rows taking one tab more where they do not divide evenly. In each
// row a tab takes its width plus an equal share of the row's space left over
// (FR-002, amendment 5).
func (g Geometry) TabCells(widths []int) []image.Rectangle {
	n := len(widths)
	if n == 0 {
		return nil
	}
	rows := min(g.TabRows, n)
	h := (g.Tabs.Dy() - (rows-1)*TabGap) / rows
	out := make([]image.Rectangle, 0, n)
	start := 0
	for row := range rows {
		count := (n - start + rows - row - 1) / (rows - row)
		out = append(out, g.tabRow(widths[start:start+count], g.Tabs.Min.Y+row*(h+TabGap), h)...)
		start += count
	}
	return out
}

// tabRow lays one row of tabs across the tab area at y, h high.
func (g Geometry) tabRow(widths []int, y, h int) []image.Rectangle {
	total := 0
	for _, w := range widths {
		total += w
	}
	share := (g.Tabs.Dx() - total) / len(widths)
	out := make([]image.Rectangle, len(widths))
	x := g.Tabs.Min.X
	for i, w := range widths {
		out[i] = screens.Rect(x, y, w+share, h)
		x += w + share
	}
	return out
}

func rule(x1, y1, x2, y2 int, width float64) Rule {
	return Rule{From: image.Pt(x1, y1), To: image.Pt(x2, y2), Width: width}
}

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// columnPicture is the size of a further story's picture (FR-008).
var columnPicture = image.Pt(200, 150)

// slot is a further story's box with its picture in the top right corner,
// or none.
func slot(box image.Rectangle, lines int, picture bool) Slot {
	s := Slot{Box: box, Lines: lines}
	if picture {
		s.Picture = rect(box.Max.X-columnPicture.X, box.Min.Y, columnPicture.X, columnPicture.Y)
	}
	return s
}
