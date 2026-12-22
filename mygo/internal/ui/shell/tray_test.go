package shell_test

import (
	"strings"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
)

type fakeTray struct {
	items  []shell.TrayItem
	tip    string
	shown  bool
	shows  int
	hidden int
}

func (f *fakeTray) Show(items []shell.TrayItem, tip string) {
	f.items, f.tip, f.shown = items, tip, true
	f.shows++
}
func (f *fakeTray) Hide() { f.items, f.shown = nil, false; f.hidden++ }

func (f *fakeTray) labels() []string {
	var out []string
	for _, it := range f.items {
		out = append(out, it.Label)
	}
	return out
}

func (f *fakeTray) item(a shell.TrayAction) shell.TrayItem {
	for _, it := range f.items {
		if it.ID == a {
			return it
		}
	}
	return shell.TrayItem{}
}

// With nothing loaded the tray only shows the window and quits.
func TestTheTrayHasOnlyTheWindowWhenNothingPlays(t *testing.T) {
	w := open(t)
	w.step(0)
	if !w.tray.shown {
		t.Fatal("no tray while the app keeps running")
	}
	got := strings.Join(w.tray.labels(), "|")
	if want := l10n.TrayShowWindow() + "|" + l10n.SettingsDesktopLyric() + "||" + l10n.TrayQuit(); got != want {
		t.Fatalf("menu %q, want %q", got, want)
	}
	if !w.tray.item(shell.TrayShowWindow).Default {
		t.Error("showing the window is not what a click does")
	}
}

// While a song plays the tray names it and controls it, as Flutter's does.
func TestTheTrayMenuFollowsWhatPlays(t *testing.T) {
	w := playing(t)
	head := w.tray.item(shell.TrayNowPlaying)
	if !strings.HasPrefix(head.Label, "Song 1") || !head.Disabled {
		t.Fatalf("header %+v", head)
	}
	if w.tray.tip != head.Label {
		t.Errorf("tip %q", w.tray.tip)
	}
	if got := w.tray.item(shell.TrayPlayPause).Label; got != l10n.ActionPause() {
		t.Errorf("play item %q while playing", got)
	}
	shell.RunTray(w.app, shell.TrayPlayPause)
	w.step(0)
	if !w.engine.paused || w.tray.item(shell.TrayPlayPause).Label != l10n.ActionPlay() {
		t.Errorf("after a pause: paused %v, item %q", w.engine.paused, w.tray.item(shell.TrayPlayPause).Label)
	}
	shell.RunTray(w.app, shell.TrayLike)
	w.step(0)
	if w.tray.item(shell.TrayLike).Label != "" || w.likes.Has(w.playback.Current().Peek().Key()) {
		t.Errorf("like item %q after liking", w.tray.item(shell.TrayLike).Label)
	}
	if item := w.tray.item(shell.TrayPlayMode); item.Label != l10n.MiniRepeatOn() {
		t.Errorf("initial play mode %q", item.Label)
	}
	shell.RunTray(w.app, shell.TrayPlayMode)
	w.step(0)
	if item := w.tray.item(shell.TrayPlayMode); item.Label != l10n.MiniRepeatOne() || w.playback.Repeat().Peek() != playback.RepeatOne || w.playback.Shuffle().Peek() {
		t.Errorf("one mode %+v, shuffle %v", item, w.playback.Shuffle().Peek())
	}
	shell.RunTray(w.app, shell.TrayPlayMode)
	w.step(0)
	if item := w.tray.item(shell.TrayPlayMode); item.Label != l10n.ActionShuffle() || !w.playback.Shuffle().Peek() {
		t.Errorf("shuffle mode %+v", item)
	}
	shell.RunTray(w.app, shell.TrayPlayMode)
	w.step(0)
	if item := w.tray.item(shell.TrayPlayMode); item.Label != l10n.MiniRepeatOn() || w.playback.Shuffle().Peek() || w.playback.Repeat().Peek() != playback.RepeatAll {
		t.Errorf("list mode %+v", item)
	}
}

// The tray stays for its controls even when closing the window quits; a
// language chosen relabels it.
func TestTheTrayStaysAndFollowsTheLanguage(t *testing.T) {
	w := open(t)
	w.step(0)
	w.settings.Set(settings.KeepRunning, false)
	w.step(0)
	if !w.tray.shown || w.tray.hidden != 0 {
		t.Fatalf("tray shown %v hidden %d after keep-running went off", w.tray.shown, w.tray.hidden)
	}
	w.settings.SetLang("en")
	w.step(0)
	if got := w.tray.item(shell.TrayQuit).Label; got != "Quit" {
		t.Errorf("quit item %q in English", got)
	}
}

// A long name is cut as Flutter cuts it.
func TestTheTrayTipIsCut(t *testing.T) {
	long := &model.Track{Title: strings.Repeat("a", 70), Artists: []model.ArtistRef{{Name: "B"}}}
	if got := shell.TrayTip(long, 64); len(got) != 64 || !strings.HasSuffix(got, "...") {
		t.Errorf("tip %q", got)
	}
	if got := shell.TrayTip(&model.Track{Title: "T", Artists: []model.ArtistRef{{Name: "A"}}}, 64); got != "T - A" {
		t.Errorf("tip %q", got)
	}
	if got := shell.TrayTip(nil, 64); got != l10n.AppName {
		t.Errorf("tip %q with nothing", got)
	}
}

// The tray menu can show or hide the desktop lyrics.
func TestTheTrayTogglesDesktopLyrics(t *testing.T) {
	w := open(t)
	w.step(0)
	if w.tray.item(shell.TrayDesktopLyric).Checked {
		t.Fatal("desktop lyrics checked while off")
	}
	shell.RunTray(w.app, shell.TrayDesktopLyric)
	w.step(0)
	if !w.settings.On(settings.DesktopLyric) || !w.tray.item(shell.TrayDesktopLyric).Checked {
		t.Error("desktop lyrics not turned on")
	}
	shell.RunTray(w.app, shell.TrayDesktopLyric)
	w.step(0)
	if w.settings.On(settings.DesktopLyric) || w.tray.item(shell.TrayDesktopLyric).Checked {
		t.Error("desktop lyrics not turned off")
	}
}

// A long name in the menu header is cut to the menu width and scrolls.
func TestTheTrayMarqueeScrollsLongNames(t *testing.T) {
	long := &model.Track{Title: strings.Repeat("abcd", 10), Artists: []model.ArtistRef{{Name: "A"}}}
	first := shell.TrayMarquee(long, 20, 0)
	if got := []rune(first); len(got) != 20 || got[0] != '…' || got[19] != '…' {
		t.Fatalf("marquee %q", first)
	}
	if next := shell.TrayMarquee(long, 20, 1); next == first {
		t.Errorf("marquee did not move: %q", next)
	}
	if got := shell.TrayMarquee(&model.Track{Title: "短歌"}, 20, 0); got != "短歌" {
		t.Errorf("short title %q", got)
	}
}
