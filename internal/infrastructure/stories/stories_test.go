package stories

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/testkit"

	"inkquirer/internal/domain"
)

// A synthetic feed with each picture form measured on 2026-12-21; the
// addresses are shaped as each publisher's are, the text is invented.
const sampleFeed = `<?xml version="1.0"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/" xmlns:content="http://purl.org/rss/1.0/modules/content/">
<channel><title>Sample paper</title>
<item><title>Thumbnail</title><link>https://example.com/b</link>
<media:thumbnail width="240" height="135" url="https://ichef.bbci.co.uk/ace/standard/240/cpsprodpb/a/live/b.jpg"/></item>
<item><title>Sizes</title><link>https://example.com/g</link>
<media:content width="140" url="https://example.com/140.jpg"/><media:content width="460" url="https://example.com/460.jpg"/></item>
<item><title>Unsized</title><link>https://example.com/i</link>
<media:content url="https://example.com/i.jpg?width=1200" type="image/jpeg" medium="image"/></item>
<item><title>In the HTML</title><link>https://example.com/n</link>
<description>No picture here.</description>
<content:encoded><![CDATA[<p><img width="2048" src="https://example.com/n.jpg?w=2048"
 srcset="https://example.com/n.jpg?w=2048 2048w, https://example.com/n-300.jpg 300w, https://example.com/n.jpg?w=2048 2048w, odd"></p>
<img src="https://example.com/second.jpg">]]></content:encoded></item>
<item><title>None</title><link>https://example.com/p</link><description>Words only.</description></item>
<item><title></title><description>No title, no story.</description></item>
</channel></rss>`

func TestEachFeedFormGivesItsPictureSizes(t *testing.T) {
	t.Parallel()
	srv, _ := testkit.Serve(t, http.StatusOK, sampleFeed)
	got, err := New(srv.Client()).Stories(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 5 || got[0].Publisher != "Sample paper" || got[0].Title != "Thumbnail" {
		t.Fatalf("stories %+v", got)
	}
	bbc := got[0].Pictures
	if len(bbc) != len(domain.BBCWidths()) || bbc[0].Width != 240 || bbc[0].Guessed || !bbc[len(bbc)-1].Guessed {
		t.Errorf("the BBC picture was not widened: %+v", bbc)
	}
	for i, want := range [][]domain.Offer{
		{{URL: "https://example.com/140.jpg", Width: 140}, {URL: "https://example.com/460.jpg", Width: 460}},
		{{URL: "https://example.com/i.jpg?width=1200"}},
		{{URL: "https://example.com/n.jpg?w=2048", Width: 2048}, {URL: "https://example.com/n-300.jpg", Width: 300}},
		nil,
	} {
		if s := got[i+1]; !reflect.DeepEqual(s.Pictures, want) {
			t.Errorf("%s offers %+v, want %+v", s.Title, s.Pictures, want)
		}
	}
}

// FR-010: with no Media RSS picture and no full HTML, the description's first
// image is offered; a video, an address that is not a web link and an
// unreadable width give nothing or a width of zero.
func TestThePictureIsLookedForInTurn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		item feeds.Item
		want []domain.Offer
	}{
		{"tracking pixel passed over", feeds.Item{Encoded: `<img src="https://example.com/pixel.png"><img src="https://example.com/p.webp" alt="A sample">`},
			[]domain.Offer{{URL: "https://example.com/p.webp"}}},
		{"only a tracking pixel", feeds.Item{Encoded: `<img src="https://example.com/pixel.png">`}, nil},
		{"description", feeds.Item{Description: `<img src="https://example.com/d.jpg" width="-4">`},
			[]domain.Offer{{URL: "https://example.com/d.jpg"}}},
		{"video only", feeds.Item{Contents: []feeds.Media{{URL: "https://example.com/v.mp4", Medium: "video"}}}, nil},
		{"not a web link", feeds.Item{Thumbnails: []feeds.Media{{URL: "http://example.com/t.jpg", Width: "240"}}}, nil},
		{"no image in the HTML", feeds.Item{Encoded: "<p>Words.</p>", Description: "Words."}, nil},
		{"an image with no address", feeds.Item{Encoded: `<img alt="A sample">`}, nil},
	} {
		if got := Offers(c.item); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestAFeedThatCannotBeReadIsAnError(t *testing.T) {
	t.Parallel()
	srv, _ := testkit.Serve(t, http.StatusInternalServerError, "")
	if _, err := New(srv.Client()).Stories(context.Background(), srv.URL); err == nil {
		t.Fatal("HTTP 500 gave stories")
	}
}
