package application

import (
	"remarkablepro-common/application/catalogue"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/choice"
	"remarkablepro-common/domain/news"

	"inkquirer/internal/domain"
)

// Wording of the sources screen (FR-025, FR-027, FR-030).
const (
	SourcesTitle = "Choose sources"
	KeepOneNote  = "At least one source stays on."
	NotSavedNote = "Not saved; it holds until the paper closes."
)

// Sources is the user's choice of sources over every section the paper
// could show: Names in screen order, Off those turned off and Note the line
// the screen says beneath them, if any.
type Sources struct {
	all   []news.Category
	Names []string
	Off   []string
	Note  string
}

// LoadSources is the choice the settings hold over the catalogue plus the
// user's own feeds (FR-019, FR-025): what cannot be used is logged and
// dropped (FR-031).
func LoadSources(st Settings, cat []news.Category, log logging.Logger) Sources {
	all := catalogue.Categories(st.Own, cat)
	names := domain.SourceNames(all, catalogue.OwnFeeds)
	off, ignored := choice.Usable(names, st.SourcesOff)
	if len(ignored) > 0 {
		log.Printf("settings: sources turned off but ignored: %v", ignored)
	}
	return Sources{all: all, Names: names, Off: off}
}

// Sections are the sections drawn from sources on (FR-028).
func (s Sources) Sections() []news.Category {
	return domain.Chosen(s.all, catalogue.OwnFeeds, s.Off)
}

// On reports, in screen order, whether each source is on.
func (s Sources) On() []bool { return choice.On(s.Names, s.Off) }

// Tap answers a tap on source i of the screen: the source turned on or off
// and the choice saved (FR-026); the last source on left on (FR-027); a
// choice that cannot be saved kept until the paper closes (FR-030). turnedOn
// reports that a source came on, so its feeds are wanted (FR-029).
func (s Sources) Tap(store SettingsStore, log logging.Logger, i int) (next Sources, turnedOn bool) {
	next = s
	next.Note = ""
	if i < 0 || i >= len(s.Names) {
		return next, false
	}
	off, refused := choice.Toggle(s.Names, s.Off, s.Names[i])
	if refused {
		next.Note = KeepOneNote
		return next, false
	}
	next.Off = off
	if err := store.SaveSourcesOff(off); err != nil {
		log.Printf("saving the sources: %v", err)
		next.Note = NotSavedNote
	}
	return next, len(off) < len(s.Off)
}
