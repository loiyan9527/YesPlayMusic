package pages

import (
	"math"
	"slices"
	"sort"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// The record shelf, in DIPs of a page 760 high, which it scales from.
const (
	shelfDesignHeight = 760
	shelfDragPx       = 115 // dragged per record
	shelfSpacing      = 4
	shelfOverscan     = 160
	shelfTall         = 548 // of a record pulled out
	shelfSpine        = 512 // of a record on the shelf
	shelfSpineWidth   = 60  // of every record: keeps the covers the same size
	shelfOpenWidth    = 420
	shelfFade         = 120
	// Records around the view whose cover colors are taken ahead of time.
	shelfWarmStill  = 16
	shelfWarmAhead  = 32 // while moving, ahead of the motion
	shelfWarmBehind = 8  // and behind it
	shelfWarmJump   = 24 // around the destination of a jump
)

var shelfSpring = theme.Curve(520*time.Millisecond, theme.Springy(0.06))

// shelfState is what the shelf keeps while other pages show: the record at
// its middle, for each tab.
type shelfState struct{ ids map[string]*ui.Signal[string] }

func newShelfState() *shelfState { return &shelfState{ids: map[string]*ui.Signal[string]{}} }

func (s *shelfState) id(tab string) *ui.Signal[string] {
	if s.ids[tab] == nil {
		s.ids[tab] = ui.NewSignal("")
	}
	return s.ids[tab]
}

// shelfOpen is how far record i is pulled out with the shelf at pos: all at
// the middle, and back on the shelf one record away.
func shelfOpen(i int, pos float32) float32 {
	return min(max(1-float32(math.Abs(float64(float32(i)-pos))), 0), 1)
}

// orderShelf puts albums by title, or by year with the newest first and
// those of no year last.
func orderShelf(albums []*model.Album, byTitle bool) []*model.Album {
	out := slices.Clone(albums)
	if byTitle {
		model.SortByText(out, func(a *model.Album) string { return a.Name }, false)
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		x, y := out[i].Year, out[j].Year
		if x > 0 && y > 0 {
			return x > y
		}
		return x > 0 && y <= 0
	})
	return out
}

// shelfGeometry is where the records of a shelf are with all on the shelf.
type shelfGeometry struct {
	entries []shelfEntry
	spines  []float32
	lefts   []float32
	index   map[string]int
}

func newShelfGeometry(entries []shelfEntry) *shelfGeometry {
	g := &shelfGeometry{entries: entries, index: map[string]int{}}
	x := float32(0)
	for i, e := range entries {
		spine := spineOfEntry(e)
		g.spines = append(g.spines, spine)
		g.lefts = append(g.lefts, x)
		x += spine + shelfSpacing
		if _, ok := g.index[e.ID]; !ok {
			g.index[e.ID] = i
		}
	}
	return g
}

// shelfFrame is where the records are with the shelf at pos, in a view as
// wide as width. At most two records are pulled out, so the others are where
// they would be on the shelf, moved by those.
type shelfFrame struct {
	g        *shelfGeometry
	pos      float32
	expand   float32 // how far the pulled-out record is allowed to open
	width    float32
	affected [][2]float32 // index, and how much wider than on the shelf
	shift    float32      // that puts pos at the middle
}

func (g *shelfGeometry) frame(pos, width, expand float32) shelfFrame {
	f := shelfFrame{g: g, pos: pos, expand: expand, width: width}
	n := len(g.spines)
	floor := int(math.Floor(float64(pos)))
	for i := floor - 1; i <= floor+2; i++ {
		if i >= 0 && i < n {
			if o := shelfOpen(i, pos) * expand; o > 0 {
				f.affected = append(f.affected, [2]float32{float32(i), (shelfOpenWidth + 16 - g.spines[i]) * o})
			}
		}
	}
	if n == 0 {
		return f
	}
	var anchor float32
	if n == 1 {
		// Pulled past either end, it goes on from the only record.
		anchor = f.centerAt(0) + pos*48
	} else {
		lo := min(max(floor, 0), n-2)
		a, b := f.centerAt(lo), f.centerAt(lo+1)
		anchor = a + (b-a)*(pos-float32(lo))
	}
	f.shift = width/2 - anchor
	return f
}

func (f shelfFrame) extraAt(i int) float32 {
	for _, a := range f.affected {
		if int(a[0]) == i {
			return a[1]
		}
	}
	return 0
}

