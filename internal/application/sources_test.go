package application

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/domain/news"
)

// fakeSettings keeps what is saved; saveErr makes every save fail.
type fakeSettings struct {
	saved   *[][]string
	saveErr error
}

func (f fakeSettings) Read() (Settings, error) { return Settings{}, nil }
func (f fakeSettings) SaveSourcesOff(off []string) error {
	*f.saved = append(*f.saved, off)
	return f.saveErr
}

func newSettings() fakeSettings { return fakeSettings{saved: new([][]string)} }

var ownFeed = news.Feed{Name: "Mine", URL: "https://example.com/mine", Publisher: "Sample Press"}

// FR-019, FR-025, FR-031: the sources are the catalogue's publishers then
// the owner's feeds; a saved source no section holds is logged and dropped.
func TestTheSourcesComeFromTheCatalogueAndTheOwnersFeeds(t *testing.T) {
	t.Parallel()
	log := newLog()
	s := LoadSources(Settings{Own: []news.Feed{ownFeed}, SourcesOff: []string{"Example Times"}}, theSections, log)
	if want := []string{"Sample Press", "", catalogue.OwnFeeds}; !slices.Equal(s.Names, want) {
		t.Fatalf("sources %q, want %q", s.Names, want)
	}
	if s.Off != nil || len(*log.lines) != 1 || !strings.Contains((*log.lines)[0], "Example Times") {
		t.Errorf("off %v, log %v", s.Off, *log.lines)
	}
	if got := len(s.Sections()); got != 3 {
		t.Errorf("%d sections with every source on", got)
	}
	if !reflect.DeepEqual(s.On(), []bool{true, true, true}) {
		t.Errorf("on %v", s.On())
	}
}

// FR-026, FR-028, FR-029: a tap turns a source off and saves it, the
// sections following; a second tap turns it on again, which wants a fetch.
func TestATapTurnsASourceOffThenOnAndSavesIt(t *testing.T) {
	t.Parallel()
	store, log := newSettings(), newLog()
	s := LoadSources(Settings{}, theSections, log)
	off, on := s.Tap(store, log, 0)
	if on || !slices.Equal(off.Off, []string{"Sample Press"}) || off.Note != "" {
		t.Fatalf("after the first tap: off %v, turned on %v, note %q", off.Off, on, off.Note)
	}
	if got := off.Sections(); len(got) != 1 || got[0].Name != science.Name {
		t.Errorf("sections %v", got)
	}
	back, on := off.Tap(store, log, 0)
	if !on || back.Off != nil {
		t.Errorf("after the second tap: off %v, turned on %v", back.Off, on)
	}
	if want := [][]string{{"Sample Press"}, nil}; !reflect.DeepEqual(*store.saved, want) {
		t.Errorf("saved %v, want %v", *store.saved, want)
	}
	if same, on := s.Tap(store, log, len(s.Names)); on || !reflect.DeepEqual(same, s) {
		t.Errorf("a tap past the list changed %v", same)
	}
}

// FR-027: the last source on stays on and the screen says why.
func TestTheLastSourceStaysOn(t *testing.T) {
	t.Parallel()
	store, log := newSettings(), newLog()
	s := LoadSources(Settings{SourcesOff: []string{""}}, theSections, log)
	kept, on := s.Tap(store, log, 0)
	if on || kept.Note != KeepOneNote || !slices.Equal(kept.Off, s.Off) || len(*store.saved) != 0 {
		t.Errorf("off %v, note %q, saved %v", kept.Off, kept.Note, *store.saved)
	}
	if next, _ := kept.Tap(store, log, 1); next.Note != "" {
		t.Errorf("the note outlived the next tap: %q", next.Note)
	}
}

// FR-030: a choice that cannot be saved holds until the paper closes, the
// screen says so and the log says why.
func TestAChoiceThatCannotBeSavedIsKeptAndSaid(t *testing.T) {
	t.Parallel()
	store, log := newSettings(), newLog()
	store.saveErr = errDown
	s := LoadSources(Settings{}, theSections, log)
	off, _ := s.Tap(store, log, 1)
	if !slices.Equal(off.Off, []string{""}) || off.Note != NotSavedNote {
		t.Errorf("off %v, note %q", off.Off, off.Note)
	}
	if len(*log.lines) != 1 || !strings.Contains((*log.lines)[0], "down") {
		t.Errorf("log %v", *log.lines)
	}
}
