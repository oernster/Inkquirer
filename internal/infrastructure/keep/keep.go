// Package keep keeps the edition on the tablet (FR-016): its stories in one
// JSON file, written whole or not at all; each picture drawn from it is kept
// as the publisher sent it, in a folder beside, so the paper is whole with the
// network off. Saving a new edition removes every picture it no longer offers
// (REQUIREMENTS 3.4: the edition is replaced whole).
package keep

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/picture"

	"inkquirer/internal/domain"
)

const (
	// Format versions the edition file; another version is refused.
	Format      = 1
	editionFile = "edition.json"
	picturesDir = "pictures"
	pictureExt  = ".pic"
	// MaxPictureBytes is NFR-PIC-001: no picture over 2 MiB is read.
	MaxPictureBytes = 2 << 20
	// MaxPictureSide is NFR-PIC-002: no picture over 4000 pixels a side is
	// decoded.
	MaxPictureSide = 4000
)

// ErrFormat refuses an edition file written in another format.
var ErrFormat = errors.New("edition file in another format")

// Limits are the newspaper's picture limits.
func Limits() picture.Limits { return picture.Limits{Bytes: MaxPictureBytes, Side: MaxPictureSide} }

// Store implements the application's EditionStore in a folder of its own.
type Store struct{ dir string }

// New builds the store over dir, which is made at the first save.
func New(dir string) Store { return Store{dir: dir} }

type offerFile struct {
	URL     string `json:"url"`
	Width   int    `json:"width,omitempty"`
	Guessed bool   `json:"guessed,omitempty"`
}

type storyFile struct {
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	Published   time.Time   `json:"published"`
	Link        string      `json:"link,omitempty"`
	Publisher   string      `json:"publisher,omitempty"`
	Pictures    []offerFile `json:"pictures,omitempty"`
}

type feedFile struct {
	URL     string      `json:"url"`
	Fetched time.Time   `json:"fetched"`
	Stories []storyFile `json:"stories"`
}

type editionFileShape struct {
	Format int        `json:"format"`
	Feeds  []feedFile `json:"feeds"`
}

// Load reads the kept edition. No file yet is an empty edition, not a fault.
func (s Store) Load() (domain.Edition, error) {
	raw, err := os.ReadFile(filepath.Join(s.dir, editionFile))
	if errors.Is(err, fs.ErrNotExist) {
		return domain.Edition{}, nil
	}
	if err != nil {
		return domain.Edition{}, err
	}
	var f editionFileShape
	if err := json.Unmarshal(raw, &f); err != nil {
		return domain.Edition{}, err
	}
	if f.Format != Format {
		return domain.Edition{}, fmt.Errorf("%w: %d, want %d", ErrFormat, f.Format, Format)
	}
	ed := domain.Edition{Feeds: map[string]domain.FeedEdition{}}
	for _, feed := range f.Feeds {
		stories := make([]domain.Story, len(feed.Stories))
		for i, st := range feed.Stories {
			stories[i] = st.domain()
		}
		ed.Feeds[feed.URL] = domain.FeedEdition{Stories: stories, Fetched: feed.Fetched}
	}
	return ed, nil
}

// Save keeps ed whole, then removes each kept picture ed no longer offers.
func (s Store) Save(ed domain.Edition) error {
	f := editionFileShape{Format: Format, Feeds: []feedFile{}}
	offered := map[string]bool{}
	for url, feed := range ed.Feeds {
		file := feedFile{URL: url, Fetched: feed.Fetched, Stories: make([]storyFile, len(feed.Stories))}
		for i, st := range feed.Stories {
			file.Stories[i] = fileOf(st)
			for _, o := range st.Pictures {
				offered[pictureName(o.URL)] = true
			}
		}
		f.Feeds = append(f.Feeds, file)
	}
	out, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err := atomic.Write(filepath.Join(s.dir, editionFile), out); err != nil {
		return err
	}
	return s.prune(offered)
}

// prune removes each kept picture whose name is not offered. No pictures yet
// is nothing to remove.
func (s Store) prune(offered map[string]bool) error {
	entries, err := os.ReadDir(filepath.Join(s.dir, picturesDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failed []error
	for _, e := range entries {
		if !offered[e.Name()] {
			failed = append(failed, os.Remove(filepath.Join(s.dir, picturesDir, e.Name())))
		}
	}
	return errors.Join(failed...)
}

func fileOf(st domain.Story) storyFile {
	f := storyFile{
		Title: st.Title, Description: st.Description, Published: st.Published, Link: st.Link,
		Publisher: st.Publisher,
	}
	for _, o := range st.Pictures {
		f.Pictures = append(f.Pictures, offerFile(o))
	}
	return f
}

func (f storyFile) domain() domain.Story {
	st := domain.Story{
		Headline:  news.Headline{Title: f.Title, Description: f.Description, Published: f.Published, Link: f.Link},
		Publisher: f.Publisher,
	}
	for _, o := range f.Pictures {
		st.Pictures = append(st.Pictures, domain.Offer(o))
	}
	return st
}

// pictureName is the file a picture's address is kept under: the address
// hashed, since an address holds characters no file name may.
func pictureName(link string) string {
	sum := sha256.Sum256([]byte(link))
	return hex.EncodeToString(sum[:]) + pictureExt
}

// Fetcher is where a picture not yet kept comes from: the publisher's server.
type Fetcher interface {
	Bytes(ctx context.Context, link string) ([]byte, error)
}

// Pictures implements story.Pictures over the kept pictures: a kept one is
// read from the tablet, any other fetched, read and kept. A picture that
// cannot be kept is still drawn; the failure is logged.
type Pictures struct {
	dir    string
	fetch  Fetcher
	limits picture.Limits
	log    logging.Logger
}

// Pictures builds the picture source over this store's folder.
func (s Store) Pictures(fetch Fetcher, log logging.Logger) Pictures {
	return Pictures{dir: filepath.Join(s.dir, picturesDir), fetch: fetch, limits: Limits(), log: log}
}

// Picture is the picture at link, kept or fetched.
func (p Pictures) Picture(ctx context.Context, link string) (image.Image, error) {
	path := filepath.Join(p.dir, pictureName(link))
	if body, err := p.read(path); err == nil {
		if img, err := p.limits.Decode(body); err == nil {
			return img, nil
		}
	}
	body, err := p.fetch.Bytes(ctx, link)
	if err != nil {
		return nil, err
	}
	img, err := p.limits.Decode(body)
	if err != nil {
		return nil, err
	}
	if err := atomic.Write(path, body); err != nil {
		p.log.Printf("keeping picture %s: %v", link, err)
	}
	return img, nil
}

// read reads a kept picture, no more than the byte limit and one byte, so a
// file grown on disk is refused rather than read whole.
func (p Pictures) read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, int64(p.limits.Bytes)+1))
}

// Size is the bytes the kept edition takes on the tablet (NFR-STORE-001).
func (s Store) Size() (int64, error) {
	var total int64
	err := filepath.WalkDir(s.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			total += info.Size()
		}
		return err
	})
	return total, err
}
