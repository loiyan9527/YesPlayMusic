package main

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/pages"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The desktop lyrics overlay is a pure typography HUD: no panel behind the
// words, the current line and its translation over the next line, legible on
// any wallpaper through a dark stroke and soft shadow. Hovering reveals a
// compact control pill above the lyrics. Locking the overlay lets clicks pass
// through everywhere except the pill's strip, which wakes the controls back.
const (
	dlWidth        = 1080
	dlTipClear     = 38 // room above the pill so its tooltips fit
	dlToolbarH     = 40
	dlStripGap     = 10  // between the strip and the current line
	dlRegionWidth  = 360 // locked input region around the centered pill
	dlFontStep     = 2
	dlBottomMargin = 18
)

// desktopLyrics is the transparent, always-on-top lyrics window.
type desktopLyrics struct {
	window   *mygo.Window
	settings *settings.Live
	lyrics   *lyrics.Lyrics
	playback *playback.Playback

	fontSize *ui.Signal[int]
	locked   *ui.Signal[bool]
	lastH    int
	placed   bool
	quitting bool
}

// lyricPair is what one line shows: its original and, when present, its
// trimmed translation.
type lyricPair struct {
	text, translation string
}

// lyricSnapshot is the current and next line at a position. It compares with
// == so a Watch runs only when what shows changes.
type lyricSnapshot struct {
	cur, next       lyricPair
	hasCur, hasNext bool
	font            int
}

// snapshotAround picks the line being sung (the first before one begins) and
// the one after it.
func snapshotAround(lines []lyrics.Line, pos time.Duration, font int) lyricSnapshot {
	snap := lyricSnapshot{font: font}
	if len(lines) == 0 {
		return snap
	}
	i := lyrics.At(lines, pos).Last
	if i < 0 {
		i = 0
	}
	if i >= len(lines) {
		i = len(lines) - 1
	}
	snap.cur = lyricPair{lines[i].Text, strings.TrimSpace(lines[i].Translation)}
	snap.hasCur = true
	if i+1 < len(lines) {
		snap.next = lyricPair{lines[i+1].Text, strings.TrimSpace(lines[i+1].Translation)}
		snap.hasNext = true
	}
	return snap
}

// newDesktopLyrics makes the window hidden: it stays out of the way until
// the user turns it on.
func newDesktopLyrics(set *settings.Live, words *lyrics.Lyrics, playing *playback.Playback) *desktopLyrics {
	d := &desktopLyrics{
		settings: set, lyrics: words, playback: playing,
		fontSize: ui.NewSignal(set.DesktopLyricFontSize()),
		locked:   ui.NewSignal(set.DesktopLyricLocked()),
	}
	d.window = newWindow(mygo.WindowOptions{
		Title:             l10n.SettingsDesktopLyric(),
		Hidden:            true,
		Frameless:         true,
		Transparent:       true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		DisableShadow:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableClose:      true,
		DisableFullScreen: true,
		DisableResize:     true,
		Width:             dlWidth,
		Height:            220,
		Content:           ui.View(d.view),
	})
	// Closing the window turns the choice off, so the setting and the window
	// never disagree. Quitting the app closes it without that.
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
	if d.window == nil {
		return
	}
	if !on {
		d.window.Hide()
		d.window.SetInputRegion(nil)
		return
	}
	d.resize(snapshotAround(d.lyrics.Lines().Peek(), d.playback.Position().Peek(), d.fontSize.Peek()))
	d.placeFirst()
	d.applyInputRegion()
	d.window.ShowInactive()
}

// placeFirst puts the overlay near the bottom center of the primary display,
// once: after that it stays where the user dragged it.
func (d *desktopLyrics) placeFirst() {
	if d.placed {
		return
	}
	d.placed = true
	for _, disp := range mygo.Screen.Displays() {
		if disp.Primary {
			wa := disp.WorkArea
			d.window.SetPosition(wa.X+(wa.Width-dlWidth)/2, wa.Y+wa.Height-d.lastH-110)
			return
		}
	}
}

func (d *desktopLyrics) setLocked(on bool) {
	d.locked.Set(on)
	d.settings.SetDesktopLyricLocked(on)
	d.applyInputRegion()
}

