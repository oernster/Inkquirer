package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
)

// Picture is what a story's picture space holds when a page is drawn: the
// picture fitted to the space, else Pending while it is still being fetched,
// which keeps its space; neither means the story has none (FR-011).
type Picture struct {
	Image   image.Image
	Pending bool
}

// Pictures answers the picture a story has at hand for a space of a size.
type Pictures func(s domain.Story, size image.Point) Picture

// Page draws a section page (FR-001 to FR-011, FR-018, FR-021): the
// masthead, the tabs, the lead and the stories after it in their slots, the
// credits and the corner menu's button.
func (p *Painter) Page(v application.PageView, pics Pictures) *image.RGBA {
	c := p.newFrame()
	p.masthead(c, v)
	p.tabs(c, v.Tabs)
	for _, r := range p.g.Rules {
		c.Line(float64(r.From.X), float64(r.From.Y), float64(r.To.X), float64(r.To.Y), r.Width, theme.Black)
	}
	if v.Page.HasLead {
		p.lead(c, v.Page.Lead, pics)
	} else {
		c.Text(application.NoStories, p.g.LeadText.Min.X, p.g.LeadText.Min.Y+layout.LeadTop, layout.ReadingPx, false, theme.Black, canvas.Start)
	}
	for i, s := range v.Page.Further {
		if i < len(p.g.Slots) {
			p.further(c, s, p.g.Slots[i], pics)
		}
	}
	credits := text.FitWords(v.Credits, c.Fits(p.g.CreditsWidth, layout.CreditsPx, false))
	if v.Credits != "" {
		c.Text(credits, p.g.Margin, p.g.CreditsY, layout.CreditsPx, false, theme.Black, canvas.Start)
	}
	screens.MenuControl(c, p.g.MenuControl)
	return c.Img
}

// Tabs are where the tabs sit on the page, a tap on one choosing its section
// (FR-003): sized to their names, measured in bold so marking one moves none.
func (p *Painter) Tabs(tabs []application.Tab) []image.Rectangle {
	c := canvas.New(p.fonts, 1, 1)
	widths := make([]int, len(tabs))
	for i, t := range tabs {
		widths[i] = c.TextWidth(t.Name, layout.TabPx, true)
	}
	return p.g.TabCells(widths)
}

func (p *Painter) masthead(c canvas.Canvas, v application.PageView) {
	name := screens.BannerLine{Text: v.Name, Y: p.g.NameY, Px: layout.NamePx, Style: canvas.SerifBold}
	subtitle := screens.BannerLine{Text: v.Subtitle, Y: p.g.SubtitleY, Px: layout.SubtitlePx, Style: canvas.SerifItalic}
	for _, l := range []screens.BannerLine{name, subtitle} {
		c.StyledText(l.Text, p.g.Width/2, l.Y, l.Px, l.Style, theme.Black, canvas.Middle)
	}
	// The app's mark sits at the top left, as tall as the name and subtitle,
	// on the page's margin (FR-001 amendment 1).
	if p.about.Mark != nil {
		c.Picture(p.about.Mark, screens.BannerLogo(c, p.about.Mark, p.g.Margin, name, subtitle))
	}
	c.Text(v.Date, p.g.Margin, p.g.DateY, layout.DatePx, false, theme.Black, canvas.Start)
	var updated color.Color = theme.Black
	if v.Stale {
		updated = theme.Stale
	}
	c.Text(v.Updated, p.g.Width-p.g.Margin, p.g.DateY, layout.DatePx, false, updated, canvas.End)
}

func (p *Painter) tabs(c canvas.Canvas, tabs []application.Tab) {
	for i, cell := range p.Tabs(tabs) {
		name := text.FitWords(tabs[i].Name, c.Fits(cell.Dx(), layout.TabPx, true))
		mid := cell.Min.X + cell.Dx()/2
		y := cell.Min.Y + layout.TabBaseline
		if tabs[i].Marked {
			c.Fill(cell, theme.Black)
			c.Text(name, mid, y, layout.TabPx, true, theme.White, canvas.Middle)
			continue
		}
		c.Text(name, mid, y, layout.TabPx, false, theme.Black, canvas.Middle)
	}
}

// lead draws the lead story: its picture across the lead's space, its
// headline in the largest type and its summary beneath (FR-006); without a
// picture its text takes the picture's space too (FR-011).
func (p *Painter) lead(c canvas.Canvas, s domain.Story, pics Pictures) {
	box := p.g.LeadText
	pic := pics(s, p.g.LeadPicture.Size())
	switch {
	case pic.Image != nil:
		c.Picture(pic.Image, p.g.LeadPicture)
	case !pic.Pending:
		box = p.g.Lead()
	}
	p.text(c, s, box, layout.LeadLines, layout.LeadPx, layout.LeadStep, layout.LeadTop, image.Rectangle{})
	p.publisher(c, s.Publisher, p.g.LeadPicture.Min)
}

// publisherMargin is the white either side of a publisher's name where it
// breaks the rule above its story.
const publisherMargin = 10

// publisher names where a story comes from at at, the top left of its space,
// on a white strip that breaks the rule above it (amendment 6).
func (p *Painter) publisher(c canvas.Canvas, name string, at image.Point) {
	if name == "" {
		return
	}
	w := c.TextWidth(name, layout.PublisherPx, true)
	c.Fill(image.Rect(at.X-publisherMargin, at.Y-layout.PublisherPx, at.X+w+publisherMargin, at.Y), theme.White)
	c.Text(name, at.X, at.Y, layout.PublisherPx, true, theme.Black, canvas.Start)
}

// further draws a story in its slot: its headline beside its picture where
// the slot has room for one (FR-008), its summary beneath.
func (p *Painter) further(c canvas.Canvas, s domain.Story, slot layout.Slot, pics Pictures) {
	var beside image.Rectangle
	if !slot.Picture.Empty() {
		pic := pics(s, slot.Picture.Size())
		if pic.Image != nil {
			c.Picture(pic.Image, slot.Picture)
		}
		if pic.Image != nil || pic.Pending {
			beside = slot.Picture
		}
	}
	p.text(c, s, slot.Box, slot.Lines, layout.HeadPx, layout.HeadStep, layout.HeadTop, beside)
	p.publisher(c, s.Publisher, slot.Box.Min)
}

// text draws a headline of at most lines lines in serif, its first baseline
// top below the box's top and narrowed beside a picture, then in sans as much
// of the summary as fits the box below both (FR-007: no line cut through).
func (p *Painter) text(c canvas.Canvas, s domain.Story, box image.Rectangle, lines, px, step, top int, beside image.Rectangle) {
	width := box.Dx()
	if !beside.Empty() {
		width = beside.Min.X - layout.PictureGap - box.Min.X
	}
	y := box.Min.Y + top
	head := text.WrapWords(s.Title, c.StyledFits(width, px, canvas.SerifBold), lines)
	for i, line := range head {
		c.StyledText(line, box.Min.X, y+i*step, px, canvas.SerifBold, theme.Black, canvas.Start)
	}
	y += (len(head)-1)*step + layout.SummaryGap
	if !beside.Empty() {
		y = max(y, beside.Max.Y+layout.SummaryPx)
	}
	room := (box.Max.Y-layout.Foot-y)/layout.SummaryStep + 1
	if room < 1 || s.Description == "" {
		return
	}
	for i, line := range text.WrapWords(s.Description, c.Fits(box.Dx(), layout.SummaryPx, false), room) {
		c.Text(line, box.Min.X, y+i*layout.SummaryStep, layout.SummaryPx, false, theme.Black, canvas.Start)
	}
}
