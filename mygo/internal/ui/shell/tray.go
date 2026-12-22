package shell

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// Tray is the icon in the Windows tray and the Linux StatusNotifier area.
// It shows only while closing the window keeps the app running, as in
// Flutter; macOS has none.
type Tray interface {
	// Show shows the icon with its menu, and tip as its tooltip.
	Show(items []TrayItem, tip string)
	Hide()
}

// TrayItem is one row of the tray menu; one with no ID is a separator.
type TrayItem struct {
	ID       TrayAction
	Label    string
	Icon     string
	Checked  bool
	Disabled bool
	// Default is the item a click on the icon does.
	Default bool
}

// TrayAction names what a tray item does.
type TrayAction string

const (
	TraySeparator    TrayAction = ""
	TrayNowPlaying   TrayAction = "now"
	TrayPlayPause    TrayAction = "playPause"
	TrayPrevious     TrayAction = "previous"
	TrayNext         TrayAction = "next"
	TrayLike         TrayAction = "like"
	TrayPlayMode     TrayAction = "playMode"
	TrayShowWindow   TrayAction = "show"
	TrayDesktopLyric TrayAction = "desktopLyric"
	TrayQuit         TrayAction = "quit"
)

// TrayMenu is the tray menu for what plays now: its controls while a song
// is loaded, then showing the window and quitting.
func TrayMenu(app App) []TrayItem {
	var items []TrayItem
	pb := app.Playback
	if t := pb.Current().Get(); t != nil {
		if header := TrayFullName(t); t.Title != "" {
			items = append(items, TrayItem{ID: TrayNowPlaying, Label: header, Disabled: true}, TrayItem{})
		}
		play, playIcon := l10n.ActionPlay(), "play"
		if pb.Playing().Get() {
			play, playIcon = l10n.ActionPause(), "pause"
		}
		like, likeIcon := l10n.ActionLike(), "heart"
		if app.Likes != nil && app.Likes.Has(t.Key()) {
			like, likeIcon = l10n.ActionUnlike(), "heart-filled"
		}
		mode := widget.PlayModeOf(pb)
		items = append(items,
			TrayItem{ID: TrayPlayPause, Label: play, Icon: playIcon},
			TrayItem{ID: TrayPrevious, Label: l10n.ActionPrev(), Icon: "previous"},
			TrayItem{ID: TrayNext, Label: l10n.ActionNext(), Icon: "next"})
		if t.FromPlugin() {
			items = append(items, TrayItem{ID: TrayLike, Label: like, Icon: likeIcon})
		}
		items = append(items,
			TrayItem{},
			TrayItem{ID: TrayPlayMode, Label: mode.Label(), Icon: mode.Icon()},
			TrayItem{},
		)
	}
	return append(items,
		TrayItem{ID: TrayShowWindow, Label: l10n.TrayShowWindow(), Icon: "window", Default: true},
		TrayItem{ID: TrayDesktopLyric, Label: l10n.SettingsDesktopLyric(), Icon: "lyrics", Checked: app.Settings != nil && app.Settings.On(settings.DesktopLyric)},
		TrayItem{},
		TrayItem{ID: TrayQuit, Label: l10n.TrayQuit(), Icon: "close"},
	)
}

// TrayFullName is the song's name as the tray shows it, "title - artist";
// the app's name when there is no song.
func TrayFullName(t *model.Track) string {
	if t == nil || t.Title == "" {
		return l10n.AppName
	}
	full := t.Title
	if a := t.ArtistNames(); a != "" {
		full += " - " + a
	}
	return full
}

// TrayTip names a song as the tray does, "title - artist", cut to max
// characters ending in "..."; the app's name when there is none.
func TrayTip(t *model.Track, max int) string {
	full := TrayFullName(t)
	if t == nil || t.Title == "" {
		return full
	}
	if r := []rune(full); len(r) > max {
		full = string(r[:max-3]) + "..."
	}
	return full
}

// TrayMarquee names a song for the menu header, cut to max characters with
// ellipses at both ends and scrolled by offset. Short names stay as they are.
func TrayMarquee(t *model.Track, max, offset int) string {
	return TrayMarqueeText(TrayFullName(t), max, offset)
}

// TrayMarqueeText is TrayMarquee over an already joined name.
func TrayMarqueeText(full string, max, offset int) string {
	runes := []rune(full)
	if len(runes) <= max {
		return full
	}
	window := max - 2
	if window < 1 {
		window = 1
	}
	span := len(runes) - window
	start := offset % (span + 1)
	return "…" + string(runes[start:start+window]) + "…"
}

// RunTray does what a playback item of the tray menu asks; showing the
// window and quitting are the system's.
func RunTray(app App, a TrayAction) {
	pb := app.Playback
	switch a {
	case TrayPlayPause:
		pb.Toggle()
	case TrayPrevious:
		pb.Previous()
	case TrayNext:
		pb.Next()
	case TrayLike:
		if t := pb.Current().Peek(); t.FromPlugin() && app.Likes != nil {
			app.Likes.Toggle(t.Key())
		}
	case TrayPlayMode:
		widget.CyclePlayMode(pb)
	case TrayDesktopLyric:
		if app.Settings != nil {
			app.Settings.Set(settings.DesktopLyric, !app.Settings.On(settings.DesktopLyric))
		}
	}
}

type trayState struct {
	shown bool
	key   string
	items []TrayItem
	tip   string
}

// showTray keeps the tray showing the menu for what plays, while the app
// keeps running with its window closed.
func showTray(app App) {
	tr := app.Tray
	if tr == nil {
		return
	}
	shown := false
	ui.WatchFunc(func() trayState {
		app.language()
		items := TrayMenu(app)
		var b strings.Builder
		for _, it := range items {
			b.WriteString(string(it.ID) + "\x00" + it.Label + "\x00")
			if it.Checked {
				b.WriteString("x")
			}
			b.WriteString("\x01")
		}
		tip := TrayTip(app.Playback.Current().Get(), 127)
		b.WriteString(tip)
		return trayState{shown: true, key: b.String(), items: items, tip: tip}
	}, func(st, _ trayState) {
		switch {
		case st.shown:
			tr.Show(st.items, st.tip)
			shown = true
		case shown:
			tr.Hide()
			shown = false
		}
	}, func(a, b trayState) bool { return a.shown == b.shown && a.key == b.key })
}
