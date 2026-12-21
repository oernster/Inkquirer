// Package application is what the newspaper does: fetch an edition, keep it,
// compose a section page from it and fetch a story's picture. It reaches the
// network and the disk only through the ports below; the shared story
// package's ports read a story's page and its pictures.
package application

import (
	"context"

	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
)

// StorySource reads one feed's stories, each with its picture sizes on offer.
type StorySource interface {
	Stories(ctx context.Context, url string) ([]domain.Story, error)
}

// Settings is what the settings file holds for the newspaper: the owner's
// own feeds (FR-019) and the sources turned off (FR-026).
type Settings struct {
	Own        []news.Feed
	SourcesOff []string
}

// SettingsStore reads the settings file, nothing when there is none and an
// error naming what is wrong with one; it saves the sources turned off,
// keeping the rest of the file.
type SettingsStore interface {
	Read() (Settings, error)
	SaveSourcesOff(off []string) error
}

// EditionStore keeps the latest edition on the tablet (FR-016).
type EditionStore interface {
	Load() (domain.Edition, error)
	Save(domain.Edition) error
}
