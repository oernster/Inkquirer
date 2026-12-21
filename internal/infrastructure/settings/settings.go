// Package settings reads the newspaper's settings file: the owner's own
// feeds under the "feeds" key, in the shape the dashboard's file keeps them
// (FR-019). The newspaper never writes it.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/feeds"
)

// File implements the application's SettingsStore over one file.
type File struct{ path string }

// New reads the settings file at path.
func New(path string) File { return File{path: path} }

type file struct {
	Feeds []feeds.Entry `json:"feeds"`
}

// OwnFeeds is the feeds the file lists: none when there is no file. A file
// that cannot be read, is not JSON or lists a feed that cannot be used is an
// error naming the file and what is wrong.
func (s File) OwnFeeds() ([]news.Feed, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("settings file %s: %w", s.path, err)
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("settings file %s is not valid JSON: %w", s.path, err)
	}
	own := feeds.Listed(f.Feeds)
	if err := news.CheckFeeds(own, 0); err != nil {
		return nil, fmt.Errorf("settings file %s: feeds: %w", s.path, err)
	}
	return own, nil
}
