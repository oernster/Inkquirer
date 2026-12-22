package domain

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/news"
)

const ownName = "My feeds"

// sampleSections stand in for the catalogue: two sections sharing a
// publisher, one of a single publisher, then the user's own feeds.
var sampleSections = []news.Category{
	{Name: "Top", Feeds: []news.Feed{{Name: "A top", URL: "https://a.example/top", Publisher: "Alpha"}}},
	{Name: "World", Feeds: []news.Feed{
		{Name: "A world", URL: "https://a.example/world", Publisher: "Alpha"},
		{Name: "B world", URL: "https://b.example/world", Publisher: "Beta"},
	}},
	{Name: "Space", Feeds: []news.Feed{{Name: "G space", URL: "https://g.example/space", Publisher: "Gamma"}}},
	{Name: ownName, Feeds: []news.Feed{{Name: "Mine", URL: "https://mine.example/rss", Publisher: "Alpha"}}},
}

var sampleNames = []string{"Alpha", "Beta", "Gamma", ownName}

func names(sections []news.Category) []string {
	out := make([]string, len(sections))
	for i, c := range sections {
		out[i] = c.Name
	}
	return out
}

// FR-025: the sources in the order first named, the user's section one
// source whatever its feeds' publishers.
func TestTheSourcesAreListedInTheOrderFirstNamed(t *testing.T) {
	t.Parallel()
	if got := SourceNames(sampleSections, ownName); !slices.Equal(got, sampleNames) {
		t.Errorf("sources %v, want %v", got, sampleNames)
	}
	ownFirst := append(sampleSections[len(sampleSections)-1:], sampleSections[:len(sampleSections)-1]...)
	if got := SourceNames(ownFirst, ownName); !slices.Equal(got, sampleNames) {
		t.Errorf("with the user's section first: %v, want %v", got, sampleNames)
	}
}

// FR-028: sections hold only feeds of sources on; a section left empty goes.
func TestSectionsHoldOnlyTheSourcesOn(t *testing.T) {
	t.Parallel()
	got := Chosen(sampleSections, ownName, []string{"Alpha"})
	if !slices.Equal(names(got), []string{"World", "Space", ownName}) {
		t.Fatalf("sections %v", names(got))
	}
	if len(got[0].Feeds) != 1 || got[0].Feeds[0].Publisher != "Beta" {
		t.Errorf("World holds %v", got[0].Feeds)
	}
	if len(got[2].Feeds) != 1 {
		t.Error("the user's feed went with its publisher")
	}
	if got := Chosen(sampleSections, ownName, []string{ownName}); !slices.Equal(names(got), []string{"Top", "World", "Space"}) {
		t.Errorf("with the user's feeds off: %v", names(got))
	}
	if got := Chosen(sampleSections, ownName, nil); len(got) != len(sampleSections) || len(got[1].Feeds) != 2 {
		t.Errorf("with every source on: %v", got)
	}
}