// applyInputRegion, while locked, gives only the strip where the pill (or its
// lock hint) shows the mouse; everywhere else clicks pass through to whatever
// is underneath. Unlocked, the whole window takes its mouse again.
func (d *desktopLyrics) applyInputRegion() {
	if d.window == nil {
		return
	}
	if !d.locked.Peek() {
		d.window.SetInputRegion(nil)
		return
	}
	d.window.SetInputRegion([]mygo.Rectangle{{
		X: (dlWidth - dlRegionWidth) / 2, Y: dlTipClear, Width: dlRegionWidth, Height: dlToolbarH,
	}})
}

func (d *desktopLyrics) changeFont(delta int) {
	next := min(max(d.fontSize.Peek()+delta, settings.DesktopLyricFontMin), settings.DesktopLyricFontMax)
	if next == d.fontSize.Peek() {
		return
	}
	d.fontSize.Set(next)
	d.settings.SetDesktopLyricFontSize(next)
}

func (d *desktopLyrics) snapshot() lyricSnapshot {
	return snapshotAround(d.lyrics.Lines().Get(), d.playback.Position().Get(), d.fontSize.Get())
}

// resize hugs the visible lines' height so no extra transparent box hangs
// below them, keeping the overlay's vertical center where it was.
func (d *desktopLyrics) resize(snap lyricSnapshot) {
	h := overlayHeight(snap.font, snap)
	d.lastH = h
	if d.window == nil {
		return
	}
	b := d.window.Bounds()
	d.window.SetSize(dlWidth, h)
	d.window.SetPosition(b.X, b.Y+(b.Height-h)/2)
}

func overlayHeight(font int, snap lyricSnapshot) int {
	line := func(size, lh float32) int { return int(math.Ceil(float64(size * lh))) }
	h := dlTipClear + dlToolbarH + dlStripGap + line(float32(font), 1.35)
	if snap.hasCur && snap.cur.translation != "" {
		h += 4 + line(float32(font)*0.74, 1.35)
	}
	if snap.hasNext {
		h += 12 + line(float32(font)*0.66, 1.35)
		if snap.next.translation != "" {
			h += 2 + line(float32(font)*0.54, 1.35)
		}
	}
	return h + dlBottomMargin
}

func (d *desktopLyrics) view() {
	// MyGo's UI root paints the window theme's Background over the whole
	// client area even when the window is Transparent. Give this window a
	// clear background so only the words (and hovered pill) are drawn.
	ui.Current().SetTheme(d.overlayTheme())
	hovered := ui.NewSignal(false)
	ui.WatchFunc(d.snapshot, func(snap lyricSnapshot, _ lyricSnapshot) { d.resize(snap) },
		func(a, b lyricSnapshot) bool { return a == b })
	// Escape is a way back to unlocking even if the pointer missed the pill.
	ui.Shortcut(0, ui.KeyEscape, func() {
		if d.locked.Peek() {
			d.setLocked(false)
		}
	})

	// DragWindow on the whole root, not only the lyric text: the empty strip
	// around the pill and the space beside short lines move the window too.
	ui.DynamicOn(d.locked.Get, func(locked bool) {
		root := ui.Column().OnHover(hovered.Set).Style(s.Size(s.Fill))
		if !locked {
			root.DragWindow().OnWindowDoubleClick(func() {})
		}
		root.Children(func() {
			d.toolbarStrip(hovered)
			d.lyricsBody()
		})
	})
}

func (d *desktopLyrics) overlayTheme() *ui.Theme {
	t := theme.Window(pages.SwatchColors[d.settings.Swatch()])
	t.Background = s.Transparent
	return t
}

