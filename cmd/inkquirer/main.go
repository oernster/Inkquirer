// Command inkquirer is the composition root: it builds every adapter, hands
// them to the run loop and owns nothing else.
package main

import (
	"context"
	"fmt"
	"image"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"remarkablepro-common/infrastructure/article"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/feeds"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/infrastructure/runtime"
	"remarkablepro-common/ui/screens"

	"inkquirer"
	"inkquirer/internal/application"
	"inkquirer/internal/infrastructure/keep"
	"inkquirer/internal/infrastructure/settings"
	"inkquirer/internal/infrastructure/stories"
	"inkquirer/internal/ui/app"
	"inkquirer/internal/ui/layout"
	"inkquirer/internal/ui/paint"
)

const (
	appName      = "inkquirer"
	settingsFile = "settings.json"
	editionDir   = "edition"
	logFile      = "inkquirer.log"
	keyVariable  = "QTFB_KEY"
	keyBits      = 32
)

func main() {
	os.Exit(run())
}

func run() int {
	configDir, cacheDir, err := dirs()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	log, err := runtime.OpenLog(filepath.Join(cacheDir, logFile))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer log.Close()
	if err := log.KeepStderr(); err != nil {
		log.Printf("keeping stderr: %v", err)
	}
	log.Printf("%s %s starting", appName, strings.TrimSpace(inkquirer.Version))

	// Without the key there is no window to say anything in, so the log is
	// the only place this can be read.
	key, err := strconv.ParseInt(os.Getenv(keyVariable), 10, keyBits)
	if err != nil {
		log.Printf("%s is missing or not a number (%v); start the app from AppLoad", keyVariable, err)
		return 1
	}
	// The surface keeps the portrait size, the panel's own shape, for the
	// whole run; qtfb turns each frame to the way the tablet is held (FR-020).
	screen, err := qtfb.Open(int32(key), image.Pt(layout.Portrait.Width, layout.Portrait.Height), log)
	if err != nil {
		log.Printf("opening the screen: %v", err)
		return 1
	}
	defer screen.Close()
	info, err := screens.NewInfo(screens.Files{Manifest: inkquirer.Manifest, Logo: inkquirer.Logo, Subtitle: application.Subtitle, Version: inkquirer.Version, Licence: inkquirer.Licence, Address: inkquirer.LicenceAddress})
	if err != nil {
		log.Printf("about: %v", err)
	}
	landscape, err := paint.New(layout.Landscape, info.About)
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	portrait, err := paint.New(layout.Portrait, info.About)
	if err != nil {
		log.Printf("%v", err)
		return 1
	}

	client := &http.Client{Timeout: application.FetchTimeout}
	store := keep.New(filepath.Join(cacheDir, editionDir))
	clock := runtime.SystemClock{}
	keeper := awake.New(appName, log)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	app.New(app.Deps{
		Settings:      settings.New(filepath.Join(configDir, settingsFile)),
		Stories:       stories.New(client),
		Store:         store,
		Pictures:      store.Pictures(picture.Within(client, keep.Limits()), log),
		Articles:      article.New(client),
		StoryPictures: picture.New(client),
		Catalogue:     feeds.Catalogue,
		Local:         func(t time.Time) time.Time { return t.Local() },
		Now:           clock.Now,
		Log:           log,
		Painters:      app.Painters{Landscape: landscape, Portrait: portrait},
		Screen:        screen,
		After:         keeper.After,
		Awake:         keeper.Hold,
		Info:          info,
	}).Run(ctx)
	log.Printf("%s stopping", appName)
	return 0
}

// dirs finds the settings and cache folders under the user's own config and
// cache homes, so no path is fixed in the code.
func dirs() (config, cache string, err error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", fmt.Errorf("config folder: %w", err)
	}
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return "", "", fmt.Errorf("cache folder: %w", err)
	}
	return filepath.Join(base, appName), filepath.Join(cacheBase, appName), nil
}
