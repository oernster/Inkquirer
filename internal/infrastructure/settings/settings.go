// Package settings reads and writes the newspaper's settings file: the
// owner's own feeds under the "feeds" key, in the shape the dashboard's file
// keeps them (FR-019); the sources turned off sit under "sourcesOff"
// (FR-026). The newspaper writes only that second key, keeping the rest of
// the file as written.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"remarkablepro-common/domain/news"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/jsonkey"

	"inkquirer/internal/application"
)

// SourcesOffKey is the key holding the sources turned off.
const SourcesOffKey = "sourcesOff"

// File implements the application's SettingsStore over one file.
type File struct{ path string }

// New reads and writes the settings file at path.
func New(path string) File { return File{path: path} }

type file struct {
	Feeds      []feeds.Entry `json:"feeds"`
	SourcesOff []string      `json:"sourcesOff"`
}

// Read is what the file holds: nothing when there is no file. A file that
// cannot be read, is not JSON or lists a feed that cannot be used is an
// error naming the file and what is wrong.
func (s File) Read() (application.Settings, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return application.Settings{}, nil
	}
	if err != nil {
		return application.Settings{}, fmt.Errorf("settings file %s: %w", s.path, err)
	}
	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return application.Settings{}, fmt.Errorf("settings file %s is not valid JSON: %w", s.path, err)
	}
	own := feeds.Listed(f.Feeds)
	if err := news.CheckFeeds(own, 0); err != nil {
		return application.Settings{}, fmt.Errorf("settings file %s: feeds: %w", s.path, err)
	}
	return application.Settings{Own: own, SourcesOff: f.SourcesOff}, nil
}

// SaveSourcesOff rewrites only the sources turned off, an empty list when
// every source is on, making the file when there is none.
func (s File) SaveSourcesOff(off []string) error {
	if off == nil {
		off = []string{}
	}
	return jsonkey.Set(s.path, SourcesOffKey, off)
}
