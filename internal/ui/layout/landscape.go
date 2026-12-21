package layout

import (
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Landscape is the page of LAYOUT-MOCKUP.svg, 2160 by 1620: the lead on the
// left with two stories under it, four stories in a right-hand column, each
// with a small picture (FR-007, FR-008).
var Landscape = landscape()

func landscape() Geometry {
	const (
		left, right = 40, 2120
		colRule     = 1310
		leadRight   = 1280
		underRule   = 660
		colLeft     = 1340
		colWidth    = right - colLeft
		bottom      = 1475
	)
	return Geometry{
		Geometry: screens.For(surface.Landscape, MenuButtons),
		Margin:   left,
		NameY:    nameY, SubtitleY: subtitleY, DateY: dateY,
		Tabs:    rect(left, 295, right-left, 80),
		TabRows: 1,

		LeadPicture: rect(left, 405, leadRight-left, 520),
		LeadText:    rect(left, 932, leadRight-left, 303),
		Slots: []Slot{
			slot(rect(left, 1255, 600, bottom-1255), 2, false),
			slot(rect(680, 1255, 600, bottom-1255), 2, false),
			slot(rect(colLeft, 410, colWidth, 262), 3, true),
			slot(rect(colLeft, 680, colWidth, 262), 3, true),
			slot(rect(colLeft, 950, colWidth, 262), 3, true),
			slot(rect(colLeft, 1220, colWidth, bottom-1220), 3, true),
		},
		Rules: []Rule{
			rule(left, 198, right, 198, Thin),
			rule(left, 272, right, 272, Thick),
			rule(left, 280, right, 280, Thin),
			rule(left, 385, right, 385, Thick),
			rule(left, 1235, leadRight, 1235, Thin),
			rule(underRule, 1255, underRule, bottom, Thin),
			rule(colRule, 405, colRule, bottom, Thin),
			rule(colLeft, 672, right, 672, Thin),
			rule(colLeft, 942, right, 942, Thin),
			rule(colLeft, 1212, right, 1212, Thin),
			rule(left, 1500, 2000, 1500, Thin),
		},
		CreditsY:     1575,
		CreditsWidth: 2000 - left,
		MenuControl:  rect(2024, 1504, 96, 76),
	}
}
