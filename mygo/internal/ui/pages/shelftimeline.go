package pages

import (
	"math"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/artwork"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
)

// paletteColors are the colors of a card in the color of its cover.
type paletteColors struct {
	card, onCard, deep s.Color
	dark               bool // the card is light, with dark text
}

func paletteOf(l *Library, cover string) paletteColors {
	return colorsOf(l.Palettes.Of(cover))
}

func colorsOf(p artwork.Palette) paletteColors {
	c := func(v interface{ RGBA() (r, g, b, a uint32) }) s.Color {
		r, g, b, _ := v.RGBA()
		return s.RGBA(uint8(r>>8), uint8(g>>8), uint8(b>>8), 1)
	}
	return paletteColors{card: c(p.Card), onCard: c(p.OnCard), deep: c(p.Deep), dark: p.DarkText()}
}

// The ticks of the timeline under the shelf, in DIPs from its top: the text
// over the pointer, the arrow, a gap, the current tick, then the marks.
const (
	ticksStep   = 11.5
	ticksLabel  = 12
	ticksArrow  = 6
	ticksGap    = 6
	ticksColumn = 20
	ticksBase   = ticksLabel + ticksArrow + ticksGap + ticksColumn
	ticksHeight = ticksBase + 24
)

// tickMark is a year or an A-Z initial under the ruler. In A-Z mode every
// letter shows, with disabled for those that have no records and target naming
// the nearest record to jump to.
type tickMark struct {
	pos      float32 // fraction of the ruler in A-Z mode, record index in year mode
	text     string
	strong   bool
	level    int
	disabled bool
	target   int
}

// shelfMarks are the marks of a shelf: all of A-Z when ordered by title, or
// the years when ordered by release.
func shelfMarks(entries []shelfEntry, byTitle bool) []tickMark {
	var marks []tickMark
	if byTitle {
		titles := make([]string, len(entries))
		for i, e := range entries {
			titles[i] = e.Title
		}
		places := azPlaces(titles, func(i int) float32 { return float32(i) })
		last := float32(max(len(azLetters)-1, 1))
		for slot, p := range places {
			marks = append(marks, tickMark{
				pos: float32(slot) / last, text: p.letter,
				disabled: !p.on, target: p.row,
			})
		}
		return marks
	}
	for i, e := range entries {
		y := e.Year
		if y <= 0 || (i > 0 && entries[i-1].Year == y) {
			continue
		}
		level := 0
		switch {
		case y%10 == 0:
			level = 2
		case y%5 == 0:
			level = 1
		}
		marks = append(marks, tickMark{pos: float32(i), text: strconv.Itoa(y), level: level})
	}
	return marks
}

// placedMark is a mark laid out where it shows.
type placedTick struct {
	text  *ui.TextLayout
	left  float32
	alpha float32
}

