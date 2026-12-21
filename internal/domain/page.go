package domain

import (
	"slices"
	"strings"
	"time"

	"remarkablepro-common/domain/news"
)

// Merge makes one section of the stories of every feed given (FR-005,
// amendment 7): the feeds take turns, so a page shows every publisher with
// stories rather than whichever posted last. Each feed's stories go newest
// first; the feeds go in the order of their newest story, those published
// together keeping their given order; then each turn takes the next story of
// every feed in that order. A story whose link has already been taken is
// counted once. Stories without a link are never taken for one another.
func Merge(feeds ...[]Story) []Story {
	published := func(s Story) time.Time { return s.Published }
	var queues [][]Story
	for _, f := range feeds {
		if len(f) > 0 {
			queues = append(queues, news.NewestFirstBy(f, published, len(f)))
		}
	}
	slices.SortStableFunc(queues, func(a, b []Story) int { return b[0].Published.Compare(a[0].Published) })
	seen := map[string]bool{}
	taken := func(s Story) bool {
		link := strings.TrimSpace(s.Link)
		if link == "" {
			return false
		}
		if seen[link] {
			return true
		}
		seen[link] = true
		return false
	}
	next := make([]int, len(queues))
	var out []Story
	for {
		took := false
		for i, q := range queues {
			// A story already taken does not spend the feed's turn.
			for next[i] < len(q) && taken(q[next[i]]) {
				next[i]++
			}
			if next[i] < len(q) {
				out = append(out, q[next[i]])
				next[i]++
				took = true
			}
		}
		if !took {
			return out
		}
	}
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
