package application

import (
	"context"
	"image"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
)

// FetchTimeout bounds each fetch, a feed or a picture (NFR-NET-001).
const FetchTimeout = 20 * time.Second

// RefreshEvery is the time between two editions (FR-014).
const RefreshEvery = domain.RefreshInterval

// Kept is the edition kept on the tablet, drawn at start before the first
// fetch (FR-016). An edition that cannot be read is logged and the paper
// starts empty.
func Kept(store EditionStore, log logging.Logger) domain.Edition {
	ed, err := store.Load()
	if err != nil {
		log.Printf("reading the kept edition: %v", err)
		return domain.Edition{}
	}
	return ed
}

// Refresh fetches every feed of every section once (FR-014), each failure
// logged and the feed's last stories kept (FR-015), then keeps the new
// edition on the tablet. It answers once every section is fetched, so the
// screen draws a whole edition.
func Refresh(ctx context.Context, src StorySource, store EditionStore, log logging.Logger,
	sections []news.Category, last domain.Edition, at time.Time) domain.Edition {
	seen := map[string]bool{}
	var fetches []domain.Fetch
	for _, c := range sections {
		for _, f := range c.Feeds {
			if seen[f.URL] {
				continue
			}
			seen[f.URL] = true
			stories, err := fetchStories(ctx, src, f.URL)
			if err != nil {
				log.Printf("feed %s: %v", f.Name, err)
			}
			fetches = append(fetches, domain.Fetch{URL: f.URL, Stories: domain.Credited(stories, f.Publisher), Err: err})
		}
	}
	next := last.Next(fetches, at)
	if err := store.Save(next); err != nil {
		log.Printf("keeping the edition: %v", err)
	}
	return next
}

// Picture fetches a story's picture for a space width pixels wide: the size
// the rules choose (FR-009, FR-022), then the size the feed named when a
// guessed one fails (FR-023). ok is false when the story has no picture or
// none could be had (FR-011); each failure is logged.
func Picture(ctx context.Context, pics story.Pictures, log logging.Logger, s domain.Story, width int) (img image.Image, ok bool) {
	offer, ok := domain.Choose(s.Pictures, width)
	for ok {
		img, err := fetchPicture(ctx, pics, offer.URL)
		if err == nil {
			return img, true
		}
		log.Printf("picture %s: %v", offer.URL, err)
		offer, ok = domain.Fallback(s.Pictures, width, offer)
	}
	return nil, false
}

func fetchStories(ctx context.Context, src StorySource, url string) ([]domain.Story, error) {
	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()
	return src.Stories(ctx, url)
}

func fetchPicture(ctx context.Context, pics story.Pictures, link string) (image.Image, error) {
	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()
	return pics.Picture(ctx, link)
}
