package shell_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/library"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

// Songs and albums always show on the record shelf, ordered by title A-Z by
// default; their detail pages show the songs as a list. Only the songs tab can
// switch between the shelf and rows.
func TestTheLibraryShowsTheShelfWithAnAZIndex(t *testing.T) {
	w := launch(t, nil, func(a *shell.App) {
		a.Library = library.New(discs{}, a.System.Post)
	})
	w.settings.SetLibraryDisplay(settings.LibraryAlbumDisplay)
	w.settings.SetLibrarySongSort("title", false)
	w.settings.SetLibraryShelfSort("title")
	w.step(time.Second)
	w.until(func() bool { return !w.app.Library.Scanning().Peek() && len(w.app.Library.Albums()) == 40 })
	texts := func() string { return "|" + strings.Join(w.Texts(), "|") + "|" }
	albumTip, listTip := l10n.LibraryDisplayAlbumTip(), l10n.LibraryDisplayListTip()
	hasTip := func(tip string) bool { _, ok := w.shown(tip); return ok }

	// Songs on the shelf, ordered by title, with a switch to rows.
	w.library(navigation.Songs)
	if !strings.Contains(texts(), "Song 1 of Disc 00") {
		t.Errorf("songs on the shelf: %q", w.Texts())
	}
	if !hasTip(albumTip) {
		t.Error("the songs tab has no switch to the list")
	}

	// Albums on the shelf, ordered by title, with no switch.
	w.library(navigation.Albums)
	if !strings.Contains(texts(), "Disc 00") {
		t.Errorf("albums on the shelf: %q", w.Texts())
	}
	if hasTip(albumTip) || hasTip(listTip) {
		t.Error("the albums tab offers a display switch")
	}

	// Playlists on the shelf, with no switch.
	w.library(navigation.Playlists)
	if hasTip(albumTip) || hasTip(listTip) {
		t.Error("the playlists tab offers a display switch")
	}

	// Inside an album: a list of its songs, with order and locate, no switch.
	al := w.app.Library.Albums()[0]
	w.app.Navigation.Go(navigation.Route{Page: navigation.Album, ID: al.ID})
	w.step(time.Second)
	for _, want := range []string{l10n.SortTitleAZ()} {
		if !w.HasText(want) {
			t.Errorf("album page has no %q: %q", want, w.Texts())
		}
	}
	if w.HasExactText(l10n.SortDefault()) {
		t.Error("the album page still offers the default order")
	}
	if hasTip(albumTip) || hasTip(listTip) {
		t.Error("the album page offers the display switch")
	}
}

// Locating on the shelf works even when the song was already playing before
// the shelf came to show, not only after a new song starts.
func TestLocatingOnTheShelfWhilePlaying(t *testing.T) {
	w := launch(t, nil, func(a *shell.App) {
		a.Library = library.New(discs{}, a.System.Post)
	})
	w.settings.SetLibraryDisplay(settings.LibraryAlbumDisplay)
	w.settings.SetLibrarySongSort("title", false)
	w.step(time.Second)
	w.until(func() bool { return !w.app.Library.Scanning().Peek() && len(w.app.Library.Albums()) == 40 })
	tracks := w.app.Library.Tracks().Peek()
	w.playback.PlayInOrder(playback.Songs{Tracks: []*model.Track{tracks[10]}})
	w.step(time.Second)
	w.library(navigation.Songs)
	locate := l10n.ActionLocateCurrent()
	found := false
	for _, a := range w.AccessAll() {
		if a.Name == locate {
			found = true
			if a.Disabled {
				t.Error("the locate button is disabled while a song of the shelf plays")
			}
		}
	}
	if !found {
		t.Fatal("no locate button")
	}
	if err := w.Click(locate); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	if !w.HasText("Song 1 of Disc 10") {
		t.Errorf("the shelf did not locate the playing song: %q", w.Texts()[:12])
	}
}

// A card's play button plays only that album, while the top 播放 plays all
// albums one after another; a single click on a record opens its detail page.
func TestAlbumCardPlayAndToolbarPlay(t *testing.T) {
	w := launch(t, nil, func(a *shell.App) {
		a.Library = library.New(discs{}, a.System.Post)
	})
	w.settings.SetLibraryDisplay(settings.LibraryAlbumDisplay)
	w.settings.SetLibraryShelfSort("title")
	w.step(time.Second)
	w.until(func() bool { return !w.app.Library.Scanning().Peek() && len(w.app.Library.Albums()) == 40 })
	w.library(navigation.Albums)

	// The card's play button: one album only.
	var cardPlay ui.Rect
	for _, a := range w.AccessAll() {
		if a.Name == l10n.ActionPlay() && a.Bounds.Y > 400 {
			cardPlay = a.Bounds
		}
	}
	if cardPlay.W == 0 {
		t.Fatal("no play button on the pulled-out card")
	}
	w.ClickAt(ui.Point{X: cardPlay.X + cardPlay.W/2, Y: cardPlay.Y + cardPlay.H/2})
	w.step(time.Second)
	q := w.playback.UpNext().Peek()
	o := w.playback.Origin().Peek()
	if o.Kind != model.FromAlbum || len(q) != 0 {
		t.Errorf("card play: origin %+v, up next %d, want one album", o, len(q))
	}

	// The toolbar's 播放: all albums in order.
	if err := w.Click("播放"); err != nil {
		t.Fatal(err)
	}
	w.step(time.Second)
	o = w.playback.Origin().Peek()
	q = w.playback.UpNext().Peek()
	if o.Kind != model.FromLibrary || len(q) != 39 {
		t.Errorf("toolbar play: origin %+v, up next %d, want all albums", o, len(q))
	}

	// A single click on a record opens the album page.
	w.ClickAt(ui.Point{X: 998, Y: 454})
	w.step(time.Second)
	if r := w.app.Navigation.Route().Peek(); r.Page != navigation.Album {
		t.Errorf("single click did not open the album: %+v", r)
	}
}
