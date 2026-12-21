package shot

import (
	"image"
	"image/color"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// TestRedactBlursAndMarks holds the redaction: the same size as the photo,
// a sharp pattern blurred to a blend in its corner and the black band of the
// label across its middle.
func TestRedactBlursAndMarks(t *testing.T) {
	t.Parallel()
	const w, h = 320, 200
	checks := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			if (x+y)%2 == 0 {
				checks.Set(x, y, theme.White)
			} else {
				checks.Set(x, y, theme.Black)
			}
		}
	}
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	got := redact(f, checks)
	if got.Bounds() != checks.Bounds() {
		t.Fatalf("bounds %v, want %v", got.Bounds(), checks.Bounds())
	}
	if c := got.RGBAAt(0, 0); c == color.RGBA(theme.White) || c == color.RGBA(theme.Black) {
		t.Errorf("corner %v is still sharp, want a blend", c)
	}
	if c := got.RGBAAt(0, h/2); c != color.RGBA(theme.Black) {
		t.Errorf("middle of the left edge %v, want the label's black band", c)
	}
}
