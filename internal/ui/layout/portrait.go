package layout

import (
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Portrait is the page of the portrait drawing, 1620 by 2160: the tabs in two
// rows, the lead's picture across the full width, then four stories in two
// columns of two, each with a small picture (FR-021).
var Portrait = portrait()

func portrait() Geometry {
	const (
		left, right = 40, 1580
		mid         = 810
		colWidth    = 740
		rightCol    = right - colWidth
		bottom      = 2020
	)
	return Geometry{
		Geometry: screens.For(surface.Portrait, MenuButtons),
		Margin:   left,
		NameY:    nameY, SubtitleY: subtitleY, DateY: dateY,
		Tabs:    rect(left, 295, right-left, 172),
		TabRows: 2,

		LeadPicture: rect(left, 497, right-left, 600),
		LeadText:    rect(left, 1102, right-left, 298),
		Slots: []Slot{
			slot(rect(left, 1425, colWidth, 287), 3, true),
			slot(rect(rightCol, 1425, colWidth, 287), 3, true),
			slot(rect(left, 1725, colWidth, bottom-1725), 3, true),
			slot(rect(rightCol, 1725, colWidth, bottom-1725), 3, true),
		},
		Rules: []Rule{
			rule(left, 198, right, 198, Thin),
			rule(left, 272, right, 272, Thick),
			rule(left, 280, right, 280, Thin),
			rule(left, 477, right, 477, Thick),
			rule(left, 1400, right, 1400, Thick),
			rule(mid, 1420, mid, bottom, Thin),
			rule(left, 1712, left+colWidth, 1712, Thin),
			rule(rightCol, 1712, right, 1712, Thin),
			rule(left, 2040, 1460, 2040, Thin),
		},
		CreditsY:     2115,
		CreditsWidth: 1460 - left,
		MenuControl:  rect(1484, 2044, 96, 76),
	}
}
