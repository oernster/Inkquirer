package domain

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/news"
)

const ownName = "My feeds"

// sampleSections stand in for the catalogue: two sections sharing a
// publisher, one of a single publisher, then the owner's own feeds.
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

// FR-025: the sources in the order first named, the owner's section one
// source whatever its feeds' publishers.
func TestTheSourcesAreListedInTheOrderFirstNamed(t *testing.T) {
	t.Parallel()
	if got := SourceNames(sampleSections, ownName); !slices.Equal(got, sampleNames) {
		t.Errorf("sources %v, want %v", got, sampleNames)
	}
	ownFirst := append(sampleSections[len(sampleSections)-1:], sampleSections[:len(sampleSections)-1]...)
	if got := SourceNames(ownFirst, ownName); !slices.Equal(got, sampleNames) {
		t.Errorf("with the owner's section first: %v, want %v", got, sampleNames)
	}
}

// FR-026, FR-027: a tap turns a source off, a second turns it on; the last
// source on cannot be turned off.
func TestASourceTurnsOffAndOnButTheLastStaysOn(t *testing.T) {
	t.Parallel()
	off, refused := Toggle(sampleNames, nil, "Gamma")
	if refused || !slices.Equal(off, []string{"Gamma"}) {
		t.Fatalf("turning Gamma off gave %v, refused %v", off, refused)
	}
	off, _ = Toggle(sampleNames, off, "Alpha")
	if !slices.Equal(off, []string{"Alpha", "Gamma"}) {
		t.Errorf("the choice is not kept in screen order: %v", off)
	}
	on, refused := Toggle(sampleNames, off, "Gamma")
	if refused || !slices.Equal(on, []string{"Alpha"}) {
		t.Errorf("turning Gamma on gave %v, refused %v", on, refused)
	}
	if none, _ := Toggle(sampleNames, on, "Alpha"); none != nil {
		t.Errorf("every source on is %#v, want none", none)
	}
	if !slices.Equal(off, []string{"Alpha", "Gamma"}) {
		t.Errorf("turning on changed the choice it was given: %v", off)
	}
	last := []string{"Alpha", "Beta", "Gamma"}
	if got, refused := Toggle(sampleNames, last, ownName); !refused || !slices.Equal(got, last) {
		t.Errorf("turning off the last source gave %v, refused %v", got, refused)
	}
	if got := On(sampleNames, last); !slices.Equal(got, []bool{false, false, false, true}) {
		t.Errorf("on %v", got)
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
		t.Error("the owner's feed went with its publisher")
	}
	if got := Chosen(sampleSections, ownName, []string{ownName}); !slices.Equal(names(got), []string{"Top", "World", "Space"}) {
		t.Errorf("with the owner's feeds off: %v", names(got))
	}
	if got := Chosen(sampleSections, ownName, nil); len(got) != len(sampleSections) || len(got[1].Feeds) != 2 {
		t.Errorf("with every source on: %v", got)
	}
}

// FR-031: a saved choice the sections cannot use is dropped and said.
func TestASavedChoiceThatCannotBeUsedIsDropped(t *testing.T) {
	t.Parallel()
	off, ignored := Usable(sampleNames, []string{"Gamma", "Example Times", "Alpha", "Gamma"})
	if !slices.Equal(off, []string{"Alpha", "Gamma"}) || !slices.Equal(ignored, []string{"Example Times", "Gamma"}) {
		t.Errorf("off %v, ignored %v", off, ignored)
	}
	all := []string{ownName, "Gamma", "Beta", "Alpha"}
	if off, ignored := Usable(sampleNames, all); off != nil || !slices.Equal(ignored, all) {
		t.Errorf("every source off gave off %v, ignored %v", off, ignored)
	}
	if off, ignored := Usable(sampleNames, nil); off != nil || ignored != nil {
		t.Errorf("nothing saved gave off %v, ignored %v", off, ignored)
	}
	if off, _ := Usable(nil, []string{"Alpha"}); off != nil {
		t.Errorf("with no sources at all: %v", off)
	}
}