// toolbarStrip is the fixed-height home of the controls. When locked and not
// hovered it shows a small lock badge marking the spot where the mouse wakes
// the pill; hovering shows the pill itself.
func (d *desktopLyrics) toolbarStrip(hovered *ui.Signal[bool]) {
	ui.Row().Style(
		s.Height(dlTipClear+dlToolbarH), s.NoShrink(true), s.Width(s.Fill),
		s.PaddingTop(dlTipClear), s.Justify(s.Center), s.Align(s.Start),
	).Children(func() {
		ui.DynamicOn(func() [2]bool { return [2]bool{hovered.Get(), d.locked.Get()} }, func(k [2]bool) {
			hov, locked := k[0], k[1]
			if locked && !hov {
				d.lockBadge()
				return
			}
			d.controlPill(hov)
		})
	})
}

// lockBadge is the quiet mark left on a locked, unattended overlay. It is
// only a visual cue: hovering its strip brings the stable pill up in its
// place, so a click never lands on a button that just moved (or Escape
// unlocks directly).
func (d *desktopLyrics) lockBadge() {
	ui.Row().IgnoreInput(true).AccessHidden(true).Style(
		s.Size(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.RGBA(18, 18, 22, 0.5)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
	).Children(func() {
		widget.Icon("lock", 16, s.RGBA(255, 255, 255, 0.85))
	})
}

func (d *desktopLyrics) controlPill(hov bool) {
	op := s.Opacity(0)
	if hov {
		op = s.Opacity(1)
	}
	ui.Row().Style(
		s.Height(dlToolbarH), s.NoShrink(true), s.PaddingX(10), s.Radius(dlToolbarH/2),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(2),
		s.Background(s.RGBA(20, 20, 25, 0.88)), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
		op, ui.Animate(&ui.Transition{Opacity: true, Animation: theme.Curve(160*time.Millisecond, theme.EaseOutCubic)}),
	).Children(func() {
		playIcon := func() string {
			if d.playback.Playing().Get() {
				return "pause"
			}
			return "play"
		}
		playTip := func() string {
			if d.playback.Playing().Get() {
				return l10n.ActionPause()
			}
			return l10n.ActionPlay()
		}
		white := func() s.Color { return s.RGBA(255, 255, 255, 0.92) }
		dlBtn(l10n.ActionPrev, func() string { return "previous" }, white, d.playback.Previous)
		dlBtn(playTip, playIcon, white, d.playback.Toggle)
		dlBtn(l10n.ActionNext, func() string { return "next" }, white, d.playback.Next)

		dlDivider()
		dlBtn(l10n.DesktopLyricFontSmaller, func() string { return "font-size-down" }, white, func() { d.changeFont(-dlFontStep) })
		dlBtn(l10n.DesktopLyricFontLarger, func() string { return "font-size-up" }, white, func() { d.changeFont(dlFontStep) })
		dlDivider()

		lockIcon := func() string {
			if d.locked.Get() {
				return "lock"
			}
			return "unlock"
		}
		lockTip := func() string {
			if d.locked.Get() {
				return l10n.DesktopLyricUnlockTip()
			}
			return l10n.DesktopLyricLockTip()
		}
		lockTint := func() s.Color {
			if d.locked.Get() {
				return theme.Accent
			}
			return s.RGBA(255, 255, 255, 0.92)
		}
		dlBtn(lockTip, lockIcon, lockTint, func() { d.setLocked(!d.locked.Peek()) })
		dlBtn(l10n.ActionClose, func() string { return "close" }, white, func() {
			d.settings.Set(settings.DesktopLyric, false)
		})
	})
}

func dlDivider() {
	ui.Box().Style(
		s.Width(1), s.Height(20), s.NoShrink(true), s.Margin(0, 7), s.Background(s.RGBA(255, 255, 255, 0.14)),
	)
}

// dlBtn is a 32 px round button of the control pill; its hover background
// stays inside the pill's dark surface.
func dlBtn(tip func() string, icon func() string, tint func() s.Color, click func()) ui.Element {
	return ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(click).Group().Style(s.Size(32), s.NoShrink(true)).Children(func() {
		ui.Row().Style(
			s.Size(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(255, 255, 255, 0)),
			s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.14))),
			s.GroupPressed(s.Background(s.RGBA(255, 255, 255, 0.24))),
			theme.FadeColors,
		).Children(func() {
			ui.Dynamic(func() { widget.Icon(icon(), 16, tint()) })
		})
	})
}

