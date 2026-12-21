package app

import (
	"reflect"
	"testing"
	"time"

	"remarkablepro-common/domain/news"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
)

// openSources taps the menu control, then Choose sources.
func (r *rig) openSources(t *testing.T, want string) {
	t.Helper()
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuSources]))
	r.expect(t, want)
}

// drainWaits forgets the waits asked for so far: each menu and sources
// screen asks for its timeout, which would fill the rig's buffer.
func (r *rig) drainWaits() {
	for {
		select {
		case <-r.waits:
		default:
			return
		}
	}
}

func (r *rig) savedEditions() int {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	return r.store.saved
}

// FR-025 to FR-029: the sources screen turns a source off, saved, its
// section gone from the paper; the last source stays on and the screen says
// so; turning a source on again fetches a new edition once the screen closes.
func TestSourcesAreTurnedOffAndOnFromTheMenu(t *testing.T) {
	var saved [][]string
	r := start(t, func(d *Deps) { d.Settings = settings{saved: &saved} })
	r.expect(t, "page:Top stories::0:0")
	r.refresh(t)
	r.expect(t, "page:Top stories:Fresh:0:0")
	buttons := geo.ChoiceButtons(len(sampleCatalogue))

	r.openSources(t, "toggles:xx:")
	r.screen.Tap(centre(buttons[0]))
	r.expect(t, "toggles:ox:")
	r.screen.Tap(centre(buttons[1]))
	r.expect(t, "toggles:ox:"+application.KeepOneNote)
	r.screen.Tap(centre(buttons[len(sampleCatalogue)]))
	r.expect(t, "page:Science:Fish:0:0")
	if want := [][]string{{"Alpha"}}; !reflect.DeepEqual(saved, want) {
		t.Fatalf("saved %v, want %v", saved, want)
	}
	if n := r.savedEditions(); n != 1 {
		t.Errorf("turning a source off fetched: %d editions", n)
	}

	r.drainWaits()
	r.openSources(t, "toggles:ox:")
	r.screen.Tap(centre(buttons[0]))
	r.expect(t, "toggles:xx:")
	r.screen.Tap(centre(buttons[len(sampleCatalogue)]))
	r.expect(t, "page:Science:Fish:0:0")
	if n := r.savedEditions(); n != 2 {
		t.Errorf("turning a source on fetched %d editions in all, want 2", n)
	}
}

// FR-004, FR-026, FR-031: the choice saved is the one the paper starts with;
// a choice turning every source off is dropped.
func TestTheSavedChoiceIsTheOneThePaperStartsWith(t *testing.T) {
	r := start(t, func(d *Deps) { d.Settings = settings{off: []string{"Alpha"}} })
	r.expect(t, "page:Science::0:0")

	all := start(t, func(d *Deps) { d.Settings = settings{off: []string{"Alpha", "Beta"}} })
	all.expect(t, "page:Top stories::0:0")
}

// FR-011, FR-028: a source turned off can make another story a section's lead;
// its picture, never fetched at the lead's size, is fetched once the sources
// screen closes rather than held blank until the next refresh.
func TestANewLeadGetsItsPictureWhenASourceTurnsOff(t *testing.T) {
	fresh, fish := storyOf("Fresh", true), storyOf("Fish", true)
	fish.Published = now.Add(-time.Minute)
	mixed := []news.Category{{Name: "Top stories", Feeds: []news.Feed{topFeed}}, {Name: "Science", Feeds: []news.Feed{sciFeed, topFeed}}}
	r := start(t, func(d *Deps) {
		d.Catalogue = mixed
		d.Stories = source{stories: map[string][]domain.Story{topFeed.URL: {fresh}, sciFeed.URL: {fish}}}
	})
	r.expect(t, "page:Top stories::0:0")
	r.refresh(t)
	r.expect(t, "page:Top stories:Fresh:0:1")
	r.expect(t, "page:Top stories:Fresh:1:0")
	buttons := geo.ChoiceButtons(len(mixed))

	r.openSources(t, "toggles:xx:")
	r.screen.Tap(centre(buttons[0]))
	r.expect(t, "toggles:ox:")
	r.screen.Tap(centre(buttons[len(mixed)]))
	r.expect(t, "page:Science:Fish:0:1")
	r.expect(t, "page:Science:Fish:1:0")
}

// The sources screen ends with the window, as every screen does.
func TestTheSourcesScreenEndsWithTheWindow(t *testing.T) {
	r := start(t)
	r.expect(t, "page:Top stories::0:0")
	r.openSources(t, "toggles:xx:")
	r.screen.Close()
	r.ended(t)
}
