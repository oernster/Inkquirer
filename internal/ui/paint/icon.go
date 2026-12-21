package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// IconMark is the masthead the launcher icon carries: the start of the
// paper's name, short enough to read at launcher size.
const IconMark = "Ink"

// The icon's drawing, each as a share of its side: a front page on a
// transparent ground, its masthead, a rule, a picture with lines of text
// beside it and lines across the foot.
const (
	iconMargin     = 0.08
	iconBorder     = 0.012
	iconMarkPx     = 0.24
	iconMarkY      = 0.33
	iconRuleY      = 0.39
	iconRule       = 0.02
	iconBodyTop    = 0.46
	iconPictureW   = 0.36
	iconPictureH   = 0.24
	iconColumnGap  = 0.05
	iconLine       = 0.022
	iconLineStep   = 0.08
	iconFootTop    = 0.78
	iconColumnRows = 3
	iconFootRows   = 2
)

// Icon is the AppLoad launcher icon at size by size pixels.
func (p *Painter) Icon(size int) *image.RGBA {
	c := canvas.New(p.fonts, size, size)
	s := float64(size)
	at := func(share float64) int { return int(share * s) }
	page := image.Rect(at(iconMargin), at(iconMargin), size-at(iconMargin), size-at(iconMargin))
	c.Fill(page, theme.Black)
	c.Fill(page.Inset(at(iconBorder)), theme.White)
	inner := page.Inset(at(iconBorder) + at(iconColumnGap))
	c.StyledText(IconMark, size/2, at(iconMarkY), at(iconMarkPx), canvas.SerifBold, theme.Black, canvas.Middle)
	c.Line(float64(inner.Min.X), iconRuleY*s, float64(inner.Max.X), iconRuleY*s, iconRule*s, theme.Black)
	picture := image.Rect(inner.Min.X, at(iconBodyTop), inner.Min.X+at(iconPictureW), at(iconBodyTop)+at(iconPictureH))
	c.Fill(picture, theme.Red)
	lines := func(from, to int, top float64, rows int) {
		for i := range rows {
			y := (top + iconLine + float64(i)*iconLineStep) * s
			c.Line(float64(from), y, float64(to), y, iconLine*s, theme.Black)
		}
	}
	lines(picture.Max.X+at(iconColumnGap), inner.Max.X, iconBodyTop, iconColumnRows)
	lines(inner.Min.X, inner.Max.X, iconFootTop, iconFootRows)
	return c.Img
}
