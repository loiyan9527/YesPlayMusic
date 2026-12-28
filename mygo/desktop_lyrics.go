package main

import (
	"math"
	"runtime"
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
// words by default, the current line and its translation over the next line,
// legible on any wallpaper through a dark stroke and soft shadow. Hovering
// reveals a compact control pill above the lyrics. While locked, hovering
// the overlay reveals only the centered lock button. Clicks pass through
// the lyrics, and unlocking grows the rest of the pill around the button.
const (
	dlWidth        = 1080
	dlTipClear     = 38 // room above the pill so its tooltips fit
	dlToolbarH     = 40
	dlStripGap     = 10 // between the strip and the current line
	dlFontStep     = 2
	dlBottomMargin = 18
	// The control pill: seven 32-wide buttons, two 15-wide dividers, eight
	// 2-wide gaps and 10 of padding each side. The lock button's slot is
	// fixed so the locked button can sit where the full pill's lock button
	// is and stay under the pointer when the pill grows back around it.
	dlBtnSize    = 32
	dlBtnGap     = 2
	dlDividerW   = 15 // 1 wide with 7 on each side
	dlPillPadX   = 10
	dlPillBorder = 1
	dlPillW      = 2*(dlPillPadX+dlPillBorder) + 7*dlBtnSize + 2*dlDividerW + 8*dlBtnGap
	// The rounded card behind the lyrics text.
	dlCardPadX   = 24
	dlCardPadY   = 10
	dlCardRadius = 18
	// How often a shown overlay checks that it is still above other windows.
	dlTopCheck = time.Second
	// How often the click-through overlay checks whether the pointer is inside it.
	dlHoverCheck = 32 * time.Millisecond
)

// desktopLyrics is the transparent, always-on-top lyrics window.
type desktopLyrics struct {
	window   *mygo.Window
	settings *settings.Live
	lyrics   *lyrics.Lyrics
	playback *playback.Playback

	fontSize    *ui.Signal[int]
	locked      *ui.Signal[bool]
	lockedHover *ui.Signal[bool]
	stopHover   chan struct{}
	lastH       int
	placed      bool
	quitting    bool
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
		fontSize:    ui.NewSignal(set.DesktopLyricFontSize()),
		locked:      ui.NewSignal(set.DesktopLyricLocked()),
		lockedHover: ui.NewSignal(false),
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
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		d.quitting = true
		d.syncLockedHover()
	})
	d.window.OnClose(func(e *mygo.CloseEvent) {
		if d.quitting {
			return
		}
		e.PreventDefault()
		if d.settings.On(settings.DesktopLyric) {
			d.settings.Set(settings.DesktopLyric, false)
		} else {
			d.SetEnabled(false)
		}
	})
	go func() {
		ticker := time.NewTicker(dlTopCheck)
		defer ticker.Stop()
		for range ticker.C {
			d.ensureTopmost()
		}
	}()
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
		d.syncLockedHover()
		return
	}
	d.resize(snapshotAround(d.lyrics.Lines().Peek(), d.playback.Position().Peek(), d.fontSize.Peek()))
	d.placeFirst()
	d.applyInputRegion()
	d.window.ShowInactive()
	d.syncLockedHover()
	d.ensureTopmost()
}

// ensureTopmost keeps the overlay above other windows. MyGo's ShowInactive
// under `mygo dev -background` puts a shown window behind the foreground
// window with SetWindowPos, which takes WS_EX_TOPMOST away, and the system can
// reorder windows behind the app's back too. Re-applying the style is cheap
// and leaves the overlay alone when it is already topmost.
func (d *desktopLyrics) ensureTopmost() {
	if d.window == nil {
		return
	}
	mygo.RunOnMain(func() {
		if d.window == nil || !d.window.IsVisible() || d.window.IsAlwaysOnTop() {
			return
		}
		d.window.SetAlwaysOnTop(true)
	})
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
	d.syncLockedHover()
}

// applyInputRegion lets only the lock button take clicks while locked.
func (d *desktopLyrics) applyInputRegion() {
	if d.window == nil {
		return
	}
	if !d.locked.Peek() {
		d.window.SetInputRegion(nil)
		return
	}
	d.window.SetInputRegion([]mygo.Rectangle{{
		X: (dlWidth - dlBtnSize) / 2, Y: dlTipClear + (dlToolbarH-dlBtnSize)/2,
		Width: dlBtnSize, Height: dlBtnSize,
	}})
}

