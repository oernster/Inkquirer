package app

import (
	"context"
	"image"
	"testing"
	"time"

	"remarkablepro-common/application/story"
	"remarkablepro-common/testkit"

	"inkquirer/internal/application"
	"inkquirer/internal/domain"
)

// heldPictures, heldStories and heldArticles note how many holds there are
// when asked.
type heldPictures struct {
	fakePictures
	holds *testkit.Holds
	seen  chan int
}

func (h heldPictures) Picture(ctx context.Context, link string) (image.Image, error) {
	select {
	case h.seen <- h.holds.Held():
	default: // the first picture asked for has said it
	}
	return h.fakePictures.Picture(ctx, link)
}

type heldStories struct {
	application.StorySource
	holds *testkit.Holds
	seen  chan int
}

func (h heldStories) Stories(ctx context.Context, url string) ([]domain.Story, error) {
	select {
	case h.seen <- h.holds.Held():
	default: // the first feed asked has said it
	}
	return h.StorySource.Stories(ctx, url)
}

type heldArticles struct {
	holds *testkit.Holds
	seen  chan int
}

func (h heldArticles) Article(context.Context, string) ([]story.Part, error) {
	h.seen <- h.holds.Held()
	return []story.Part{{Text: "The full text."}}, nil
}

// letGo waits for the last hold to be released.
func letGo(t *testing.T, holds *testkit.Holds, after string) {
	t.Helper()
	for deadline := time.Now().Add(testkit.WaitLimit); holds.Held() != 0; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("%d holds left after %s", holds.Held(), after)
		}
	}
}

// FR-014: the tablet is held awake while an edition, its pictures or a story
// is fetched, since a sleeping one fetches nothing; it is let go afterwards.
func TestTheTabletIsHeldAwakeWhileFetching(t *testing.T) {
	t.Parallel()
	holds, gate := &testkit.Holds{}, make(chan struct{})
	pics, feeds, texts := make(chan int, 1), make(chan int, 1), make(chan int, 1)
	r := start(t, func(d *Deps) {
		d.Awake = holds.Hold
		d.Store.(*store).kept = kept(storyOf("Kept", true))
		d.Pictures = heldPictures{fakePictures{gate: gate}, holds, pics}
		d.Stories = heldStories{StorySource: d.Stories, holds: holds, seen: feeds}
		d.Articles = heldArticles{holds, texts}
	})
	r.expect(t, "page:Top stories:Kept:0:1")
	if held := <-pics; held != 1 {
		t.Errorf("%d holds while a picture is fetched", held)
	}
	close(gate)
	r.expect(t, "page:Top stories:Kept:1:0")
	letGo(t, holds, "the pictures")
	r.refresh(t)
	if held := <-feeds; held != 1 {
		t.Errorf("%d holds during a refresh", held)
	}
	r.expect(t, "page:Top stories:Fresh:0:0")
	letGo(t, holds, "the refresh")
	r.screen.Tap(centre(geo.Lead()))
	if held := <-texts; held != 1 {
		t.Errorf("%d holds while a story is fetched", held)
	}
	r.expect(t, "story:Fresh:0:"+story.Fetching)
	r.expect(t, "story:Fresh:0:")
	letGo(t, holds, "the story")
}

// FR-014, FR-016: the pictures are fetched to the last and the tablet let go
// while a story, whose loop takes no answers, is being read.
func TestPicturesAreFetchedBehindAStory(t *testing.T) {
	t.Parallel()
	holds, gate := &testkit.Holds{}, make(chan struct{})
	r := start(t, func(d *Deps) {
		d.Awake = holds.Hold
		d.Store.(*store).kept = kept(storyOf("Kept", true))
		d.Pictures = fakePictures{gate: gate}
	})
	r.expect(t, "page:Top stories:Kept:0:1")
	r.screen.Tap(centre(geo.Lead()))
	r.expect(t, "story:Kept:0:"+story.Fetching)
	r.expect(t, "story:Kept:0:")
	close(gate)
	letGo(t, holds, "the pictures")
	r.screen.Tap(centre(geo.StoryBack))
	r.expect(t, "page:Top stories:Kept:0:1")
	r.expect(t, "page:Top stories:Kept:1:0")
}
