// Package domain holds the newspaper's rules: how a section's feeds become
// one page, which story leads it, which size of a picture to fetch and how a
// new edition replaces the last. It reads no clock and does no I/O.
package domain

import (
	"slices"
	"strconv"
	"strings"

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

// BBCWidths are the widths the BBC's picture server was measured to answer
// at, for a picture the feed names at one of them (FR-022, measured
// 2026-12-21).
func BBCWidths() []int { return []int{240, 800, 1024, 1536} }

// The BBC's picture server, then the path segments before the one naming a
// picture's size in its two address forms measured on 2026-12-21: a width
// alone (".../ace/standard/240/...") and a width by a height
// (".../images/ic/240x135/...").
const (
	bbcHost      = "://ichef.bbci.co.uk/"
	bbcWidthOnly = "/standard/"
	bbcWidthBy   = "/images/ic/"
	bbcBy        = "x"
)

// bbcSize is the size a BBC picture's address names: where the segment
// stands and the width and height it names, the height zero in the
// width-only form.
type bbcSize struct {
	start, end, width, height int
}

// at is the segment naming the same picture w wide, its height in the
// named proportion.
func (s bbcSize) at(w int) string {
	if s.height == 0 {
		return strconv.Itoa(w)
	}
	return strconv.Itoa(w) + bbcBy + strconv.Itoa(w*s.height/s.width)
}

// Widen adds, beside each BBC picture the feed names at one of the BBCWidths,
// that picture at each other of those widths, marked guessed (FR-022). Any
// other offer is left as it is.
func Widen(offers []Offer) []Offer {
	out := slices.Clone(offers)
	for _, o := range offers {
		size, ok := bbcSized(o)
		if !ok {
			continue
		}
		for _, w := range BBCWidths() {
			if w != size.width {
				out = append(out, Offer{URL: o.URL[:size.start] + size.at(w) + o.URL[size.end:], Width: w, Guessed: true})
			}
		}
	}
	return out
}

// bbcSized reads the size a BBC picture's address names; ok is false for any
// other address and for a width the BBC was not measured at.
func bbcSized(o Offer) (size bbcSize, ok bool) {
	if o.Guessed || !strings.Contains(o.URL, bbcHost) {
		return bbcSize{}, false
	}
	for _, form := range []string{bbcWidthOnly, bbcWidthBy} {
		i := strings.Index(o.URL, form)
		if i < 0 {
			continue
		}
		start := i + len(form)
		segment, _, _ := strings.Cut(o.URL[start:], "/")
		size = bbcSize{start: start, end: start + len(segment)}
		w, h, by := strings.Cut(segment, bbcBy)
		width, err := strconv.Atoi(w)
		if by != (form == bbcWidthBy) || err != nil || !slices.Contains(BBCWidths(), width) {
			continue
		}
		size.width = width
		if by {
			if size.height, err = strconv.Atoi(h); err != nil || size.height <= 0 {
				continue
			}
		}
		return size, true
	}
	return bbcSize{}, false
}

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
