package keep

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/picture"

	"inkquirer/internal/domain"
)

var (
	errDown = errors.New("down")
	morning = time.Date(2026, 12, 21, 7, 15, 0, 0, time.UTC)
)

type logLines struct{ lines *[]string }

func (l logLines) Printf(format string, args ...any) {
	*l.lines = append(*l.lines, fmt.Sprintf(format, args...))
}

// fakeFetcher answers each address with its body; a missing one fails.
type fakeFetcher struct {
	bodies map[string][]byte
	asked  *[]string
}

func (f fakeFetcher) Bytes(_ context.Context, link string) ([]byte, error) {
	*f.asked = append(*f.asked, link)
	b, ok := f.bodies[link]
	if !ok {
		return nil, errDown
	}
	return b, nil
}

func encoded(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sampleEdition() domain.Edition {
	lead := domain.Story{
		Headline:  news.Headline{Title: "Lead", Description: "Words.", Published: morning, Link: "https://example.com/lead"},
		Publisher: "BBC",
		Pictures:  []domain.Offer{{URL: "https://example.com/240.jpg", Width: 240}, {URL: "https://example.com/1536.jpg", Width: 1536, Guessed: true}},
	}
	plain := domain.Story{Headline: news.Headline{Title: "Plain", Published: morning}}
	return domain.Edition{}.Next([]domain.Fetch{
		{URL: "https://example.com/a", Stories: []domain.Story{lead}},
		{URL: "https://example.com/b", Stories: []domain.Story{plain}},
	}, morning)
}

// FR-016: the edition kept is the edition read back, at start; before any
// is kept, the paper starts empty without a fault.
func TestTheKeptEditionIsTheOneSaved(t *testing.T) {
	t.Parallel()
	s := New(filepath.Join(t.TempDir(), "kept"))
	if ed, err := s.Load(); err != nil || len(ed.Feeds) != 0 {
		t.Fatalf("before any save: %+v, %v", ed, err)
	}
	want := sampleEdition()
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("read back %+v, %v; want %+v", got, err, want)
	}
}

func TestAnEditionInAnotherFormIsRefused(t *testing.T) {
	t.Parallel()
	for body, want := range map[string]error{`{"format":99,"feeds":[]}`: ErrFormat, `not json`: nil} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, editionFile), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := New(dir).Load()
		if err == nil || (want != nil && !errors.Is(err, want)) {
			t.Errorf("%s read with %v", body, err)
		}
	}
	if _, err := New(t.TempDir()).Load(); err != nil {
		t.Errorf("an empty folder: %v", err)
	}
	beneath := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(beneath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, editionFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := New(folder).Load(); err == nil {
		t.Error("a folder in place of the edition read as one")
	}
	if err := New(filepath.Join(beneath, "kept")).Save(sampleEdition()); err == nil {
		t.Error("an edition saved beneath a file")
	}
}

// FR-016: a picture is fetched once, then read from the tablet; a kept one
// that no longer reads is fetched again. Saving an edition removes every
// kept picture it no longer offers (3.4).
func TestPicturesAreKeptWhileTheEditionOffersThem(t *testing.T) {
	t.Parallel()
	s := New(t.TempDir())
	body := encoded(t)
	asked, lines := []string{}, []string{}
	pics := s.Pictures(fakeFetcher{bodies: map[string][]byte{"https://example.com/240.jpg": body, "https://example.com/gone.jpg": body}, asked: &asked}, logLines{&lines})
	for range 2 {
		if _, err := pics.Picture(context.Background(), "https://example.com/240.jpg"); err != nil {
			t.Fatal(err)
		}
	}
	if len(asked) != 1 {
		t.Fatalf("fetched %q, want once", asked)
	}
	kept := filepath.Join(s.dir, picturesDir, pictureName("https://example.com/240.jpg"))
	if err := os.WriteFile(kept, []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := pics.Picture(context.Background(), "https://example.com/240.jpg"); err != nil || len(asked) != 2 {
		t.Fatalf("a damaged kept picture: %v, fetched %q", err, asked)
	}
	if _, err := pics.Picture(context.Background(), "https://example.com/gone.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(sampleEdition()); err != nil {
		t.Fatal(err)
	}
	left, _ := os.ReadDir(filepath.Join(s.dir, picturesDir))
	if len(left) != 1 || left[0].Name() != pictureName("https://example.com/240.jpg") {
		t.Fatalf("kept after the save: %v", left)
	}
	if size, err := s.Size(); err != nil || size <= int64(len(body)) {
		t.Fatalf("size %d, %v", size, err)
	}
	if len(lines) != 0 {
		t.Fatalf("log %q", lines)
	}
}

// FR-011 and NFR-PIC-001: a picture that cannot be fetched, cannot be read or
// is over the limit is refused; one that cannot be kept is still drawn, the
// failure logged.
func TestAPictureThatCannotBeHadOrKept(t *testing.T) {
	t.Parallel()
	over := append(encoded(t), bytes.Repeat([]byte{0}, MaxPictureBytes)...)
	asked, lines := []string{}, []string{}
	f := fakeFetcher{bodies: map[string][]byte{"https://example.com/bad": []byte("not a picture"), "https://example.com/big": over}, asked: &asked}
	pics := New(t.TempDir()).Pictures(f, logLines{&lines})
	for _, link := range []string{"https://example.com/none", "https://example.com/bad", "https://example.com/big"} {
		if _, err := pics.Picture(context.Background(), link); err == nil {
			t.Errorf("%s gave a picture", link)
		}
	}
	if _, err := pics.Picture(context.Background(), "https://example.com/big"); !errors.Is(err, picture.ErrTooLarge) {
		t.Errorf("an oversize picture: %v", err)
	}
	// Amendment 1: a picture the size of New Scientist's largest measured
	// (2,315,724 bytes) is drawn.
	const newScientistLargest = 2315724
	png := encoded(t)
	f.bodies["https://example.com/ns"] = append(png, bytes.Repeat([]byte{0}, newScientistLargest-len(png))...)
	if _, err := pics.Picture(context.Background(), "https://example.com/ns"); err != nil {
		t.Errorf("New Scientist's largest picture was refused: %v", err)
	}
	beneath := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(beneath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	f.bodies["https://example.com/ok"] = encoded(t)
	unkept := New(beneath).Pictures(f, logLines{&lines})
	if _, err := unkept.Picture(context.Background(), "https://example.com/ok"); err != nil {
		t.Fatalf("a picture that cannot be kept was not drawn: %v", err)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "keeping picture") {
		t.Fatalf("log %q", lines)
	}
	if _, err := New(beneath).Size(); err != nil {
		t.Errorf("the size of a store that is a file: %v", err)
	}
}
