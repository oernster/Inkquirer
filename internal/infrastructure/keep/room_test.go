package keep

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
)

// fullEdition is one feed whose stories each offer a picture of the largest
// size allowed, one more than the store has room for; with each picture's
// body by address.
func fullEdition(t *testing.T, description string) (domain.Edition, []string, map[string][]byte) {
	t.Helper()
	body := encoded(t)
	body = append(body, bytes.Repeat([]byte{0}, MaxPictureBytes-len(body))...)
	bodies := map[string][]byte{}
	var links []string
	var stories []domain.Story
	for i := range MaxKeptBytes/MaxPictureBytes + 1 {
		link := fmt.Sprintf("https://example.com/%d.jpg", i)
		links = append(links, link)
		bodies[link] = body
		stories = append(stories, domain.Story{
			Headline: news.Headline{Title: link, Description: description, Published: morning},
			Pictures: []domain.Offer{{URL: link}},
		})
	}
	return domain.Edition{}.Next([]domain.Fetch{{URL: "https://example.com/feed", Stories: stories}}, morning), links, bodies
}

func sizeWithin(t *testing.T, s Store, when string) {
	t.Helper()
	if size, err := s.Size(); err != nil || size >= MaxKeptBytes {
		t.Fatalf("%s: %d bytes kept, %v; want under %d", when, size, err, MaxKeptBytes)
	}
}

// NFR-STORE-001: a full edition of the largest pictures allowed stays within
// the room; the picture there is no room for is drawn all the same, the
// reason logged. A next edition whose stories take more room gives up kept
// pictures to stay within it.
func TestAFullEditionStaysWithinItsRoom(t *testing.T) {
	t.Parallel()
	s := New(t.TempDir())
	ed, links, bodies := fullEdition(t, "")
	if err := s.Save(ed); err != nil {
		t.Fatal(err)
	}
	asked, lines := []string{}, []string{}
	pics := s.Pictures(fakeFetcher{bodies: bodies, asked: &asked}, logLines{&lines})
	for _, link := range links {
		if _, err := pics.Picture(context.Background(), link); err != nil {
			t.Fatalf("%s was not drawn: %v", link, err)
		}
	}
	sizeWithin(t, s, "every picture drawn")
	if len(lines) == 0 || !strings.Contains(lines[0], ErrNoRoom.Error()) {
		t.Fatalf("log %q, want the picture there was no room for", lines)
	}

	wordy, _, _ := fullEdition(t, strings.Repeat("w", MaxPictureBytes/len(links)))
	if err := s.Save(wordy); err != nil {
		t.Fatal(err)
	}
	sizeWithin(t, s, "a longer edition saved")
	asked = nil
	if _, err := pics.Picture(context.Background(), links[0]); err != nil {
		t.Fatal(err)
	}
	if size, err := s.Size(); err != nil || size < MaxPictureBytes {
		t.Fatalf("%d bytes kept, %v: every picture was given up", size, err)
	}
}

// Stories that would take all the room by themselves are refused and the last
// edition stays.
func TestStoriesWithoutRoomLeaveTheLastEdition(t *testing.T) {
	t.Parallel()
	s := New(t.TempDir())
	last := sampleEdition()
	if err := s.Save(last); err != nil {
		t.Fatal(err)
	}
	wordy, _, _ := fullEdition(t, "")
	stories := wordy.Feeds["https://example.com/feed"].Stories
	stories[0].Description = strings.Repeat("w", MaxKeptBytes)
	if err := s.Save(wordy); !errors.Is(err, ErrNoRoom) {
		t.Fatalf("stories too long to keep were saved with %v", err)
	}
	if got, err := s.Load(); err != nil || !reflect.DeepEqual(got, last) {
		t.Fatalf("the last edition was lost: %v", err)
	}
}
