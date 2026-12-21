package shot

import (
	"context"
	"errors"
	"image"
	"testing"
	"time"

	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
)

var errDown = errors.New("source down")

type down struct{}

func (down) Stories(context.Context, string) ([]domain.Story, error) { return nil, errDown }
func (down) Picture(context.Context, string) (image.Image, error)    { return nil, errDown }

type store struct{}

func (store) Load() (domain.Edition, error) { return domain.Edition{}, nil }
func (store) Save(domain.Edition) error     { return nil }

type quiet struct{}

func (quiet) Printf(string, ...any) {}

// TestDrawPaintsBothLayoutsInOrder holds the two pictures the README and the
// site use: landscape first, then portrait, each the size of its layout,
// drawn even when every feed is down.
func TestDrawPaintsBothLayoutsInOrder(t *testing.T) {
	t.Parallel()
	shots, err := Draw(context.Background(), Deps{
		Stories: down{}, Store: store{}, Pictures: down{}, Catalogue: []news.Category{{Name: "Top stories", Feeds: []news.Feed{{Name: "Sample News", URL: "https://example.com/1"}}}},
		Local: func(t time.Time) time.Time { return t }, Now: time.Date(2026, time.December, 21, 12, 0, 0, 0, time.UTC), Log: quiet{},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name string
		g    layout.Geometry
	}{{"inkquirer-landscape.png", layout.Landscape}, {"inkquirer-portrait.png", layout.Portrait}}
	if len(shots) != len(want) {
		t.Fatalf("%d shots, want %d", len(shots), len(want))
	}
	for i, w := range want {
		if shots[i].Name != w.name || shots[i].Image.Bounds() != image.Rect(0, 0, w.g.Width, w.g.Height) {
			t.Errorf("shot %d is %s %v, want %s %dx%d", i, shots[i].Name, shots[i].Image.Bounds(), w.name, w.g.Width, w.g.Height)
		}
	}
}
