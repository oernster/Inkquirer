package application

import (
	"strings"
	"time"

	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/application/stamp"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
)

// The masthead's words (FR-001, settled by the owner) and the credits line's
// (FR-018), as the approved mock-ups write them.
const (
	Name          = "The Inkquirer"
	Subtitle      = "An independent perspective"
	CreditsPrefix = "Stories: "
	CreditsSuffix = ". Pictures belong to their publishers."
	creditsJoin   = ", "
	// NoStories stands in for the lead on a section with no stories yet.
	NoStories = "No stories in this section yet"
)

// Tab is one section's tab; Marked is the section on screen (FR-002).
type Tab struct {
	Name   string
	Marked bool
}

// PageView is a section page, already worded: the masthead, the tabs, the
// stories and the credits. Stale marks an "Updated" time that has grown old
// (FR-016).
type PageView struct {
	Name, Subtitle string
	Date, Updated  string
	Stale          bool
	Tabs           []Tab
	Page           domain.Page
	Credits        string
}

// FrontPage is the section the paper opens on: the first of the catalogue's
// with a tab, so Top stories while its publisher is on, after "My feeds"
// when there is one; "My feeds" when it is the only section (FR-004). The
// sections are the shared catalogue.Categories: the owner's feeds first
// (FR-019), then the catalogue's (FR-002), those with no source on dropped
// (FR-028).
func FrontPage(sections []news.Category) int {
	if len(sections) > 1 && sections[0].Name == catalogue.OwnFeeds {
		return 1
	}
	return 0
}

// ComposePage words section at of the edition for the screen at now, with
// room for further stories after the lead (FR-001 to FR-007, FR-016,
// FR-018). A section outside the list shows the front page.
func ComposePage(ed domain.Edition, sections []news.Category, at, further int, local story.Local, now time.Time) PageView {
	if at < 0 || at >= len(sections) {
		at = FrontPage(sections)
	}
	v := PageView{Name: Name, Subtitle: Subtitle, Date: local(now).Format(stamp.Date)}
	for i, c := range sections {
		v.Tabs = append(v.Tabs, Tab{Name: c.Name, Marked: i == at})
	}
	if len(sections) == 0 {
		v.Updated = stamp.NotUpdated
		return v
	}
	feeds := sections[at].Feeds
	v.Updated = stamp.Updated(local, ed.Updated(feeds))
	v.Stale = ed.Stale(feeds, now)
	v.Page = domain.Arrange(ed.Section(feeds), further)
	if credits := v.Page.Credits(); len(credits) > 0 {
		v.Credits = CreditsPrefix + strings.Join(credits, creditsJoin) + CreditsSuffix
	}
	return v
}