// lyricsBody shows the current original and translation, and the next line
// smaller and softer beneath. Unlocked, it is the window's drag handle.
func (d *desktopLyrics) lyricsBody() {
	curLine := func() lyricPair {
		all := d.lyrics.Lines().Get()
		if len(all) == 0 {
			return lyricPair{}
		}
		i := min(max(lyrics.At(all, d.playback.Position().Get()).Last, 0), len(all)-1)
		return lyricPair{all[i].Text, strings.TrimSpace(all[i].Translation)}
	}
	nextLine := func() (lyricPair, bool) {
		all := d.lyrics.Lines().Get()
		if len(all) == 0 {
			return lyricPair{}, false
		}
		i := min(max(lyrics.At(all, d.playback.Position().Get()).Last, 0), len(all)-1) + 1
		if i >= len(all) {
			return lyricPair{}, false
		}
		return lyricPair{all[i].Text, strings.TrimSpace(all[i].Translation)}, true
	}
	curOrig := func() string { return curLine().text }
	curTrans := func() string { return curLine().translation }
	nextOrig := func() string { l, _ := nextLine(); return l.text }
	nextTrans := func() string { l, _ := nextLine(); return l.translation }
	standard := func() bool { return d.settings.LyricFont() == settings.LyricFontStandard }

	font := func(f float32) s.Attr {
		return s.Dynamic(func() s.Attr { return theme.Text(float32(d.fontSize.Get())*f, 600, theme.Body) })
	}

	body := func() {
		ui.Column().Style(s.PaddingX(40), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(func() bool { return len(d.lyrics.Lines().Get()) == 0 }, func() {
				ui.Text(l10n.DesktopLyricNoLyrics).Style(
					s.Dynamic(func() s.Attr { return theme.LyricText(float32(d.fontSize.Get()), standard()) }),
					s.LineHeight(1.35), s.TextColor(s.RGBA(255, 255, 255, 0.88)),
					ui.TextStroke(1.5, s.RGBA(0, 0, 0, 0.62)), ui.TextShadow(0, 1, 5, s.RGBA(0, 0, 0, 0.6)),
				)
			})
			ui.Show(func() bool { return len(d.lyrics.Lines().Get()) > 0 }, func() {
				ui.Text(curOrig).Style(
					s.Dynamic(func() s.Attr { return theme.LyricText(float32(d.fontSize.Get()), standard()) }),
					s.LineHeight(1.35), s.TextColor(theme.White),
					ui.TextStroke(1.5, s.RGBA(0, 0, 0, 0.62)), ui.TextShadow(0, 1, 5, s.RGBA(0, 0, 0, 0.6)),
				)
				ui.Show(func() bool { return curTrans() != "" }, func() {
					ui.Text(curTrans).Style(
						font(0.74), s.LineHeight(1.35), s.MarginTop(4), s.TextColor(s.RGBA(255, 255, 255, 0.94)),
						ui.TextStroke(1.1, s.RGBA(0, 0, 0, 0.58)), ui.TextShadow(0, 1, 4, s.RGBA(0, 0, 0, 0.55)),
					)
				})
				ui.Show(func() bool { _, ok := nextLine(); return ok }, func() {
					ui.Column().Style(s.MarginTop(12), s.Align(s.Center)).Children(func() {
						ui.Text(nextOrig).Style(
							font(0.66), s.LineHeight(1.35), s.TextColor(s.RGBA(255, 255, 255, 0.76)),
							ui.TextStroke(1, s.RGBA(0, 0, 0, 0.52)), ui.TextShadow(0, 1, 4, s.RGBA(0, 0, 0, 0.5)),
						)
						ui.Show(func() bool { return nextTrans() != "" }, func() {
							ui.Text(nextTrans).Style(
								font(0.54), s.LineHeight(1.35), s.MarginTop(2), s.TextColor(s.RGBA(255, 255, 255, 0.68)),
								ui.TextStroke(0.9, s.RGBA(0, 0, 0, 0.48)), ui.TextShadow(0, 1, 4, s.RGBA(0, 0, 0, 0.45)),
							)
						})
					})
				})
			})
		})
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill)).Children(body)
}