func (f shelfFrame) extraBefore(i int) float32 {
	var out float32
	for _, a := range f.affected {
		if int(a[0]) < i {
			out += a[1]
		}
	}
	return out
}

func (f shelfFrame) widthAt(i int) float32  { return f.g.spines[i] + f.extraAt(i) }
func (f shelfFrame) leftAt(i int) float32   { return f.g.lefts[i] + f.extraBefore(i) }
func (f shelfFrame) rightAt(i int) float32  { return f.leftAt(i) + f.widthAt(i) }
func (f shelfFrame) centerAt(i int) float32 { return f.leftAt(i) + f.widthAt(i)/2 }

// visible are the records in view, with some room either side.
func (f shelfFrame) visible() (first, end int) {
	n := len(f.g.spines)
	if n == 0 || f.width <= 0 {
		return 0, 0
	}
	first = sort.Search(n, func(i int) bool { return f.shift+f.rightAt(i) > -shelfOverscan })
	end = first + sort.Search(n-first, func(k int) bool { return f.shift+f.leftAt(first+k) >= f.width+shelfOverscan })
	return first, end
}

// at is the record at x, y in the shelf, or -1.
func (f shelfFrame) at(x, y float32) int {
	n := len(f.g.spines)
	i := sort.Search(n, func(i int) bool { return f.shift+f.rightAt(i) > x }) // the first that ends after x
	if i == n || f.shift+f.leftAt(i) > x || y < shelfTall-shelfItemHeight(i, f.pos, f.expand) {
		return -1
	}
	return i
}

func shelfItemHeight(i int, pos, expand float32) float32 {
	return shelfSpine + 36*shelfOpen(i, pos)*expand
}

// shelf is the record-shelf display shared by songs, albums and playlists:
// the records side by side, the one at the middle pulled out, with a
// timeline below.
type shelf struct {
	l        *Library
	tab      string // whose record is at the middle, and which order the timeline uses
	byTitle  func() bool
	entries  func() []shelfEntry
	ctx      *ui.Context // its clock, which a test moves
	geometry *ui.Memo[*shelfGeometry]
	pos      *ui.Animated
	expand   *ui.Animated      // 0 while moving fast, eases to 1 once settled
	width    *ui.Memo[float32] // of the shelf, in design DIPs
	target   int
	dragging *ui.Signal[bool]
	dragPos  float32
	hovered  *ui.Signal[int]

	pressed  bool
	moved    bool
	pressX   float32
	samples  []dragSample
	touch    gesture
	lastWide time.Time // of the last precise scroll
}

type dragSample struct {
	at time.Time
	x  float32
}

// newShelf makes the shelf before its view, so the toolbar above it can
// already locate a record by the song playing.
func (l *Library) newShelf(tab string, entries func() []shelfEntry, byTitle func() bool) *shelf {
	geometry := ui.NewMemoFunc(func() *shelfGeometry {
		return newShelfGeometry(entries())
	}, nil)
	return &shelf{
		l: l, tab: tab, byTitle: byTitle, entries: entries,
		ctx: ui.Current(), geometry: geometry,
		dragging: ui.NewSignal(false), hovered: ui.NewSignal(-1),
	}
}

// selected is the place of the record at the middle.
func (sh *shelf) selected() int {
	g := sh.geometry.Get()
	if i, ok := g.index[sh.l.shelf.id(sh.tab).Get()]; ok {
		return i
	}
	return 0
}

// shelfAnimation keeps short steps brisk and eases long jumps smoothly,
// instead of whipping across hundreds of records in a few frames.
func shelfAnimation(from, to float32) ui.Animation {
	d := float32(math.Abs(float64(to - from)))
	if d <= 2 {
		return shelfSpring
	}
	ms := 380 + min(d, 80)*10
	return theme.Curve(time.Duration(ms)*time.Millisecond, theme.EaseOutCubic)
}

func (sh *shelf) goTo(i int) {
	entries := sh.geometry.Peek().entries
	if len(entries) == 0 {
		return
	}
	i = min(max(i, 0), len(entries)-1)
	sh.target = i
	sh.dragging.Set(false)
	sh.expand.Set(0)
	sh.pos.Animate(float32(i), shelfAnimation(sh.pos.Peek(), float32(i)))
	sh.l.shelf.id(sh.tab).Set(entries[i].ID)
	sh.warmAround(i)
}

func (sh *shelf) openEntry(i int) {
	if entries := sh.geometry.Peek().entries; i >= 0 && i < len(entries) && entries[i].Open != nil {
		entries[i].Open()
	}
}

