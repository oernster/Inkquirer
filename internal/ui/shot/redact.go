package shot

import (
	"image"

	"golang.org/x/image/draw"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// A story's photo belongs to its publisher, so the published pictures never
// show one as it is: each is blurred past recognition and marked across its
// middle (the owner's choice).
const (
	redactedLabel = "REDACTED"
	// blurCells: the photo is shrunk until its longer side is this many
	// pixels, then drawn back at full size, which blurs it. A fixed size
	// rather than a fraction: a fraction left the large lead photo's face
	// recognisable while the small ones were not.
	blurCells = 12
	// labelShare: the label is at most this fraction of the photo's height.
	labelShare = 4
	// labelPadShare: the band reaches beyond the label by its size over this.
	labelPadShare = 4
)

// redact answers img blurred, with the label on a band across its middle.
func redact(f *canvas.Fonts, img image.Image) *image.RGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	long := max(w, h, 1)
	small := image.NewRGBA(image.Rect(0, 0, max(1, w*blurCells/long), max(1, h*blurCells/long)))
	draw.ApproxBiLinear.Scale(small, small.Bounds(), img, b, draw.Src, nil)
	c := canvas.New(f, w, h)
	c.Picture(small, image.Rect(0, 0, w, h))

	size := h / labelShare
	for size > 1 && !c.Fits(w, size, true)(redactedLabel) {
		size--
	}
	pad := size / labelPadShare
	ascent, descent := c.TextHeight(size, true)
	baseline := h/2 + (ascent-descent)/2
	c.Fill(image.Rect(0, baseline-ascent-pad, w, baseline+descent+pad), theme.Black)
	c.Text(redactedLabel, w/2, baseline, size, true, theme.White, canvas.Middle)
	return c.Img
}
