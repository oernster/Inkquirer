package domain

import (
	"time"

	"remarkablepro-common/domain/freshness"
	"remarkablepro-common/domain/news"
)

// RefreshInterval is how often a new edition is fetched (FR-014, fixed by
// the owner).
const RefreshInterval = 30 * time.Minute

// FeedEdition is one feed's stories as last fetched.
type FeedEdition struct {
	Stories []Story
	Fetched time.Time
}

// Edition is the latest stories of every feed, keyed by the feed's address.
// The zero Edition holds nothing.
type Edition struct {
	Feeds map[string]FeedEdition
}

// Fetch is the outcome of fetching one feed for a new edition.
type Fetch struct {
	URL     string
	Stories []Story
	Err     error
}

// Next is the edition after these fetches, made at at: each feed fetched
// carries its new stories; a feed that failed keeps those of this edition
// (FR-015); a feed not fetched at all is dropped, since no section holds it.
func (e Edition) Next(fetches []Fetch, at time.Time) Edition {
	out := Edition{Feeds: make(map[string]FeedEdition, len(fetches))}
	for _, f := range fetches {
		if f.Err == nil {
			out.Feeds[f.URL] = FeedEdition{Stories: f.Stories, Fetched: at}
		} else if old, ok := e.Feeds[f.URL]; ok {
			out.Feeds[f.URL] = old
		}
	}
	return out
}

// Section is the merged stories of the feeds given (FR-005); a feed this
// edition does not hold adds nothing.
func (e Edition) Section(feeds []news.Feed) []Story {
	per := make([][]Story, 0, len(feeds))
	for _, f := range feeds {
		per = append(per, e.Feeds[f.URL].Stories)
	}
	return Merge(per...)
}

// Updated is the latest fetch among the feeds given (the masthead's
// "Updated" time, FR-001); zero when none has been fetched.
func (e Edition) Updated(feeds []news.Feed) time.Time {
	var last time.Time
	for _, f := range feeds {
		if at := e.Feeds[f.URL].Fetched; at.After(last) {
			last = at
		}
	}
	return last
}

// Stale reports whether the feeds given were last fetched too long ago at
// now, by the rule the dashboard uses (FR-016).
func (e Edition) Stale(feeds []news.Feed, now time.Time) bool {
	return freshness.Stale(e.Updated(feeds), now, RefreshInterval)
}