func (sh *shelf) view() {
	sh.target = ui.Untrack(sh.selected)
	sh.pos = ui.NewAnimated(float32(sh.target), shelfSpring)
	sh.expand = ui.NewAnimated(1, theme.Curve(260*time.Millisecond, theme.EaseOutCubic))
	ui.Watch(sh.selected, func(i, _ int) {
		// Chosen elsewhere, as by another order: slide there.
		if !sh.dragging.Peek() && i != sh.target {
			sh.target = i
			sh.pos.Animate(float32(i), shelfAnimation(sh.pos.Peek(), float32(i)))
			sh.warmAround(i)
		}
	})
	// Only pull out the middle record once the shelf has come to rest.
	ui.Watch(sh.pos.Settled, func(rest, was bool) {
		if rest && !was && !ui.Untrack(sh.dragging.Get) {
			sh.expand.Set(1)
		}
	})

	var outer ui.Element
	outer = ui.Box().Label(l10n.TabAlbums()).Focusable().AutoFocus().OnKey(sh.key).
		Style(s.Size(s.Fill), s.Overflow(s.Clip))
	size := outer.Size()
	scale := ui.NewMemo(func() float32 { return min(max(size.Get().Height/shelfDesignHeight, 0.55), 2) })
	sh.width = ui.NewMemo(func() float32 { return size.Get().Width / scale.Get() })
	outer.Children(func() {
		ui.Column().Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0),
			s.Width(sh.width.Get), s.Height(func() float32 { return size.Get().Height / scale.Get() }),
			ui.LivePose(func() s.Transform {
				return s.Transform{Scale: scale.Get(), OriginX: s.Frac(0), OriginY: s.Frac(0)}
			}),
		).Children(func() {
			ui.Box().Style(s.Height(4), s.NoShrink(true))
			sh.records()
			ui.Box().Style(s.Height(12), s.NoShrink(true))
			sh.timeline()
		})
	})
}

func (sh *shelf) key(e ui.KeyEvent) bool {
	switch e.Key {
	case ui.KeyRight:
		sh.goTo(sh.target + 1)
	case ui.KeyLeft:
		sh.goTo(sh.target - 1)
	case ui.KeyEnter:
		sh.openEntry(sh.target)
	default:
		return false
	}
	return true
}

// frame is where the records are now.
func (sh *shelf) frame() shelfFrame {
	return sh.geometry.Get().frame(sh.pos.Get(), sh.width.Get(), sh.expand.Get())
}

// warm takes the colors of the records around the view, so they have them
// when they come in instead of starting with the plain palette. It asks for
// the records nearest the view last, as the palette workers take the last
// asked first.
func (sh *shelf) warm(f shelfFrame) {
	pal := sh.l.Palettes
	if pal == nil {
		return
	}
	entries := f.g.entries
	first, end := f.visible()
	dir := 0
	if sh.pos != nil {
		switch v := sh.pos.Velocity(); {
		case v > 0.05:
			dir = 1
		case v < -0.05:
			dir = -1
		default:
			if target := sh.pos.Target(); target > sh.pos.Peek()+0.01 {
				dir = 1
			} else if target < sh.pos.Peek()-0.01 {
				dir = -1
			}
		}
	}
	for _, i := range shelfWarmOrder(first, end, len(entries), dir) {
		pal.Warm(entries[i].Cover)
	}
}

// warmAround takes the colors of the records near i, for a jump whose
// destination is known before its view is.
func (sh *shelf) warmAround(i int) {
	pal := sh.l.Palettes
	if pal == nil {
		return
	}
	entries := sh.geometry.Peek().entries
	if len(entries) == 0 {
		return
	}
	i = min(max(i, 0), len(entries)-1)
	lo, hi := max(i-shelfWarmJump, 0), min(i+shelfWarmJump+1, len(entries))
	for d := shelfWarmJump; d >= 0; d-- {
		if j := i - d; j >= lo {
			pal.Warm(entries[j].Cover)
		}
		if d > 0 {
			if j := i + d; j < hi {
				pal.Warm(entries[j].Cover)
			}
		}
	}
}

