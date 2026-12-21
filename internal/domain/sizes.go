package domain

import (
	"slices"
	"strconv"
	"strings"
)

// BBCWidths are the widths the BBC's picture server was measured to answer
// at, for a picture the feed names at one of them (FR-022, measured
// 2026-12-21).
func BBCWidths() []int { return []int{240, 800, 1024, 1536} }

// NPRWidths are the widths NPR's picture server was measured to answer at
// (FR-024, measured 2026-12-21).
func NPRWidths() []int { return []int{240, 800, 1024, 1536, 2048} }

// The BBC's picture server, then the path segments before the one naming a
// picture's size in its two address forms measured on 2026-12-21: a width
// alone (".../ace/standard/240/...") and a width by a height
// (".../images/ic/240x135/..."). NPR's picture server names the original's
// size after its own segment (".../resize/2570x1713!/...") and answers at a
// width named there alone.
const (
	bbcHost      = "://ichef.bbci.co.uk/"
	bbcWidthOnly = "/standard/"
	bbcWidthBy   = "/images/ic/"
	nprHost      = "://npr.brightspotcdn.com/"
	nprResize    = "/resize/"
	nprExact     = "!"
	by           = "x"
)

// namedSize is the size a picture's address names: where its segment stands
// and the width and height it names, the height zero where only a width is
// named.
type namedSize struct {
	start, end, width, height int
}

// as is the same picture with segment in place of the named size, w wide and
// guessed.
func (s namedSize) as(o Offer, w int, segment string) Offer {
	return Offer{URL: o.URL[:s.start] + segment + o.URL[s.end:], Width: w, Guessed: true}
}

// bbcSegment names the picture w wide in the BBC's form, its height in the
// named proportion.
func (s namedSize) bbcSegment(w int) string {
	if s.height == 0 {
		return strconv.Itoa(w)
	}
	return strconv.Itoa(w) + by + strconv.Itoa(w*s.height/s.width)
}

// Widen adds the sizes a publisher's picture server was measured to serve
// beside the one the feed names, each marked guessed. A BBC picture named at
// one of the BBCWidths is offered at each other (FR-022). An NPR picture is
// offered at each of the NPRWidths narrower than its original, never wider,
// since NPR's server enlarges; the named offer takes the original's width
// from its address (FR-024). Any other offer is left as it is.
func Widen(offers []Offer) []Offer {
	out := slices.Clone(offers)
	for i, o := range offers {
		if size, ok := bbcSized(o); ok {
			for _, w := range BBCWidths() {
				if w != size.width {
					out = append(out, size.as(o, w, size.bbcSegment(w)))
				}
			}
		} else if size, ok := nprSized(o); ok {
			out[i].Width = size.width
			for _, w := range NPRWidths() {
				if w < size.width {
					out = append(out, size.as(o, w, strconv.Itoa(w)))
				}
			}
		}
	}
	return out
}

// segment is where the path segment after form stands in a named offer's
// address on host; ok is false when the address is guessed, on another host
// or holds no such segment.
func segment(o Offer, host, form string) (start int, text string, ok bool) {
	if o.Guessed || !strings.Contains(o.URL, host) {
		return 0, "", false
	}
	i := strings.Index(o.URL, form)
	if i < 0 {
		return 0, "", false
	}
	start = i + len(form)
	text, _, _ = strings.Cut(o.URL[start:], "/")
	return start, text, true
}

// widthBy reads "WIDTHxHEIGHT", both positive.
func widthBy(s string) (width, height int, ok bool) {
	w, h, found := strings.Cut(s, by)
	width, errW := strconv.Atoi(w)
	height, errH := strconv.Atoi(h)
	return width, height, found && errW == nil && errH == nil && width > 0 && height > 0
}

// bbcSized reads the size a BBC picture's address names; ok is false for any
// other address and for a width the BBC was not measured at.
func bbcSized(o Offer) (namedSize, bool) {
	if start, text, ok := segment(o, bbcHost, bbcWidthOnly); ok {
		if w, err := strconv.Atoi(text); err == nil && slices.Contains(BBCWidths(), w) {
			return namedSize{start: start, end: start + len(text), width: w}, true
		}
	}
	if start, text, ok := segment(o, bbcHost, bbcWidthBy); ok {
		if w, h, ok := widthBy(text); ok && slices.Contains(BBCWidths(), w) {
			return namedSize{start: start, end: start + len(text), width: w, height: h}, true
		}
	}
	return namedSize{}, false
}

// nprSized reads the original's size an NPR picture's address names; ok is
// false for any other address.
func nprSized(o Offer) (namedSize, bool) {
	start, text, ok := segment(o, nprHost, nprResize)
	if !ok {
		return namedSize{}, false
	}
	size, exact := strings.CutSuffix(text, nprExact)
	w, h, ok := widthBy(size)
	if !exact || !ok {
		return namedSize{}, false
	}
	return namedSize{start: start, end: start + len(text), width: w, height: h}, true
}
