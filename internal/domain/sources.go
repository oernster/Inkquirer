package domain

import (
	"slices"

	"remarkablepro-common/domain/news"
)

// A source is what the owner turns on or off (FR-025): a publisher of the
// catalogue, named as its feeds name it, else the section of the owner's own
// feeds, all of whose feeds are that one source. The choice is kept as the
// sources turned off, so a publisher new to the catalogue starts on.

// SourceNames are the sources of sections in the order they are first named,
// the owner's own feeds last wherever their section stands (FR-025). own is
// the name of the section holding the owner's own feeds.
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

// Usable is the saved choice as far as it can be used (FR-031): a source
// sections no longer hold is dropped; a choice turning off every source is
// dropped whole, every source then on. ignored is what was dropped.
func Usable(names, saved []string) (off, ignored []string) {
	for _, s := range saved {
		if slices.Contains(names, s) && !slices.Contains(off, s) {
			off = append(off, s)
		} else {
			ignored = append(ignored, s)
		}
	}
	if len(names) > 0 && len(off) == len(names) {
		return nil, saved
	}
	return inOrder(names, off), ignored
}

// Toggle turns source name on when it is off, else off (FR-026). Turning off
// the last source on is refused and off answered unchanged (FR-027).
func Toggle(names, off []string, name string) (next []string, refused bool) {
	if slices.Contains(off, name) {
		return inOrder(names, slices.DeleteFunc(slices.Clone(off), func(s string) bool { return s == name })), false
	}
	if len(names)-len(off) <= 1 {
		return off, true
	}
	return inOrder(names, append(slices.Clone(off), name)), false
}

// On reports, for each of names, whether it is on.
func On(names, off []string) []bool {
	out := make([]bool, len(names))
	for i, n := range names {
		out[i] = !slices.Contains(off, n)
	}
	return out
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

// inOrder is set in the order of names, so the saved choice reads the way
// the screen lists it.
func inOrder(names, set []string) []string {
	var out []string
	for _, n := range names {
		if slices.Contains(set, n) {
			out = append(out, n)
		}
	}
	return out
}
