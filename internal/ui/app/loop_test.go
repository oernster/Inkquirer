package app

import (
	"strings"
	"testing"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
)

// FR-004, FR-016, FR-014: the paper opens on Top stories from the kept
// edition, then draws the edition it fetches and waits 30 minutes for the
// next.
func TestThePaperOpensOnTheKeptEditionThenRefreshes(t *testing.T) {
	r := start(t, func(d *Deps) { r := d.Store.(*store); r.kept = kept(storyOf("Kept", false)) })
	r.expect(t, "page:Top stories:Kept:0:0")
	r.refresh(t)
	r.expect(t, "page:Top stories:Fresh:0:0")
	if d := <-r.waits; d != application.RefreshEvery {
		t.Errorf("the next refresh waits %v", d)
	}
	if r.store.saved != 1 {
		t.Errorf("the edition was kept %d times", r.store.saved)
	}
}

// FR-003: a tap on a tab shows its section; a tap on the tab on screen
// changes nothing, nor does one beside everything.
func TestATabShowsItsSection(t *testing.T) {
	r := start(t)
	r.expect(t, "page:Top stories::0:0")
	r.refresh(t)
	r.expect(t, "page:Top stories:Fresh:0:0")
	tabs := fakePainter{g: geo}.Tabs(make([]application.Tab, len(sampleCatalogue)))
	r.screen.Tap(centre(tabs[0]))
	r.screen.Tap(centre(geo.Tabs).Add(geo.Tabs.Size()))
	r.screen.Tap(centre(tabs[1]))
	r.expect(t, "page:Science:Fish:0:0")
}

// FR-012, FR-013: a tap on the lead opens its story page; Back shows the
// section it came from.
func TestTappingAStoryOpensItAndBackReturns(t *testing.T) {
	r := start(t)
	r.expect(t, "page:Top stories::0:0")
	r.refresh(t)
	r.expect(t, "page:Top stories:Fresh:0:0")
	r.screen.Tap(centre(geo.Lead()))
	r.expect(t, "story:Fresh:0:"+story.Fetching)
	r.expect(t, "story:Fresh:0:")
	r.screen.Tap(centre(geo.StoryBack))
	r.expect(t, "page:Top stories:Fresh:0:0")
}

// FR-012: a story after the lead opens from its slot.
func TestAFurtherStoryOpensFromItsSlot(t *testing.T) {
	r := start(t, func(d *Deps) {
		d.Stories = source{stories: map[string][]domain.Story{topFeed.URL: {storyOf("First", false), storyOf("Second", false)}}}
	})
	r.expect(t, "page:Top stories::0:0")
	r.refresh(t)
	r.expect(t, "page:Top stories:First:0:0")
	r.screen.Tap(centre(geo.Slots[0].Box))
	r.expect(t, "story:Second:0:"+story.Fetching)
}

// FR-017: Back on the menu shows the page again; Close The Inkquirer ends
// the run.
func TestTheMenuGoesBackOrClosesThePaper(t *testing.T) {
	r := start(t)
	r.expect(t, "page:Top stories::0:0")
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	r.expect(t, "page:Top stories::0:0")
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuClose]))
	r.ended(t)
}

// FR-020: a turn draws the page in portrait; taps are read against it.
func TestATurnRedrawsAndTapsFollowTheNewLayout(t *testing.T) {
	r := start(t)
	r.expect(t, "page:Top stories::0:0")
	r.screen.Turn(t, surface.Portrait)
	if got := r.screen.Wait(t); got.Layout != surface.Portrait {
		t.Fatalf("drawn %s after the turn", got.Layout)
	}
	tabs := fakePainter{g: layout.Portrait}.Tabs(make([]application.Tab, len(sampleCatalogue)))
	r.screen.Tap(centre(tabs[1]))
	if got := r.screen.Wait(t); got.Kind != "page:Science::0:0" || got.Layout != surface.Portrait {
		t.Fatalf("frame %q in %s", got.Kind, got.Layout)
	}
}

// FR-011, FR-016: a picture is pending until loaded, then drawn; one that
// cannot be had leaves its story without one.
func TestPicturesArriveAfterThePage(t *testing.T) {
	gate := make(chan struct{})
	r := start(t, func(d *Deps) {
		d.Store.(*store).kept = kept(storyOf("Kept", true))
		d.Pictures = fakePictures{gate: gate}
	})
	r.expect(t, "page:Top stories:Kept:0:1")
	close(gate)
	r.expect(t, "page:Top stories:Kept:1:0")

	bad := start(t, func(d *Deps) {
		d.Store.(*store).kept = kept(storyOf("Kept", true))
		d.Pictures = fakePictures{bad: map[string]bool{"https://example.com/Kept.jpg": true}}
	})
	bad.expect(t, "page:Top stories:Kept:0:1")
	bad.expect(t, "page:Top stories:Kept:0:0")
}

