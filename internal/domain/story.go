// Package domain holds the newspaper's rules: how a section's feeds become
// one page, which story leads it, which size of a picture to fetch and how a
// new edition replaces the last. It reads no clock and does no I/O.
package domain

import (
	"slices"

	"remarkablepro-common/domain/news"
)

// Offer is one size of a story's picture: its address and its width in
// pixels, zero when the feed does not say. Guessed marks a size the feed did
// not name but the publisher was measured to serve (FR-022).
type Offer struct {
	URL     string
	Width   int
	Guessed bool
}

// Story is a feed's headline with the publisher it came from and every size
// of its picture on offer; no offers means no picture (FR-011).
type Story struct {
	news.Headline
	Publisher string
	Pictures  []Offer
}

// HasPicture reports whether the story offers a picture.
func (s Story) HasPicture() bool { return len(s.Pictures) > 0 }

// Choose picks the offer to fetch for a space width pixels wide (FR-009):
// the smallest at least that wide, else the widest. ok is false when there
// is nothing on offer.
func Choose(offers []Offer, width int) (chosen Offer, ok bool) {
	if len(offers) == 0 {
		return Offer{}, false
	}
	fits := slices.DeleteFunc(slices.Clone(offers), func(o Offer) bool { return o.Width < width })
	if len(fits) > 0 {
		return slices.MinFunc(fits, byWidth), true
	}
	return slices.MaxFunc(offers, byWidth), true
}

// Fallback is the offer to fetch after failed could not be had (FR-023):
// when failed was a guessed size, the choice among the sizes the feed named.
// ok is false when there is nothing further to try.
func Fallback(offers []Offer, width int, failed Offer) (next Offer, ok bool) {
	if !failed.Guessed {
		return Offer{}, false
	}
	return Choose(slices.DeleteFunc(slices.Clone(offers), func(o Offer) bool { return o.Guessed }), width)
}

func byWidth(a, b Offer) int { return a.Width - b.Width }

// Credited gives each story the publisher the catalogue names for its feed
// (FR-018); with none named, each keeps the one its feed called itself.
func Credited(stories []Story, publisher string) []Story {
	if publisher == "" {
		return stories
	}
	out := slices.Clone(stories)
	for i := range out {
		out[i].Publisher = publisher
	}
	return out
}
