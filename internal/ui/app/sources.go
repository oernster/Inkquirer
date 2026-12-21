package app

import (
	"context"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/ui/screens"

	"inkquirer/internal/application"
)

// chooseSources shows the sources screen until Back, the timeout or the end
// of the run (FR-025): each tap turns a source on or off, the sections
// following it (FR-026 to FR-028, FR-030). wanted reports that a source came
// on, so a new edition is fetched once the screen closes (FR-029).
func (a *App) chooseSources(ctx context.Context) (gone, wanted bool) {
	toggler := func() screens.Toggler { return a.painter() }
	for {
		i := a.session().Toggle(ctx, toggler, application.SourcesTitle, a.src.Names, a.src.On(), a.src.Note)
		if i == screens.Gone {
			return true, wanted
		}
		if i < 0 {
			a.src.Note = ""
			return false, wanted
		}
		var on bool
		a.src, on = a.src.Tap(a.d.Settings, a.d.Log, i)
		wanted = wanted || on
		a.setSections(a.src.Sections())
	}
}

// setSections shows next, keeping the section on screen when it stays and
// else the front page (FR-004).
func (a *App) setSections(next []news.Category) {
	var showing string
	if a.at >= 0 && a.at < len(a.sections) {
		showing = a.sections[a.at].Name
	}
	a.sections = next
	a.at = application.FrontPage(next)
	for i, c := range next {
		if c.Name == showing {
			a.at = i
		}
	}
}
