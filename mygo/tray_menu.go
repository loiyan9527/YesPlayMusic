package main

import (
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/shell"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

const (
	trayMenuWidth       = 224
	trayMenuRow         = 34
	trayMenuPad         = 7
	trayMenuLine        = 9
	trayMenuHeaderWidth = trayMenuWidth - 2 - 20 // menu side padding and row padding
)

// trayMenuPopup is the tray menu as a small frameless window. A native
// Windows menu is static while it is open, so the now-playing header could
// only scroll in a menu the app draws itself.
type trayMenuPopup struct {
	window  *mygo.Window
	tray    *mygo.Tray
	items   *ui.Signal[[]shell.TrayItem]
	version *ui.Signal[int]
	scroll  *ui.Signal[float32]
	run     func(shell.TrayAction)
	visible atomic.Bool
	// ignoreBlur is a deadline while an action that focuses another window
	// must not take the menu away.
	ignoreBlur atomic.Int64
	// mouseDown is the pointer button state seen by the outside-click poll.
	mouseDown atomic.Bool

	// The header's measured scroll room and direction, touched on the
	// window's main thread only.
	maxScroll float32
	dir       int
}

func newTrayMenuPopup(tray *mygo.Tray, run func(shell.TrayAction)) *trayMenuPopup {
	p := &trayMenuPopup{
		tray: tray, run: run,
		items:   ui.NewSignalFunc[[]shell.TrayItem](nil, nil),
		version: ui.NewSignal(0),
		scroll:  ui.NewSignal[float32](0),
		dir:     1,
	}
	p.window = newWindow(mygo.WindowOptions{
		Title:             l10n.AppName,
		Hidden:            true,
		Frameless:         true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		Width:             trayMenuWidth,
		Height:            240,
		BackgroundColor:   "#17171a",
		CornerRadius:      14,
		Content:           ui.View(p.view),
	})
	p.window.OnBlur(func() {
		if time.Now().UnixNano() < p.ignoreBlur.Load() {
			return
		}
		p.Hide()
	})
	p.window.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		p.Hide()
	})
	go func() {
		tick := time.NewTicker(16 * time.Millisecond)
		defer tick.Stop()
		last := time.Now()
		for now := range tick.C {
			dt := float32(now.Sub(last).Seconds())
			last = now
			if !p.visible.Load() {
				continue
			}
			if outside, down := pollOutsideClick(p.window.NativeHandle(), p.mouseDown.Load()); down != p.mouseDown.Load() {
				p.mouseDown.Store(down)
				if outside {
					p.window.Update(p.Hide)
					continue
				}
			}
			p.window.Update(func() {
				if p.maxScroll <= 0 {
					return
				}
				off := p.scroll.Peek() + float32(p.dir)*20*dt
				if off >= p.maxScroll {
					off, p.dir = p.maxScroll, -1
				} else if off <= 0 {
					off, p.dir = 0, 1
				}
				p.scroll.Set(off)
			})
		}
	}()
	return p
}

// SetItems updates the rows while the menu is closed or open.
func (p *trayMenuPopup) SetItems(items []shell.TrayItem) {
	p.items.Set(items)
	p.version.Set(p.version.Peek() + 1)
	p.window.SetSize(trayMenuWidth, trayMenuHeight(items))
}

// Toggle opens the menu or puts it away.
func (p *trayMenuPopup) Toggle() {
	if p.window.IsVisible() {
		p.Hide()
		return
	}
	items := p.items.Peek()
	h := trayMenuHeight(items)
	p.window.SetSize(trayMenuWidth, h)
	p.place(h)
	p.mouseDown.Store(false)
	p.visible.Store(true)
	p.window.ShowInactive()
}

func (p *trayMenuPopup) Hide() {
	p.visible.Store(false)
	p.window.Hide()
}