// A settings file that cannot be read is said on the screen; the menu still
// closes the paper.
func TestBrokenSettingsAreShownAndTheMenuCloses(t *testing.T) {
	r := start(t, func(d *Deps) { d.Settings = settings{err: errDown} })
	r.expect(t, "fault:"+SettingsFault+":down")
	r.screen.Tap(centre(geo.Tabs))
	r.screen.Turn(t, surface.Portrait)
	r.expect(t, "fault:"+SettingsFault+":down")
	r.screen.Tap(centre(layout.Portrait.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(layout.Portrait.Menu[layout.MenuBack]))
	r.expect(t, "fault:"+SettingsFault+":down")
	r.screen.Tap(centre(layout.Portrait.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(layout.Portrait.Menu[layout.MenuClose]))
	r.ended(t)
}

// A panic while drawing is said on the screen rather than ending the paper;
// so is one in the picture loader.
func TestAFaultIsShownNotFatal(t *testing.T) {
	r := start(t, func(d *Deps) { d.Painters.Landscape = fakePainter{g: geo, panicOnPage: true} })
	r.expect(t, "fault:"+InternalFault+":paint bug")

	boom := start(t, func(d *Deps) {
		d.Store.(*store).kept = kept(storyOf("Kept", true))
		d.Pictures = fakePictures{boom: "https://example.com/Kept.jpg"}
	})
	boom.expect(t, "page:Top stories:Kept:0:1")
	if got := boom.screen.Wait(t); !strings.HasPrefix(got.Kind, "fault:"+InternalFault+":decoder bug") {
		t.Fatalf("frame %q", got.Kind)
	}
}

// The run ends when the window closes, when it is cancelled and when the menu
// is gone with it.
func TestTheRunEndsWithTheWindowOrTheContext(t *testing.T) {
	closed := start(t)
	closed.expect(t, "page:Top stories::0:0")
	closed.screen.Close()
	closed.ended(t)

	cancelled := start(t)
	cancelled.expect(t, "page:Top stories::0:0")
	cancelled.cancel()
	cancelled.ended(t)

	inMenu := start(t)
	inMenu.expect(t, "page:Top stories::0:0")
	inMenu.screen.Tap(centre(geo.MenuControl))
	inMenu.expect(t, "menu")
	inMenu.screen.Close()
	inMenu.ended(t)
	_ = testkit.WaitLimit
}

// sampleInfo is what the tests' About and Licence show.
var sampleInfo = screens.Info{About: screens.About{Title: "Sample App"}, Licence: story.View{Title: "Sample Licence"}}

// FR-017 amendment 8: About shows the app's About until Back; Licence shows
// its licence read like a story; Back on either shows the menu again.
func TestTheMenuShowsAboutAndLicence(t *testing.T) {
	r := start(t, func(d *Deps) { d.Info = sampleInfo })
	r.expect(t, "page:Top stories::0:0")
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuAbout]))
	r.expect(t, "about:Sample App")
	r.screen.Tap(centre(geo.AboutBack))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuLicence]))
	r.expect(t, "licence:Sample Licence:0")
	r.screen.Tap(centre(geo.StoryBack))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	r.expect(t, "page:Top stories::0:0")
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuAbout]))
	r.expect(t, "about:Sample App")
	r.screen.Close()
	r.ended(t)
}

// The fault screen's menu offers About and Licence too.
func TestTheFaultScreenMenuShowsAboutAndLicence(t *testing.T) {
	r := start(t, func(d *Deps) { d.Settings = settings{err: errDown}; d.Info = sampleInfo })
	r.expect(t, "fault:"+SettingsFault+":down")
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuLicence]))
	r.expect(t, "licence:Sample Licence:0")
	r.screen.Tap(centre(geo.StoryBack))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuBack]))
	r.expect(t, "fault:"+SettingsFault+":down")
	r.screen.Tap(centre(geo.MenuControl))
	r.expect(t, "menu")
	r.screen.Tap(centre(geo.Menu[layout.MenuAbout]))
	r.expect(t, "about:Sample App")
	r.screen.Close()
	r.ended(t)
}