// syncLockedHover follows the screen pointer because input outside the button
// goes to the app underneath. The watcher and its state belong to the UI thread.
func (d *desktopLyrics) syncLockedHover() {
	if d.window == nil || d.quitting || !d.locked.Peek() || !d.window.IsVisible() {
		if d.stopHover != nil {
			close(d.stopHover)
			d.stopHover = nil
			d.lockedHover.Set(false)
		}
		return
	}
	if d.stopHover != nil {
		return
	}
	stop := make(chan struct{})
	d.stopHover = stop
	d.updateLockedHover()
	go func() {
		ticker := time.NewTicker(dlHoverCheck)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				mygo.RunOnMain(func() {
					if d.stopHover == stop {
						d.updateLockedHover()
					}
				})
			}
		}
	}()
}

func (d *desktopLyrics) updateLockedHover() {
	d.lockedHover.Set(lyricsContainsPointer(d.window.ContentBounds(), mygo.Screen.CursorScreenPoint()))
}

func lyricsContainsPointer(bounds mygo.Rectangle, cursor mygo.Point) bool {
	// MyGo returns zero on Wayland, where only the button's native hover is available.
	if runtime.GOOS == "linux" && cursor == (mygo.Point{}) {
		return false
	}
	x, y := cursor.X-bounds.X, cursor.Y-bounds.Y
	return x >= 0 && x < bounds.Width && y >= dlTipClear && y < bounds.Height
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
	h := dlTipClear + dlToolbarH + dlStripGap + 2*dlCardPadY + line(float32(font), 1.35)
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
	// clear background so only the words, their card and the hovered pill
	// are drawn.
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

// toolbarStrip is the fixed-height home of the controls. While locked and
// unattended it shows nothing; hovering the overlay brings up only the lock
// button, at the center of the full pill, so unlocking grows the rest
// of the pill around the pointer instead of under it.
func (d *desktopLyrics) toolbarStrip(hovered *ui.Signal[bool]) {
	ui.Row().Style(
		s.Height(dlTipClear+dlToolbarH), s.NoShrink(true), s.Width(s.Fill),
		s.PaddingTop(dlTipClear), s.Justify(s.Center), s.Align(s.Start),
	).Children(func() {
		ui.DynamicOn(func() [2]bool {
			locked := d.locked.Get()
			return [2]bool{hovered.Get() || locked && d.lockedHover.Get(), locked}
		}, func(k [2]bool) {
			hov, locked := k[0], k[1]
			if locked {
				if hov {
					d.lockPill()
				}
				return
			}
			d.controlPill(hov)
		})
	})
}

// lockPill is the only control a locked overlay shows on hover: the lock
// button in the slot it keeps in the full pill.
func (d *desktopLyrics) lockPill() {
	ui.Row().Style(
		s.Size(dlToolbarH), s.Radius(dlToolbarH/2), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.RGBA(20, 20, 25, 0.88)), s.BorderWidth(dlPillBorder), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
	).Children(func() {
		d.lockButton()
	})
}

func (d *desktopLyrics) lockButton() ui.Element {
	icon := func() string {
		if d.locked.Get() {
			return "lock"
		}
		return "unlock"
	}
	tip := func() string {
		if d.locked.Get() {
			return l10n.DesktopLyricUnlockTip()
		}
		return l10n.DesktopLyricLockTip()
	}
	tint := func() s.Color {
		if d.locked.Get() {
			return theme.Accent
		}
		return s.RGBA(255, 255, 255, 0.92)
	}
	return dlBtn(tip, icon, tint, func() { d.setLocked(!d.locked.Peek()) })
}

