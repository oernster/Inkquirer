// Package app is the newspaper's run loop: it draws the section page in the
// layout the tablet is held in, refreshes the edition, loads the pictures and
// answers taps on the tabs, the stories and the corner menu.
package app

import (
	"context"
	"fmt"
	"image"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/layout"
	"inkquirer/internal/ui/paint"
)

// Wording of the two fault screens.
const (
	SettingsFault = "Settings need attention"
	InternalFault = "The newspaper hit a problem"
)

// Screen is the tablet's screen, the shared screens' one.
type Screen = screens.Screen

// Painter draws the newspaper's frames in one layout.
type Painter interface {
	screens.Drawer
	Geometry() layout.Geometry
	Page(v application.PageView, pics paint.Pictures) *image.RGBA
	Tabs(tabs []application.Tab) []image.Rectangle
	Fault(title, detail string) *image.RGBA
	Toggles(title string, labels []string, on []bool, note string) *image.RGBA
}

// Painters are the painters for both layouts (FR-020).
type Painters struct{ Landscape, Portrait Painter }

// For is the painter for layout l.
func (p Painters) For(l surface.Layout) Painter {
	if l == surface.Portrait {
		return p.Portrait
	}
	return p.Landscape
}

// Deps are the collaborators the composition root hands over.
type Deps struct {
	Settings application.SettingsStore
	Stories  application.StorySource
	Store    application.EditionStore
	// Pictures are the section pages' pictures, kept on the tablet.
	Pictures story.Pictures
	// Articles and StoryPictures read a story page (FR-012).
	Articles      story.Source
	StoryPictures story.Pictures
	// Catalogue is the built-in list of feeds by section (FR-002).
	Catalogue []news.Category
	Local     story.Local
	Now       func() time.Time
	Log       logging.Logger
	Painters  Painters
	Screen    Screen
	// After waits, waking a tablet that sleeps; awake.Keeper's After in
	// production.
	After func(time.Duration) <-chan time.Time
	// Awake keeps the tablet from sleeping until release is called.
	Awake func() (release func())
	// Info is what the menu's About and Licence show (FR-017 amendment 8).
	Info screens.Info
}

// App runs one session of the newspaper. src is the user's choice of
// sources and sections the sections it leaves (FR-028); view is the page
// last drawn, which a tap is read against; pics holds the pictures at hand.
type App struct {
	d        Deps
	src      application.Sources
	sections []news.Category
	at       int
	ed       domain.Edition
	view     application.PageView
	pictures
	shown screens.Showing // the page the menu opens over
}

// New builds the run loop.
func New(d Deps) *App { return &App{d: d, pictures: newPictures()} }

// Run shows the newspaper until ctx ends, the window closes or the menu
// closes it.
func (a *App) Run(ctx context.Context) {
	defer a.stopLoading()
	st, err := a.d.Settings.Read()
	if err != nil {
		a.d.Log.Printf("settings: %v", err)
		a.faulted(ctx, err.Error())
		return
	}
	a.src = application.LoadSources(st, a.d.Catalogue, a.d.Log)
	a.sections = a.src.Sections()
	a.at = application.FrontPage(a.sections)
	a.ed = application.Kept(a.d.Store, a.d.Log)
	a.draw()
	a.load(ctx)
	refresh := func() <-chan time.Time {
		defer a.d.Awake()()
		a.guard(func() {
			a.ed = application.Refresh(ctx, a.d.Stories, a.d.Store, a.d.Log, a.sections, a.ed, a.d.Now())
		})
		a.load(ctx)
		return a.d.After(application.RefreshEvery)
	}
	next := a.d.After(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			a.draw()
		case <-next:
			next = refresh()
			a.draw()
		case b := <-a.loaded:
			if a.took(b) {
				a.draw()
			}
		case p := <-a.d.Screen.Taps():
			var gone bool
			if gone, next = a.tap(ctx, p, next, refresh); gone {
				return
			}
		}
	}
}

