// Command screenshot draws the newspaper's front page on a computer from
// real data, for the pictures in the README and on the project site: it
// wires the app's own adapters and hands them to ui/shot.
//
//	go run ./cmd/screenshot -out docs
package main

import (
	"context"
	"flag"
	"fmt"
	"image/png"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/runtime"
	"remarkablepro-common/ui/screens"

	"inkquirer"
	"inkquirer/internal/application"
	"inkquirer/internal/infrastructure/keep"
	"inkquirer/internal/infrastructure/stories"
	"inkquirer/internal/ui/shot"
)

func main() {
	out := flag.String("out", ".", "the folder the pictures are written to")
	section := flag.String("section", "", "the section drawn; the front page when none is named")
	off := flag.String("off", "", "sources left out, by name, separated by commas")
	flag.Parse()
	if err := run(*out, *section, names(*off)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// names are the comma-separated names in list, each trimmed; none for an
// empty list.
func names(list string) []string {
	var out []string
	for _, n := range strings.Split(list, ",") {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}
	return out
}

func run(out, section string, off []string) error {
	scratch, err := os.MkdirTemp("", "inkquirer-screenshot")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)

	info, err := screens.NewInfo(screens.Files{Manifest: inkquirer.Manifest, Logo: inkquirer.Logo, Subtitle: application.Subtitle, Version: inkquirer.Version, Licence: inkquirer.Licence, Address: inkquirer.LicenceAddress})
	if err != nil {
		return fmt.Errorf("about: %w", err)
	}
	lg := log.Default()
	client := &http.Client{Timeout: application.FetchTimeout}
	store := keep.New(scratch)
	shots, err := shot.Draw(context.Background(), shot.Deps{
		Stories:   stories.New(client),
		Store:     store,
		Pictures:  store.Pictures(picture.Within(client, keep.Limits()), lg),
		Catalogue: feeds.Catalogue,
		Local:     func(t time.Time) time.Time { return t.Local() },
		Now:       runtime.SystemClock{}.Now(),
		Log:       lg,
		About:     info.About,
		Section:   section,
		Off:       off,
	})
	if err != nil {
		return err
	}
	for _, sh := range shots {
		if err := save(filepath.Join(out, sh.Name), sh); err != nil {
			return err
		}
	}
	return nil
}

func save(path string, sh shot.Shot) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, sh.Image); err != nil {
		f.Close()
		return err
	}
	fmt.Println("wrote", path)
	return f.Close()
}