func (d *desktopLyrics) controlPill(hov bool) {
	op := s.Opacity(0)
	if hov {
		op = s.Opacity(1)
	}
	ui.Row().Style(
		s.Width(dlPillW), s.Height(dlToolbarH), s.NoShrink(true), s.PaddingX(dlPillPadX), s.Radius(dlToolbarH/2),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(dlBtnGap),
		s.Background(s.RGBA(20, 20, 25, 0.88)), s.BorderWidth(dlPillBorder), s.BorderColor(s.RGBA(255, 255, 255, 0.14)),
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
		d.lockButton()
		dlDivider()
		dlBtn(l10n.DesktopLyricFontSmaller, func() string { return "font-size-down" }, white, func() { d.changeFont(-dlFontStep) })
		dlBtn(l10n.DesktopLyricFontLarger, func() string { return "font-size-up" }, white, func() { d.changeFont(dlFontStep) })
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
	return ui.ButtonBase().Label(tip).Tooltip(tip).OnClick(click).Group().Style(s.Size(dlBtnSize), s.NoShrink(true)).Children(func() {
		ui.Row().Style(
			s.Size(dlBtnSize), s.Radius(dlBtnSize/2), s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.RGBA(255, 255, 255, 0)),
			s.GroupHover(s.Background(s.RGBA(255, 255, 255, 0.14))),
			s.GroupPressed(s.Background(s.RGBA(255, 255, 255, 0.24))),
			theme.FadeColors,
		).Children(func() {
			ui.Dynamic(func() { widget.Icon(icon(), 16, tint()) })
		})
	})
}

// lyricInk styles a line of the desktop lyrics in one of the palette's inks,
// with the halo opposite the ink: dark under white text on wallpapers and
// dark cards, light under dark text on light cards.
func (d *desktopLyrics) lyricInk(pick func(theme.LyricPalette) s.Color, strokeWidth, strokeAlpha, blur, shadowAlpha float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		pal := theme.LyricPaletteFor(theme.LyricBackground(d.settings.DesktopLyricBackground()))
		return s.Of(
			s.TextColor(pick(pal)),
			ui.TextStroke(strokeWidth, pal.Halo.Alpha(strokeAlpha)),
			ui.TextShadow(0, 1, blur, pal.Halo.Alpha(shadowAlpha)),
		)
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
		ui.Column().Style(
			s.AlignSelf(s.Center), s.MaxWidth(s.Percent(100)), s.Align(s.Center), s.Justify(s.Center),
			s.PaddingX(dlCardPadX), s.PaddingY(dlCardPadY), s.Radius(dlCardRadius),
			s.Dynamic(func() s.Attr { return s.Background(theme.LyricBackground(d.settings.DesktopLyricBackground())) }),
		).Children(func() {
			ui.Show(func() bool { return len(d.lyrics.Lines().Get()) == 0 }, func() {
				ui.Text(l10n.DesktopLyricNoLyrics).Style(
					s.Dynamic(func() s.Attr { return theme.LyricText(float32(d.fontSize.Get()), standard()) }),
					s.LineHeight(1.35),
					d.lyricInk(func(p theme.LyricPalette) s.Color { return p.Empty }, 1.5, 0.62, 5, 0.60),
				)
			})
			ui.Show(func() bool { return len(d.lyrics.Lines().Get()) > 0 }, func() {
				ui.Text(curOrig).Style(
					s.Dynamic(func() s.Attr { return theme.LyricText(float32(d.fontSize.Get()), standard()) }),
					s.LineHeight(1.35),
					d.lyricInk(func(p theme.LyricPalette) s.Color { return p.Text }, 1.5, 0.62, 5, 0.60),
				)
				ui.Show(func() bool { return curTrans() != "" }, func() {
					ui.Text(curTrans).Style(
						font(0.74), s.LineHeight(1.35), s.MarginTop(4),
						d.lyricInk(func(p theme.LyricPalette) s.Color { return p.Translation }, 1.1, 0.58, 4, 0.55),
					)
				})
				ui.Show(func() bool { _, ok := nextLine(); return ok }, func() {
					ui.Column().Style(s.MarginTop(12), s.Align(s.Center)).Children(func() {
						ui.Text(nextOrig).Style(
							font(0.66), s.LineHeight(1.35),
							d.lyricInk(func(p theme.LyricPalette) s.Color { return p.Next }, 1, 0.52, 4, 0.50),
						)
						ui.Show(func() bool { return nextTrans() != "" }, func() {
							ui.Text(nextTrans).Style(
								font(0.54), s.LineHeight(1.35), s.MarginTop(2),
								d.lyricInk(func(p theme.LyricPalette) s.Color { return p.NextTranslation }, 0.9, 0.48, 4, 0.45),
							)
						})
					})
				})
			})
		})
	}
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.PaddingX(16)).Children(body)
}