// shelfWarmOrder are the records around the view [first, end) to take colors
// of, in the order to ask: the last asked is loaded first, so the farthest
// records are asked first and those nearest the view last. While moving, the
// side the shelf moves toward gets more records than the side it leaves.
func shelfWarmOrder(first, end, n, dir int) []int {
	if n <= 0 {
		return nil
	}
	first = min(max(first, 0), n)
	end = min(max(end, first), n)
	before, after := shelfWarmStill, shelfWarmStill
	switch {
	case dir > 0:
		before, after = shelfWarmBehind, shelfWarmAhead
	case dir < 0:
		before, after = shelfWarmAhead, shelfWarmBehind
	}
	lo, hi := max(first-before, 0), min(end+after, n)
	order := make([]int, 0, (first-lo)+(hi-end))
	addBefore := func() {
		for i := lo; i < first; i++ {
			order = append(order, i)
		}
	}
	addAfter := func() {
		for i := hi - 1; i >= end; i-- {
			order = append(order, i)
		}
	}
	if dir < 0 {
		addAfter()
		addBefore()
	} else {
		addBefore()
		addAfter()
	}
	return order
}

func (sh *shelf) records() {
	frame := ui.NewMemoFunc(sh.frame, nil)
	// ui.For reuses rows only when the item compares equal. Pass indices,
	// not entries with closures, so scrolling keeps the records that show
	// instead of remaking them every frame from black.
	items := ui.NewMemoFunc(func() []int {
		f := frame.Get()
		first, end := f.visible()
		sh.warm(f)
		out := make([]int, 0, end-first)
		for i := first; i < end; i++ {
			out = append(out, i)
		}
		return out
	}, nil)
	sel := ui.NewMemo(sh.selected)
	still := func() bool { return !sh.dragging.Get() && sh.pos.Settled() }

	var area ui.Element
	area = ui.Box().Style(s.Height(shelfTall), s.NoShrink(true), s.Width(s.Fill), s.Overflow(s.Clip), s.Cursor(s.CursorPointer)).
		OnPointer(func(e ui.PointerEvent) { sh.pointer(e, frame) }).
		OnPointerMove(func(x, y float32) { sh.hovered.Set(ui.Untrack(frame.Get).at(x, y)) }).
		OnHover(func(in bool) {
			if !in {
				sh.hovered.Set(-1)
			}
		}).
		OnScroll(sh.scroll)
	area.Children(func() {
		ui.For(items.Get, func(i int) string {
			return strconv.Itoa(i) + "/" + sh.geometry.Peek().entries[i].ID
		}, func(i int) {
			sh.record(i, frame, sel, still)
		})
		for _, left := range []bool{true, false} {
			at, angle := s.Left(0), float32(270)
			if !left {
				at, angle = s.Right(0), 90
			}
			ui.Box().IgnoreInput(true).Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(shelfFade), at,
				ui.GradientFill(ui.LinearGradient{From: theme.Clear(theme.Ground), To: theme.Ground, Angle: angle}),
			)
		}
	})
}

// pointer drags the shelf, or opens or goes to the record pressed.
func (sh *shelf) pointer(e ui.PointerEvent, frame *ui.Memo[shelfFrame]) {
	if e.Button != 0 {
		return
	}
	now := sh.ctx.Now()
	switch e.Kind {
	case ui.PointerPress:
		sh.pressed, sh.moved, sh.pressX = true, false, e.X
		sh.samples = append(sh.samples[:0], dragSample{now, e.X})
	case ui.PointerMove:
		if !sh.pressed {
			return
		}
		if !sh.moved && math.Abs(float64(e.X-sh.pressX)) >= 1 {
			sh.moved = true
			sh.startDrag()
			sh.dragBy(e.X - sh.pressX)
		} else if sh.moved {
			sh.dragBy(e.X - sh.samples[len(sh.samples)-1].x)
		}
		sh.samples = append(sh.samples, dragSample{now, e.X})
	case ui.PointerRelease:
		if !sh.pressed {
			return
		}
		sh.pressed = false
		if sh.moved {
			sh.endDrag(sh.velocity(now))
			return
		}
		if i := ui.Untrack(frame.Get).at(e.X, e.Y); i >= 0 {
			sh.openEntry(i)
		}
	case ui.PointerCancel:
		if sh.pressed && sh.moved {
			sh.goTo(int(math.Round(float64(sh.dragPos))))
		}
		sh.pressed = false
	}
}

func (sh *shelf) startDrag() {
	sh.pos.Stop()
	sh.dragPos = sh.pos.Peek()
	sh.dragging.Set(true)
	sh.expand.Set(0)
}

// dragBy moves the shelf with the pointer, a little past either end.
func (sh *shelf) dragBy(dx float32) {
	n := float32(len(sh.geometry.Peek().entries))
	sh.dragPos = min(max(sh.dragPos-dx/shelfDragPx, -0.4), n-1+0.4)
	sh.pos.Jump(sh.dragPos)
}

