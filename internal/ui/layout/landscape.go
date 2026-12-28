package layout

import (
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Landscape is the page of the landscape drawing, 2160 by 1620, as amendment 5
// changed it: the tabs in two rows, the lead on the left with two stories
// under it, three stories in a right-hand column, each with a small picture
// (FR-007, FR-008).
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
		tabsRule    = 477
		leadTop     = tabsRule + 20
		leadFoot    = 925 // the lead's text starts 7 below it, at 932
		// The right-hand column: three equal stories from colTop, each
		// parted from the next by a rule with colGap either side.
		colTop    = tabsRule + 25
		colGap    = 8
		colStory  = (bottom - colTop - 4*colGap) / 3
		colSecond = colTop + colStory + 2*colGap
		colThird  = colSecond + colStory + 2*colGap
	)
	return Geometry{
		Geometry: screens.For(surface.Landscape, MenuButtons),
		Margin:   left,
		NameY:    nameY, SubtitleY: subtitleY, DateY: dateY,
		Tabs:    rect(left, 295, right-left, 172),
		TabRows: 2,

		LeadPicture: rect(left, leadTop, leadRight-left, leadFoot-leadTop),
		LeadText:    rect(left, 932, leadRight-left, 303),
		Slots: []Slot{
			slot(rect(left, 1255, 600, bottom-1255), 2, false),
			slot(rect(680, 1255, 600, bottom-1255), 2, false),
			slot(rect(colLeft, colTop, colWidth, colStory), 3, true),
			slot(rect(colLeft, colSecond, colWidth, colStory), 3, true),
			slot(rect(colLeft, colThird, colWidth, bottom-colThird), 3, true),
		},
		Rules: []Rule{
			rule(left, 198, right, 198, Thin),
			rule(left, 272, right, 272, Thick),
			rule(left, 280, right, 280, Thin),
			rule(left, tabsRule, right, tabsRule, Thick),
			rule(left, 1235, leadRight, 1235, Thin),
			rule(underRule, 1255, underRule, bottom, Thin),
			rule(colRule, leadTop, colRule, bottom, Thin),
			rule(colLeft, colSecond-colGap, right, colSecond-colGap, Thin),
			rule(colLeft, colThird-colGap, right, colThird-colGap, Thin),
			rule(left, 1500, 2000, 1500, Thin),
		},
		CreditsY:     1575,
		CreditsWidth: 2000 - left,
		MenuControl:  rect(2024, 1504, 96, 76),
	}
}
