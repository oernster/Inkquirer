package paint

import (
	"testing"

	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/ui/layout"
)

// The launcher icon matches its golden; its corners are transparent, so the
// launcher's own ground shows round the page.
func TestTheIconMatchesItsGoldenWithATransparentGround(t *testing.T) {
	img := painterIn(t, layout.Landscape).Icon(screens.IconSize)
	testkit.Golden(t, "icon", img)
	if img.Rect.Dx() != screens.IconSize || img.Rect.Dy() != screens.IconSize {
		t.Fatalf("icon is %v", img.Rect)
	}
	for _, p := range [][2]int{{0, 0}, {screens.IconSize - 1, 0}, {0, screens.IconSize - 1}, {screens.IconSize - 1, screens.IconSize - 1}} {
		if _, _, _, a := img.At(p[0], p[1]).RGBA(); a != 0 {
			t.Errorf("corner %v is not transparent", p)
		}
	}
}
