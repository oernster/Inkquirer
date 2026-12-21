// Package stories reads a feed's stories with every size of each one's
// picture on offer, as the catalogue's feeds were measured to give them on
// 2026-12-21: Media RSS for the BBC, the Guardian, the Independent and New
// Scientist; an image in the item's HTML for NASA; none for NPR.
package stories

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/markup"

	"inkquirer/internal/domain"
)

// widthSuffix ends each candidate's width in an image's srcset ("a.jpg 300w").
const widthSuffix = "w"

// Source implements the application's StorySource over HTTP.
type Source struct{ client *http.Client }

// New builds the source.
func New(client *http.Client) Source { return Source{client: client} }

// Stories reads the feed at url: each item with a title, credited to the
// feed's own title (the catalogue's name for its publisher replaces it).
func (s Source) Stories(ctx context.Context, url string) ([]domain.Story, error) {
	ch, err := feeds.FetchChannel(ctx, s.client, url)
	if err != nil {
		return nil, err
	}
	out := []domain.Story{}
	for _, it := range ch.Items {
		h, ok := feeds.Headline(it)
		if !ok {
			continue
		}
		out = append(out, domain.Story{Headline: h, Publisher: ch.Title, Pictures: domain.Widen(Offers(it))})
	}
	return out, nil
}

// Offers are the sizes of the item's picture: its Media RSS pictures when it
// names any (FR-009), else the first image in its full HTML, failing
// that in its description (FR-010). Only web addresses are offered, each once.
func Offers(it feeds.Item) []domain.Offer {
	var out []domain.Offer
	for _, m := range slices.Concat(it.Contents, it.Thumbnails) {
		if m.IsImage() {
			out = add(out, domain.Offer{URL: strings.TrimSpace(m.URL), Width: width(m.Width)})
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, doc := range []string{it.Encoded, it.Description} {
		if out = imageOffers(doc); len(out) > 0 {
			return out
		}
	}
	return nil
}

// imageOffers are the sizes of the first picture in an HTML document: its src
// at its stated width and each candidate its srcset names.
func imageOffers(doc string) []domain.Offer {
	root, err := html.Parse(strings.NewReader(doc))
	if err != nil {
		return nil
	}
	img := markup.Find(root, isPicture)
	if img == nil {
		return nil
	}
	out := add(nil, domain.Offer{URL: strings.TrimSpace(markup.Attr(img, "src")), Width: width(markup.Attr(img, "width"))})
	for _, candidate := range strings.Split(markup.Attr(img, "srcset"), ",") {
		fields := strings.Fields(candidate)
		if len(fields) == 2 && strings.HasSuffix(fields[1], widthSuffix) {
			out = add(out, domain.Offer{URL: fields[0], Width: width(strings.TrimSuffix(fields[1], widthSuffix))})
		}
	}
	return out
}

// isPicture reports whether n is an image that says something of itself: alt
// text, a stated width or a choice of sizes. A tracking pixel says nothing:
// NPR's begins every item's HTML with a bare src (measured 2026-12-21);
// fetching it would tell NPR the story was read.
func isPicture(n *html.Node) bool {
	return n.Data == "img" && (markup.Attr(n, "alt") != "" || markup.Attr(n, "width") != "" || markup.Attr(n, "srcset") != "")
}

// add appends o unless its address cannot be fetched or is offered already.
func add(offers []domain.Offer, o domain.Offer) []domain.Offer {
	if !news.IsWebLink(o.URL) || slices.ContainsFunc(offers, func(x domain.Offer) bool { return x.URL == o.URL }) {
		return offers
	}
	return append(offers, o)
}

// width reads a width the feed wrote; zero when it is not a positive number.
func width(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 {
		return 0
	}
	return n
}
