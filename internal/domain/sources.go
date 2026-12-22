package domain

import (
	"slices"

	"remarkablepro-common/domain/news"
)

// A source is what the user turns on or off (FR-025): a publisher of the
// catalogue, named as its feeds name it, else the section of the user's own
// feeds, all of whose feeds are that one source. Turning one on or off is
// the shared domain/choice.

// SourceNames are the sources of sections in the order they are first named,
// the user's own feeds last wherever their section stands (FR-025). own is
// the name of the section holding the user's own feeds.
func SourceNames(sections []news.Category, own string) []string {
	var out []string
	hasOwn := false
	for _, c := range sections {
		for _, f := range c.Feeds {
			s := sourceOf(c, f, own)
			if s == own {
				hasOwn = true
			} else if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	if hasOwn {
		out = append(out, own)
	}
	return out
}

func sourceOf(c news.Category, f news.Feed, own string) string {
	if c.Name == own {
		return own
	}
	return f.Publisher
}

// Chosen are the sections drawn from sources on only (FR-028): each keeps the
// feeds of sources not in off; a section left with none is dropped.
func Chosen(sections []news.Category, own string, off []string) []news.Category {
	var out []news.Category
	for _, c := range sections {
		var kept []news.Feed
		for _, f := range c.Feeds {
			if !slices.Contains(off, sourceOf(c, f, own)) {
				kept = append(kept, f)
			}
		}
		if len(kept) > 0 {
			out = append(out, news.Category{Name: c.Name, Feeds: kept})
		}
	}
	return out
}