// place puts the menu just above the tray icon, or in the corner of the
// primary display when the icon has no screen bounds.
func (p *trayMenuPopup) place(h int) {
	x, y := 0, 0
	if b := p.tray.Bounds(); b.Width > 0 && b.Height > 0 {
		x, y = b.X+b.Width-trayMenuWidth, b.Y-h-8
	} else {
		for _, d := range mygo.Screen.Displays() {
			if d.Primary {
				x = d.WorkArea.X + d.WorkArea.Width - trayMenuWidth - 12
				y = d.WorkArea.Y + d.WorkArea.Height - h - 12
				break
			}
		}
	}
	p.window.SetPosition(x, y)
}

func trayMenuHeight(items []shell.TrayItem) int {
	h := 2 * trayMenuPad
	for _, it := range items {
		if it.ID == shell.TraySeparator {
			h += trayMenuLine
		} else {
			h += trayMenuRow
		}
	}
	return h
}

func (p *trayMenuPopup) view() {
	ui.Box().Style(
		s.Size(s.Fill), s.Background(s.Hex("#17171a")), s.Radius(14), s.Padding(7, 1), s.Overflow(s.Clip),
	).Children(func() {
		ui.DynamicOn(p.version.Get, func(int) {
			items := p.items.Peek()
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for _, it := range items {
					switch it.ID {
					case shell.TraySeparator:
						ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(4, 12), s.Background(s.RGBA(255, 255, 255, 0.08)))
					case shell.TrayNowPlaying:
						p.header(it)
					default:
						p.row(it)
					}
				}
			})
		})
	})
}

func (p *trayMenuPopup) header(it shell.TrayItem) {
	style := theme.Text(13, 600, theme.Body)
	width := ui.Current().ShapeText(it.Label, style, 1<<20).Width
	p.maxScroll = max(width-float32(trayMenuHeaderWidth), 0)
	if p.maxScroll <= 0 {
		p.scroll.Set(0)
		p.dir = 1
	}
	ui.Row().Style(s.Height(trayMenuRow), s.NoShrink(true), s.PaddingX(10), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
			ui.Text(it.Label).Style(
				style, s.TextColor(theme.Faint), s.SingleLine(true), s.NoShrink(true), s.Width(width),
				s.Dynamic(func() s.Attr { return s.Translate(-p.scroll.Get(), 0) }),
			)
		})
	})
}

func (p *trayMenuPopup) row(it shell.TrayItem) {
	text := theme.Ink
	if it.Disabled {
		text = theme.Faint
	}
	lit := s.Background(s.Hex("#232327"))
	row := ui.ButtonBase().Label(it.Label)
	if it.Disabled {
		row.Disabled(true)
	} else {
		action := it.ID
		row.OnClick(func() {
			if action == shell.TrayShowWindow || action == shell.TrayQuit {
				p.Hide()
			} else {
				// Actions such as showing the desktop lyrics may focus
				// another window; keep the menu open through that blur.
				p.ignoreBlur.Store(time.Now().Add(350 * time.Millisecond).UnixNano())
			}
			p.run(action)
		})
	}
	row.Style(
		s.Direction(s.Horizontal), s.Height(trayMenuRow), s.NoShrink(true), s.Margin(0, 6), s.PaddingX(10), s.Radius(8), s.Align(s.Center),
		s.Background(theme.Clear(theme.Raised)), s.Hover(lit),
		ui.Animate(&ui.Transition{Colors: true, Animation: theme.Curve(80*time.Millisecond, ui.Linear)}),
	).Children(func() {
		if it.Icon != "" {
			tint := theme.Muted
			if it.Disabled {
				tint = theme.Faint
			}
			widget.Icon(it.Icon, 16, tint).Style(s.NoShrink(true), s.MarginRight(8))
		}
		ui.Text(it.Label).Style(s.Grow(1), s.MinWidth(0), theme.Text(14, 600, theme.Body), s.TextColor(text))
		if it.Checked {
			widget.Icon("check", 16, theme.Accent)
		}
	})
}