// tap answers a tap on the page: the menu, a tab or a story; anything else is
// ignored. gone reports that the run is over.
func (a *App) tap(ctx context.Context, p image.Point, next <-chan time.Time, refresh func() <-chan time.Time) (gone bool, _ <-chan time.Time) {
	painter := a.painter()
	if screens.MenuHit(painter.Geometry().MenuControl, p) {
		var c int
		c, next = a.shown.Over(a.draw)(a.session()).MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, next, refresh)
		switch c {
		case screens.Gone:
			return true, next
		case layout.MenuClose:
			a.d.Log.Printf("closed from the menu")
			return true, next
		case layout.MenuSources:
			gone, wanted := a.chooseSources(ctx)
			if gone {
				return true, next
			}
			if wanted {
				next = refresh()
			} else {
				a.load(ctx) // a new lead's picture, at the lead's size (FR-009)
			}
		}
		a.draw()
		return false, next
	}
	for i, r := range painter.Tabs(a.view.Tabs) {
		if p.In(r) {
			if i != a.at {
				a.at = i
				a.draw()
			}
			return false, next
		}
	}
	if s, ok := a.storyAt(painter.Geometry(), p); ok {
		if gone, next = a.read(ctx, s, next, refresh); gone {
			return true, next
		}
		a.draw()
	}
	return false, next
}

// storyAt is the story whose box holds p (FR-012).
func (a *App) storyAt(g layout.Geometry, p image.Point) (domain.Story, bool) {
	page := a.view.Page
	if page.HasLead && p.In(g.Lead()) {
		return page.Lead, true
	}
	for i, s := range page.Further {
		if i < len(g.Slots) && p.In(g.Slots[i].Box) {
			return s, true
		}
	}
	return domain.Story{}, false
}

// read shows a story's page until Back, the timeout or the end of the run
// (FR-012, FR-013); refreshes due meanwhile still happen.
func (a *App) read(ctx context.Context, s domain.Story, next <-chan time.Time, refresh func() <-chan time.Time) (bool, <-chan time.Time) {
	full := func() story.View {
		defer a.d.Awake()()
		v, err := story.Compose(ctx, a.d.Articles, a.d.StoryPictures, a.d.Local, s.Headline)
		if err != nil {
			a.d.Log.Printf("story %s: %v", s.Link, err)
		}
		return v
	}
	return a.session().Story(ctx, story.Waiting(a.d.Local, s.Headline), full, next, refresh)
}

// faulted shows why the paper cannot start until ctx ends, the window closes
// or the menu closes it.
func (a *App) faulted(ctx context.Context, detail string) {
	draw := func() { a.show(a.painter().Fault(SettingsFault, detail)) }
	draw()
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.d.Screen.Closed():
			return
		case <-a.d.Screen.Turns():
			draw()
		case p := <-a.d.Screen.Taps():
			if !screens.MenuHit(a.painter().Geometry().MenuControl, p) {
				continue
			}
			c, _ := a.shown.Over(draw)(a.session()).MenuWith(ctx, a.d.Info, layout.MenuAbout, layout.MenuLicence, nil, nil)
			if c == screens.Gone || c == layout.MenuClose {
				return
			}
			draw()
		}
	}
}

// draw composes and shows the section page in the layout the screen is in.
func (a *App) draw() {
	a.guard(func() {
		p := a.painter()
		a.view = application.ComposePage(a.ed, a.sections, a.at, len(p.Geometry().Slots), a.d.Local, a.d.Now())
		a.show(p.Page(a.view, a.picture))
	})
}

// painter is the painter for the layout the screen is in now.
func (a *App) painter() Painter { return a.d.Painters.For(a.d.Screen.Layout()) }

// session runs the shared menu and story screens on this app's screen.
func (a *App) session() screens.Session {
	return screens.Session{
		Screen: a.d.Screen, Drawer: func() screens.Drawer { return a.painter() },
		After: a.d.After, Guard: a.guard, Log: a.d.Log,
	}
}

// guard runs work, turning a panic into a log line and a fault screen.
func (a *App) guard(work func()) {
	defer func() {
		if p := recover(); p != nil {
			a.fault(fmt.Sprint(p))
		}
	}()
	work()
}

// fault logs a failure and says so on the screen.
func (a *App) fault(detail string) {
	a.d.Log.Printf("panic: %s", detail)
	a.show(a.painter().Fault(InternalFault, detail))
}

func (a *App) show(frame *image.RGBA) { a.shown.Show(a.session(), frame) }
