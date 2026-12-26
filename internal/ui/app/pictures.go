package app

import (
	"context"
	"fmt"
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
	"inkquirer/internal/ui/paint"
)

// picKey names a story's picture fitted to a space of one size.
type picKey struct {
	story string
	size  image.Point
}

// keyOf is the key of story s's picture in a space of a size: by its link,
// else its title.
func keyOf(s domain.Story, size image.Point) picKey {
	id := s.Link
	if id == "" {
		id = s.Title
	}
	return picKey{story: id, size: size}
}

// job is one picture to load.
type job struct {
	key   picKey
	story domain.Story
}

// batch is the pictures of one page, loaded; nil marks one that could not be
// had. fault, when set, is a panic the loader stopped on.
type batch struct {
	pics  map[picKey]image.Image
	fault string
}

// pictures are the run loop's pictures: those at hand by key, with the
// loader filling them in. Only the run loop's goroutine touches the map.
type pictures struct {
	pics map[picKey]image.Image
	// loaded is the load under way's own, with room for every batch, so the
	// loading never waits for a loop that is busy with a story or the menu.
	loaded chan batch
	stop   context.CancelFunc
}

func newPictures() pictures {
	return pictures{pics: map[picKey]image.Image{}}
}

// picture is what a story's space holds now: its picture at hand, else
// pending while one is offered and not yet tried (FR-011).
func (a *App) picture(s domain.Story, size image.Point) paint.Picture {
	if !s.HasPicture() {
		return paint.Picture{}
	}
	img, tried := a.pics[keyOf(s, size)]
	return paint.Picture{Image: img, Pending: !tried}
}

// load starts fetching every page's pictures in both layouts, the page on
// screen first, so the whole edition can be read with the network gone
// (FR-016). A picture already at hand is not fetched again; one that could
// not be had is tried again; one the edition no longer shows is let go.
func (a *App) load(ctx context.Context) {
	a.stopLoading()
	groups := a.groups()
	wanted := map[picKey]bool{}
	var todo [][]job
	for _, g := range groups {
		var missing []job
		for _, j := range g {
			wanted[j.key] = true
			if img, ok := a.pics[j.key]; !ok || img == nil {
				delete(a.pics, j.key)
				missing = append(missing, j)
			}
		}
		if len(missing) > 0 {
			todo = append(todo, missing)
		}
	}
	for k := range a.pics {
		if !wanted[k] {
			delete(a.pics, k)
		}
	}
	a.loaded = make(chan batch, len(todo))
	ctx, a.stop = context.WithCancel(ctx)
	go a.fetch(ctx, todo, a.loaded, a.d.Awake())
}

// fetch loads each group's pictures and hands them over a group at a time,
// then lets the tablet sleep. A panic is handed over in place of its group, as a
// fault, so it reaches the screen.
func (a *App) fetch(ctx context.Context, groups [][]job, out chan<- batch, release func()) {
	defer release()
	defer func() {
		if p := recover(); p != nil {
			out <- batch{fault: fmt.Sprint(p)}
		}
	}()
	for _, g := range groups {
		b := batch{pics: map[picKey]image.Image{}}
		for _, j := range g {
			img, ok := application.Picture(ctx, a.d.Pictures, a.d.Log, j.story, j.key.size.X)
			if ctx.Err() != nil {
				return
			}
			b.pics[j.key] = nil
			if ok {
				b.pics[j.key] = canvas.Fit(img, j.key.size)
			}
		}
		out <- b
	}
}

// took keeps a batch's pictures and reports whether any is on the page on
// screen, which is then drawn again.
func (a *App) took(b batch) bool {
	if b.fault != "" {
		a.fault(b.fault)
		return false
	}
	for k, img := range b.pics {
		a.pics[k] = img
	}
	for _, j := range a.pageJobs(a.painter(), a.at) {
		if _, ok := b.pics[j.key]; ok {
			return true
		}
	}
	return false
}

func (a *App) stopLoading() {
	if a.stop != nil {
		a.stop()
	}
}

// groups are the pictures of every section page in both layouts: the page on
// screen first, then its layout's other sections, then the other layout's.
func (a *App) groups() [][]job {
	order := []Painter{a.d.Painters.Landscape, a.d.Painters.Portrait}
	if a.d.Screen.Layout() == surface.Portrait {
		order[0], order[1] = order[1], order[0]
	}
	var out [][]job
	for _, p := range order {
		for n := range a.sections {
			out = append(out, a.pageJobs(p, (a.at+n)%len(a.sections)))
		}
	}
	return out
}

// pageJobs are the pictures section i's page shows in p's layout.
func (a *App) pageJobs(p Painter, i int) []job {
	g := p.Geometry()
	v := application.ComposePage(a.ed, a.sections, i, len(g.Slots), a.d.Local, a.d.Now())
	var out []job
	add := func(s domain.Story, space image.Rectangle) {
		if s.HasPicture() && !space.Empty() {
			out = append(out, job{key: keyOf(s, space.Size()), story: s})
		}
	}
	if v.Page.HasLead {
		add(v.Page.Lead, g.LeadPicture)
	}
	for n, s := range v.Page.Further {
		if n < len(g.Slots) {
			add(s, g.Slots[n].Picture)
		}
	}
	return out
}