// endDrag goes on as the pointer went for a moment, and to the nearest
// record.
func (sh *shelf) endDrag(velocity float32) {
	sh.goTo(int(math.Round(float64(sh.dragPos - velocity/shelfDragPx*0.15))))
}

// velocity is how fast the pointer went over its last tenth of a second, in
// DIPs a second.
func (sh *shelf) velocity(now time.Time) float32 {
	var first *dragSample
	for i := range sh.samples {
		if now.Sub(sh.samples[i].at) <= 100*time.Millisecond {
			first = &sh.samples[i]
			break
		}
	}
	last := sh.samples[len(sh.samples)-1]
	if first == nil || last.at.Sub(first.at) <= 0 {
		return 0
	}
	return (last.x - first.x) / float32(last.at.Sub(first.at).Seconds())
}

// scroll drags the shelf by a touchpad, and goes a record for a notch of a
// wheel.
func (sh *shelf) scroll(e ui.ScrollEvent) bool {
	if e.Precise {
		now := sh.ctx.Now()
		to, by, _ := sh.touch.feed(e, now)
		switch {
		case e.Momentum:
		case e.Phase == ui.ScrollEnded || e.Phase == ui.ScrollCanceled:
			if sh.dragging.Peek() {
				sh.endDrag(sh.velocity(now))
			}
		case to == axisHorizontal && e.Phase == ui.ScrollMoved:
			if !sh.dragging.Peek() {
				sh.startDrag()
				sh.samples = append(sh.samples[:0], dragSample{now, 0})
			}
			// The content follows the fingers, against the scroll.
			last := sh.samples[len(sh.samples)-1].x
			sh.dragBy(-by)
			sh.samples = append(sh.samples, dragSample{now, last - by})
		}
		return true
	}
	d := e.DY
	if math.Abs(float64(e.DX)) > math.Abs(float64(e.DY)) {
		d = e.DX
	}
	if math.Abs(float64(d)) > 4 {
		step := 1
		if d < 0 {
			step = -1
		}
		sh.goTo(sh.target + step)
	}
	return true
}

