package domain

import (
	"slices"
	"strings"
	"time"

	"remarkablepro-common/domain/news"
)

// Merge makes one section of the stories of every feed given (FR-005):
// newest first, stories published together keeping their feeds' order. A
// story whose link has already appeared is counted once (the newest copy kept).
// Stories without a link are never taken for one another.
func Merge(feeds ...[]Story) []Story {
	var all []Story
	for _, f := range feeds {
		all = append(all, f...)
	}
	all = news.NewestFirstBy(all, func(s Story) time.Time { return s.Published }, len(all))
	seen := map[string]bool{}
	out := make([]Story, 0, len(all))
	for _, s := range all {
		if link := strings.TrimSpace(s.Link); link != "" {
			if seen[link] {
				continue
			}
			seen[link] = true
		}
		out = append(out, s)
	}
	return out
}

// Page is one section page's stories: the lead and those after it.
type Page struct {
	Lead    Story
	HasLead bool
	Further []Story
}

// Arrange lays a section's stories out as a page with room for further
// stories after the lead (FR-006, FR-007). The lead is the first story with a
// picture; with none, the first story, its text taking the picture's space
// (FR-011). The further stories follow in section order.
func Arrange(stories []Story, further int) Page {
	if len(stories) == 0 {
		return Page{}
	}
	lead := max(slices.IndexFunc(stories, Story.HasPicture), 0)
	rest := slices.Delete(slices.Clone(stories), lead, lead+1)
	return Page{Lead: stories[lead], HasLead: true, Further: rest[:min(len(rest), further)]}
}

// Credits names the publishers whose stories the page shows, each once, in
// the order their first story appears (FR-018).
func (p Page) Credits() []string {
	if !p.HasLead {
		return nil
	}
	var out []string
	for _, s := range append([]Story{p.Lead}, p.Further...) {
		if s.Publisher != "" && !slices.Contains(out, s.Publisher) {
			out = append(out, s.Publisher)
		}
	}
	return out
}
