package settings

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/news"
)

// write puts body in a settings file in a fresh folder and returns its path.
func write(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// FR-019: the feeds a file lists come back in its order; keys the newspaper
// does not read are let be.
func TestTheOwnersFeedsAreRead(t *testing.T) {
	t.Parallel()
	path := write(t, `{"placeName":"Somewhere","feeds":[{"name":"One","url":"https://example.com/one"},{"name":"Two","url":"https://example.com/two"}]}`)
	st, err := New(path).Read()
	got := st.Own
	want := []news.Feed{{Name: "One", URL: "https://example.com/one"}, {Name: "Two", URL: "https://example.com/two"}}
	if err != nil || len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, %v", got, err)
	}
}

// A missing file and a file listing no feeds each mean no own feeds, not a fault.
func TestNoFileMeansNoOwnFeeds(t *testing.T) {
	t.Parallel()
	for _, path := range []string{filepath.Join(t.TempDir(), "absent.json"), write(t, `{}`)} {
		if got, err := New(path).Read(); err != nil || len(got.Own) != 0 || got.SourcesOff != nil {
			t.Errorf("%s: got %v, %v", path, got, err)
		}
	}
}

// A file that cannot be read, is not JSON or lists a feed that cannot be used
// is an error naming the file.
func TestABrokenFileIsAnErrorNamingIt(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"not JSON":    write(t, `{"feeds":`),
		"bad address": write(t, `{"feeds":[{"name":"One","url":"http://example.com/one"}]}`),
		"a folder":    t.TempDir(),
	}
	for name, path := range cases {
		_, err := New(path).Read()
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

// FR-026: the sources turned off are saved under their own key, the rest of
// the file kept; every source on is saved as an empty list; with no file one
// is made.
func TestTheSourcesTurnedOffAreSavedAndReadBack(t *testing.T) {
	t.Parallel()
	path := write(t, `{"placeName":"Somewhere","feeds":[{"name":"One","url":"https://example.com/one"}]}`)
	store := New(path)
	if err := store.SaveSourcesOff([]string{"Sample Press"}); err != nil {
		t.Fatalf("saving: %v", err)
	}
	got, err := store.Read()
	if err != nil || !slices.Equal(got.SourcesOff, []string{"Sample Press"}) || len(got.Own) != 1 {
		t.Fatalf("read back %+v, %v", got, err)
	}
	if raw, _ := os.ReadFile(path); !strings.Contains(string(raw), "Somewhere") {
		t.Error("a key the newspaper does not read was dropped")
	}
	if err := store.SaveSourcesOff(nil); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(path); !strings.Contains(string(raw), `"sourcesOff": []`) {
		t.Errorf("every source on was saved as %s", raw)
	}
	fresh := New(filepath.Join(t.TempDir(), "inkquirer", "settings.json"))
	if err := fresh.SaveSourcesOff([]string{"NASA"}); err != nil {
		t.Fatalf("saving with no file: %v", err)
	}
	if got, err := fresh.Read(); err != nil || !slices.Equal(got.SourcesOff, []string{"NASA"}) {
		t.Errorf("the new file read back %+v, %v", got, err)
	}
}
