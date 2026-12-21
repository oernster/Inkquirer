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

// SettingsStore reads the owner's own feeds from the settings file (FR-019):
// none when there is no file; an error names what is wrong with one.
type SettingsStore interface {
	OwnFeeds() ([]news.Feed, error)
}

// EditionStore keeps the latest edition on the tablet (FR-016).
type EditionStore interface {
	Load() (domain.Edition, error)
	Save(domain.Edition) error
}