// timeline is the ruler under the shelf: a tick a step, the one of the
// current album strong, and the ticks near it longer. A press goes to the
// album nearest.
func (sh *shelf) timeline() {
	byTitle := sh.byTitle
	sel := ui.NewMemo(sh.selected)
	marks := ui.NewMemoFunc(func() []tickMark {
		g := sh.geometry.Get()
		marks := shelfMarks(g.entries, byTitle())
		if len(g.entries) == 0 {
			return marks
		}
		cur := g.entries[min(sel.Get(), len(g.entries)-1)]
		strong := strconv.Itoa(cur.Year)
		if byTitle() {
			strong = model.SortInitial(cur.Title)
		}
		for i := range marks {
			marks[i].strong = !marks[i].disabled && marks[i].text == strong
		}
		return marks
	}, nil)
	width := ui.NewSignal(float32(0))
	span := func() float32 {
		n := len(sh.geometry.Get().entries)
		return (width.Get() - 3) / float32(max(1, n-1))
	}
	azX := func(slot int) float32 {
		return float32(slot) / float32(len(azLetters)-1) * (width.Get() - 3)
	}
	current := ui.AnimateTo(func() float32 {
		if byTitle() {
			g := sh.geometry.Peek()
			if len(g.entries) > 0 {
				cur := g.entries[min(sel.Get(), len(g.entries)-1)]
				return azX(azSlot(model.SortInitial(cur.Title)))
			}
			return 0
		}
		return float32(sel.Get()) * span()
	}, theme.Curve(420*time.Millisecond, theme.EaseOut))
	over := ui.NewAnimated(0, ui.Animation{Duration: 120 * time.Millisecond, Ease: theme.EaseOut, NonMotion: true})
	var pointerX float32
	var placed []placedTick
	var placedFor []tickMark
	var placedWidth float32

	var el ui.Element
	el = ui.Box().AccessHidden(true).Style(s.Height(ticksHeight), s.NoShrink(true), s.MarginX(40), s.Cursor(s.CursorPointer)).
		OnPointerMove(func(x, _ float32) { pointerX = x; el.Repaint() }).
		OnHover(func(in bool) {
			if in {
				over.Set(1)
			} else {
				over.Set(0)
			}
		}).
		OnPointer(func(e ui.PointerEvent) {
			if e.Kind != ui.PointerRelease || e.Button != 0 {
				return
			}
			if byTitle() {
				w := max(ui.Untrack(width.Get)-3, 1)
				slot := int(math.Round(float64(e.X / w * float32(len(azLetters)-1))))
				if ms := marks.Peek(); slot >= 0 && slot < len(ms) {
					sh.goTo(ms[slot].target)
				}
				return
			}
			sh.goTo(int(math.Round(float64(e.X / ui.Untrack(span)))))
		})
	size := el.Size()
	ui.Watch(func() float32 { return size.Get().Width }, func(w, _ float32) { width.Set(w) })
	ui.Watch(current.Get, func(float32, float32) { el.Repaint() })
	ui.Watch(over.Get, func(float32, float32) { el.Repaint() })
	ui.WatchFunc(marks.Get, func([]tickMark, []tickMark) { el.Repaint() }, slices.Equal)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		w := r.W
		albums := sh.geometry.Peek().entries
		label := theme.Text(11, 600, theme.Body)
		strongLabel := theme.Text(11, 700, theme.Body)
		n := int(math.Floor(float64((w - 3) / ticksStep)))
		curX := current.Peek()
		ci := min(max(int(math.Round(float64(curX/ticksStep))), 0), n)
		hover := min(max(int(math.Round(float64(pointerX/ticksStep))), 0), n)
		t := over.Peek()
		for i := 0; i <= n; i++ {
			x := float32(i) * ticksStep
			d := float64(x - curX)
			h := 5 + 15*float32(math.Exp(-(d*d)/(2*34*34)))
			a := float32(0.28)
			if i == hover && i != ci {
				h += (20 - h) * t
				a += (0.6 - a) * t
			}
			if i == ci {
				h, a = 20, 1
			}
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y + ticksBase - h, W: 3, H: h}, theme.Ink.Alpha(a), 1.5)
		}
		cx := r.X + float32(ci)*ticksStep
		tip := r.Y + ticksBase - ticksColumn - ticksGap
		var arrow ui.Path
		arrow.MoveTo(cx-3.5, tip-ticksArrow)
		arrow.LineTo(cx+6.5, tip-ticksArrow)
		arrow.LineTo(cx+1.5, tip)
		arrow.Close()
		p.FillPath(&arrow, theme.Ink)

		ms := marks.Peek()
		az := byTitlePeek(sh)
		if t > 0 && hover != ci && len(albums) > 0 {
			var text string
			var hx float32
			if az {
				w3 := max(w-3, 1)
				slot := min(max(int(math.Round(float64(pointerX/w3*float32(len(azLetters)-1)))), 0), len(azLetters)-1)
				if slot < len(ms) {
					m := ms[slot]
					text = m.text
					if !m.disabled && m.target >= 0 && m.target < len(albums) {
						text += " · " + albums[m.target].Title
					}
					hx = m.pos*w3 + 1.5
				}
			} else {
				sp := (w - 3) / float32(max(1, len(albums)-1))
				nearest := min(max(int(math.Round(float64(float32(hover)*ticksStep/sp))), 0), len(albums)-1)
				a := albums[nearest]
				text = a.Title
				if a.Year > 0 {
					text = strconv.Itoa(a.Year)
				}
				hx = float32(hover)*ticksStep + 1.5
			}
			if text != "" {
				l := p.ShapeText(text, label, 240)
				lx := min(max(hx-l.Width/2, 0), max(w-l.Width, 0))
				p.Text(l, r.X+lx, r.Y+ticksLabel-l.Height, theme.Ink.Alpha(0.9*t))
			}
		}

		if placed == nil || placedWidth != w || !slices.Equal(placedFor, ms) {
			placed, placedFor, placedWidth = placeTicks(ms, w, len(albums), az, func(m tickMark) *ui.TextLayout {
				if m.strong {
					return p.ShapeText(m.text, strongLabel, 0)
				}
				return p.ShapeText(m.text, label, 0)
			}), ms, w
		}
		for _, pt := range placed {
			p.Text(pt.text, r.X+pt.left, r.Y+ticksBase+10, theme.Ink.Alpha(pt.alpha))
		}
	})
}

func byTitlePeek(sh *shelf) bool { return sh.byTitle() }

// placeTicks places each mark under its tick. In A-Z mode all letters stay,
// with empty ones dimmed; in year mode those too near one placed are left out.
func placeTicks(marks []tickMark, w float32, albums int, az bool, shape func(tickMark) *ui.TextLayout) []placedTick {
	type laid struct {
		mark tickMark
		text *ui.TextLayout
		left float32
	}
	all := make([]laid, len(marks))
	for i, m := range marks {
		var x float32
		if az {
			x = m.pos * (w - 3)
		} else {
			x = m.pos / float32(max(1, albums-1)) * (w - 3)
		}
		t := shape(m)
		all[i] = laid{m, t, min(max(x-t.Width/2+1.5, 0), max(w-t.Width, 0))}
	}
	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		x, y := all[a].mark, all[b].mark
		if x.strong != y.strong {
			if x.strong {
				return -1
			}
			return 1
		}
		return y.level - x.level
	})
	const minGap = 10
	var taken [][2]float32
	var out []placedTick
	for _, k := range order {
		l := all[k]
		right := l.left + l.text.Width
		if !az && slices.ContainsFunc(taken, func(t [2]float32) bool { return l.left < t[1]+minGap && right > t[0]-minGap }) {
			continue
		}
		taken = append(taken, [2]float32{l.left, right})
		alpha := float32(0.4)
		switch {
		case l.mark.disabled:
			alpha = 0.12
		case l.mark.strong:
			alpha = 1
		}
		out = append(out, placedTick{l.text, l.left, alpha})
	}
	return out
}
