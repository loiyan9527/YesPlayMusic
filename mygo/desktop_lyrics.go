package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	modelpkg "github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// desktopLyrics is the small window that shows the line being sung over
// other apps. It is opened from the lyrics settings and follows the same
// Live toggle as the rest of the interface.
type desktopLyrics struct {
	window   *mygo.Window
	settings *settings.Live
	lyrics   *lyrics.Lyrics
	playback *playback.Playback
	quitting bool
}

// newDesktopLyrics makes the window hidden: it stays out of the way until
// the user turns it on.
func newDesktopLyrics(set *settings.Live, words *lyrics.Lyrics, playing *playback.Playback) *desktopLyrics {
	d := &desktopLyrics{settings: set, lyrics: words, playback: playing}
	d.window = newWindow(mygo.WindowOptions{
		Title:             l10n.SettingsDesktopLyric(),
		Hidden:            true,
		Frameless:         true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		DisableResize:     true,
		Width:             720,
		Height:            180,
		MinWidth:          320,
		BackgroundColor:   "#101014",
		Content:           ui.View(d.view),
	})
	// Closing the window turns the choice off, so the setting and the
	// window never disagree. Quitting the app closes it without that.
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { d.quitting = true })
	d.window.OnClose(func(e *mygo.CloseEvent) {
		if d.quitting {
			return
		}
		e.PreventDefault()
		if d.settings.On(settings.DesktopLyric) {
			d.settings.Set(settings.DesktopLyric, false)
		} else {
			d.window.Hide()
		}
	})
	return d
}

// SetEnabled shows or hides the window after the setting changes.
func (d *desktopLyrics) SetEnabled(on bool) {
	if on {
		d.window.ShowInactive()
	} else {
		d.window.Hide()
	}
}

// view is the content of the desktop window: the current line, its
// translation when shown, and a small button to put the window away.
func (d *desktopLyrics) view() {
	line := func() lyrics.Line {
		lines := d.lyrics.Lines().Get()
		at := lyrics.At(lines, d.playback.Position().Get())
		if at.Last < 0 || at.Last >= len(lines) {
			return lyrics.Line{}
		}
		return lines[at.Last]
	}
	showTranslation := func() bool {
		translation := line().Translation
		if translation == "" {
			return false
		}
		switch d.settings.LyricDisplay() {
		case modelpkg.LyricTranslation:
			return true
		case modelpkg.LyricOriginal:
			return false
		default:
			return true
		}
	}

	ui.Box().DragWindow().Style(
		s.Size(s.Fill), s.Background(s.RGBA(16, 16, 20, 1)), s.Radius(14),
		s.Padding(18, 24), s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(s.Height(24), s.Justify(s.End), s.NoShrink(true)).Children(func() {
			widget.IconButton("close", l10n.ActionHide(), 24, func() {
				d.settings.Set(settings.DesktopLyric, false)
			})
		})
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Show(func() bool { return len(d.lyrics.Lines().Get()) == 0 }, func() {
				ui.Text(l10n.DesktopLyricNoLyrics()).Style(theme.Text(18, 600, theme.Body), s.TextColor(theme.Muted))
			})
			ui.Show(func() bool { return len(d.lyrics.Lines().Get()) > 0 }, func() {
				ui.Text(func() string { return line().Text }).Style(
					s.Dynamic(func() s.Attr { return theme.LyricText(28, d.settings.LyricFont() == settings.LyricFontStandard) }),
					s.TextAlign(s.Center), s.TextColor(theme.White), s.SingleLine(false), s.MaxLines(2),
				)
			})
			ui.Show(showTranslation, func() {
				ui.Text(func() string { return line().Translation }).Style(
					theme.Text(15, 700, theme.Body), s.TextAlign(s.Center), s.TextColor(theme.White.Alpha(0.85)),
					s.SingleLine(false), s.MaxLines(2),
				)
			})
		})
	})
}