func (sh *shelf) record(i int, frame *ui.Memo[shelfFrame], sel *ui.Memo[int], still func() bool) {
	a, spine := sh.geometry.Peek().entries[i], float32(shelfSpineWidth)
	open := ui.NewMemo(func() float32 { return shelfOpen(i, sh.pos.Get()) * sh.expand.Get() })
	palette := func() paletteColors { return paletteOf(sh.l, a.Cover) }
	height := func() float32 { return shelfSpine + 36*open.Get() }
	lifted := func() bool { return sh.hovered.Get() == i && still() && open.Get() == 0 }

	slot := ui.Box().Label(widget.RatingLabel(a.Title, a.Rating)).Style(
		s.Position(s.Absolute), s.Left(0), s.Bottom(0),
		s.Width(func() float32 { return max(spine+(shelfOpenWidth+16-spine)*open.Get(), 1) }), s.Height(height),
		ui.LivePose(func() s.Transform { f := frame.Get(); return s.Transform{X: f.shift + f.leftAt(i)} }),
	)
	if a.Menu != nil {
		sh.l.contextMenu(slot, a.Menu)
	}
	// Records that come into view while the shelf is moving must show at once:
	// a fade from black makes a long locate jump look like a black screen.
	moving := ui.Untrack(sh.dragging.Get) || !ui.Untrack(sh.pos.Settled)
	delay := time.Duration(min(abs(i-ui.Untrack(sel.Get))*12, 160)) * time.Millisecond
	// An element has one live pose: the slot's places it, this one's comes in.
	slot.Children(func() {
		come := ui.Box().Style(s.Position(s.Absolute), s.Insets(0))
		if !moving {
			widget.ComeIn(come, delay)
		}
		come.Children(func() {
			lift := ui.Animate(&ui.Transition{Pose: true, Animation: theme.Curve(160*time.Millisecond, theme.EaseOut)})
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0),
				s.Left(func() float32 { return 8 * open.Get() }),
				s.Width(func() float32 { return max(spine+(shelfOpenWidth-spine)*open.Get(), 1) }),
				s.Radius(func() float32 { return 8 + 10*open.Get() }),
				s.Background(func() s.Color { return palette().card }),
				s.Shadow(func() s.BoxShadow {
					o := open.Get()
					if o <= 0.01 {
						return s.BoxShadow{}
					}
					return s.BoxShadow{Y: 24 * o, Blur: 56.4, Spread: -8, Color: s.RGBA(0, 0, 0, 0.67*o)}
				}),
				s.Overflow(s.Clip), lift, s.When(lifted, s.Y(-10)),
			).Children(func() {
				ui.Show(func() bool { return open.Get() < 0.6 }, func() {
					sh.spine(a, spine, height, palette, ui.LiveOpacity(func() float32 { return min(max(1-open.Get()/0.6, 0), 1) }))
				})
				ui.Show(func() bool { return open.Get() > 0.4 }, func() {
					sh.card(a, palette, ui.LiveOpacity(func() float32 { return min(max((open.Get()-0.4)/0.6, 0), 1) }))
				})
			})
		})
	})
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// spine is the edge of a record on the shelf: its title and artist turned on
// their side, and a small cover at the bottom.
func (sh *shelf) spine(a shelfEntry, spine float32, height func() float32, palette func() paletteColors, fade s.Attr) {
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(spine), fade).Children(func() {
		title := s.Of(theme.Text(15, 800, theme.Semi))
		artist := s.Of(theme.Text(11, 600, theme.Body))
		ui.Box().AccessHidden(true).Style(
			s.Position(s.Absolute), s.Left(0), s.Top(18), s.Width(spine),
			s.Height(func() float32 { return height() - spine - 30 }),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			c := palette()
			room := max(r.H-10, 0)
			t := p.ShapeText(a.Title, title, room*2/3)
			at := p.ShapeText(a.Subtitle, artist, room/3)
			if len(t.Lines) == 0 {
				return
			}
			// Turned a quarter clockwise, the lines read downwards, their
			// tops to the right, with the baselines of both on one line.
			base := t.Lines[0].Baseline
			middle := r.X + (spine+t.Height)/2
			p.Transform(ui.Matrix{B: 1, C: -1, X: middle, Y: r.Y}, func() {
				p.Text(t, 0, 0, c.onCard)
				if a.Subtitle != "" && len(at.Lines) > 0 {
					p.Text(at, t.Width+10, base-at.Lines[0].Baseline, c.onCard.Alpha(0.7))
				}
			})
		})
		ui.Box().Style(s.Position(s.Absolute), s.Left(6), s.Bottom(6)).Children(func() {
			widget.Cover(sh.l.Artwork, a.Cover, spine-12, 4)
		})
	})
}

// card is a record pulled out: its cover, title, artist and year, and what
// plays it.
func (sh *shelf) card(a shelfEntry, palette func() paletteColors, fade s.Attr) {
	fg := func() s.Color { return palette().onCard }
	ui.Column().Style(s.Position(s.Absolute), s.Left(20), s.Top(20), s.Width(380), fade).Children(func() {
		widget.Cover(sh.l.Artwork, a.Cover, 380, 10)
		ui.Box().Style(s.MarginTop(10)).Children(func() {
			widget.RatedTitle(a.Title, a.Rating, theme.Text(30, 900, theme.Wide), s.TextColor(fg))
		})
		ui.Row().Style(s.MarginTop(6), s.PaddingLeft(2), s.Gap(12), s.Align(s.Center)).Children(func() {
			if a.Subtitle != "" {
				ui.Text(a.Subtitle).Style(theme.Text(13, 600, theme.Body), s.TextColor(func() s.Color { return fg().Alpha(0.75) }), s.Shrink(1))
			}
			note := a.Note
			if note == "" {
				note = shelfYearNote(a.Year)
			}
			if note != "" {
				ui.Text(note).Style(theme.Text(13, 600, theme.Body), s.TextColor(func() s.Color { return fg().Alpha(0.5) }), s.NoShrink(true))
			}
		})
		ui.Row().Style(s.MarginTop(12), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.ButtonBase().Label(l10n.ActionPlay()).OnClick(func() {
				if a.Play != nil {
					a.Play()
				}
			}).Group().
				Style(widget.Press(0.94), s.GroupHover(s.Scale(1.06))).
				Children(func() {
					ui.Row().Style(s.Size(56), s.Radius(28), s.Background(theme.White), s.Align(s.Center), s.Justify(s.Center)).
						Children(func() { widget.Icon("play", 24, theme.Ground) })
				})
			more := widget.CoverIconButton("more", l10n.ActionMore(), func() bool { return palette().dark }, nil)
			if a.Menu != nil {
				sh.l.buttonMenu(more, a.Menu)
			}
		})
	})
}
