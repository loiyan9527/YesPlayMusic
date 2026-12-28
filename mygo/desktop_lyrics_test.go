package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/lyrics"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	models "github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/platform"
	"github.com/qier222/YesPlayMusic/mygo/internal/player"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/assets"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

type dlNoopEngine struct{}

func (dlNoopEngine) Load(player.File, time.Duration, bool) {}
func (dlNoopEngine) Queue(player.File)                     {}
func (dlNoopEngine) Unqueue()                              {}
func (dlNoopEngine) Stop()                                 {}
func (dlNoopEngine) SetPaused(bool)                        {}
func (dlNoopEngine) Seek(time.Duration)                    {}
func (dlNoopEngine) SetGain(player.Gain)                   {}
func (dlNoopEngine) SetVolume(float64)                     {}
func (dlNoopEngine) SetFade(float64)                       {}
func (dlNoopEngine) SetEqualizer(models.Gains)             {}
func (dlNoopEngine) Levels() (player.Levels, bool)         { return player.Levels{}, false }

type dlMemSession struct{}

func (dlMemSession) Load() (platform.Queue, platform.Place, error) {
	return platform.Queue{}, platform.Place{}, nil
}
func (dlMemSession) SaveQueue(platform.Queue) error { return nil }
func (dlMemSession) SavePlace(platform.Place) error { return nil }

func TestSnapshotAround(t *testing.T) {
	lines := []lyrics.Line{
		{Start: 0, Text: "One", Translation: "一"},
		{Start: 10 * time.Second, Text: "Two"},
		{Start: 20 * time.Second, Text: "Three", Translation: "  三  "},
	}
	s := snapshotAround(lines, 2*time.Second, 30)
	if s.cur.text != "One" || s.cur.translation != "一" || !s.hasCur {
		t.Errorf("current = %+v", s.cur)
	}
	if s.next.text != "Two" || s.next.translation != "" || !s.hasNext {
		t.Errorf("next = %+v, hasNext %v", s.next, s.hasNext)
	}
	s = snapshotAround(lines, -time.Second, 30)
	if s.cur.text != "One" {
		t.Errorf("before start cur = %q, want first line", s.cur.text)
	}
	s = snapshotAround(lines, 25*time.Second, 30)
	if s.cur.text != "Three" || s.cur.translation != "三" || s.hasNext {
		t.Errorf("last line snapshot = %+v, hasNext %v", s, s.hasNext)
	}
	s = snapshotAround(nil, 0, 30)
	if s.hasCur || s.hasNext {
		t.Error("empty lyrics gave lines")
	}
}

func TestOverlayHeightTracksContent(t *testing.T) {
	full := snapshotAround([]lyrics.Line{
		{Start: 0, Text: "a", Translation: "t"},
		{Start: 5 * time.Second, Text: "b", Translation: "t2"},
	}, 0, 30)
	origOnly := snapshotAround([]lyrics.Line{
		{Start: 0, Text: "a"},
		{Start: 5 * time.Second, Text: "b"},
	}, 0, 30)
	big := snapshotAround(fullLines(), 0, 44)
	if overlayHeight(30, origOnly) >= overlayHeight(30, full) {
		t.Error("lines without translations were not shorter")
	}
	if overlayHeight(44, big) <= overlayHeight(30, full) {
		t.Error("larger font did not grow the overlay")
	}
}

func fullLines() []lyrics.Line {
	return []lyrics.Line{
		{Start: 0, Text: "a", Translation: "t"},
		{Start: 5 * time.Second, Text: "b", Translation: "t2"},
	}
}

func TestDesktopLyricsOverlayView(t *testing.T) {
	if err := assets.RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	l10n.Set("en")
	defer l10n.Set("zh")

	live := settings.NewLive(settings.New(platform.NewPrefsFile(t.TempDir())))
	pb := playback.New(dlNoopEngine{}, playback.Options{Session: dlMemSession{}, Post: func(func()) {}})
	defer pb.Close()
	pb.PlayInOrder(playback.Songs{Tracks: []*models.Track{{ID: "a", Duration: time.Minute}}})

	words := &models.Lyrics{Lines: []models.LyricLine{
		{Start: 0, End: 10 * time.Second, Text: "First line", Translation: "第一行"},
		{Start: 10 * time.Second, End: 20 * time.Second, Text: "Second line", Translation: "第二行"},
		{Start: 20 * time.Second, Text: "Third line"},
	}}
	posted := make(chan func(), 4)
	l := lyrics.New(func(*models.Track) *models.Lyrics { return words }, func(fn func()) { posted <- fn })
	l.Show(&models.Track{ID: "song"})
	select {
	case fn := <-posted:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("lyrics never loaded")
	}

	d := &desktopLyrics{
		settings: live, lyrics: l, playback: pb,
		fontSize:    ui.NewSignal(settings.DesktopLyricFontDefault),
		locked:      ui.NewSignal(false),
		lockedHover: ui.NewSignal(false),
	}
	pb.Seek(time.Second)
	tt := ui.NewTester(d.view, dlWidth, 360)
	defer tt.Close()

	// The overlay paints no background: a spot away from the text stays
	// transparent so the desktop shows through.
	img := tt.Image()
	for _, p := range []struct{ x, y int }{{10, 10}, {dlWidth / 2, 10}, {10, 350}} {
		if a := img.RGBAAt(p.x, p.y).A; a != 0 {
			t.Errorf("overlay painted background at (%d,%d): alpha %d", p.x, p.y, a)
		}
	}

	if _, ok := tt.Find("First line"); !ok {
		t.Error("current original not shown")
	}
	if _, ok := tt.Find("第一行"); !ok {
		t.Error("current translation not shown alongside original")
	}
	if _, ok := tt.Find("Second line"); !ok {
		t.Error("next original not shown")
	}

	// A line without a translation shows only its original.
	pb.Seek(21 * time.Second)
	tt.Frame()
	if _, ok := tt.Find("Third line"); !ok {
		t.Error("line without translation not shown")
	}
	if _, ok := tt.Find("第二行"); ok {
		t.Error("stale translation still shown")
	}

	// Hover brings out the controls; font and lock buttons work.
	pb.Seek(time.Second)
	tt.MoveTo(ui.Point{X: dlWidth / 2, Y: dlTipClear + dlToolbarH/2})
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click(l10n.DesktopLyricFontLarger()); err != nil {
		t.Fatalf("font larger button: %v", err)
	}
	if got := d.fontSize.Peek(); got != settings.DesktopLyricFontDefault+dlFontStep {
		t.Errorf("font size = %d", got)
	}
	if got := live.DesktopLyricFontSize(); got != d.fontSize.Peek() {
		t.Errorf("saved font size = %d, want %d", got, d.fontSize.Peek())
	}
	if err := tt.Click(l10n.DesktopLyricLockTip()); err != nil {
		t.Fatalf("lock button: %v", err)
	}
	if !d.locked.Peek() || !live.DesktopLyricLocked() {
		t.Error("lock state not set or saved")
	}

	// Leaving a locked overlay hides every control.
	tt.MoveTo(ui.Point{X: -10, Y: -10})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find(l10n.DesktopLyricFontLarger()); ok {
		t.Error("control pill still shown while locked and unhovered")
	}
	if _, ok := tt.Find(l10n.DesktopLyricUnlockTip()); ok {
		t.Error("unlock button still shown while locked and unhovered")
	}
	img = tt.Image()
	for y := 0; y < dlTipClear+dlToolbarH; y++ {
		for x := 0; x < dlWidth; x++ {
			if a := img.RGBAAt(x, y).A; a != 0 {
				t.Fatalf("locked overlay paints at (%d,%d) in the control strip: alpha %d", x, y, a)
			}
		}
	}
	// The desktop cursor can reveal the unlock button through the lyric area
	// even while the window receives no native hover events there.
	bounds := mygo.Rectangle{X: -1300, Y: 300, Width: dlWidth, Height: 360}
	point := mygo.Point{X: bounds.X + dlWidth/2, Y: bounds.Y + dlTipClear + dlToolbarH + dlStripGap + 20}
	d.lockedHover.Set(lyricsContainsPointer(bounds, point))
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	unlock, ok := tt.Find(l10n.DesktopLyricUnlockTip())
	if !ok {
		t.Fatal("locked hover shows no unlock button")
	}
	if unlock.Center().X != dlWidth/2 {
		t.Errorf("unlock button center = %v, want x = %v", unlock.Center(), dlWidth/2)
	}
	if _, ok := tt.Find(l10n.DesktopLyricFontLarger()); ok {
		t.Error("locked hover shows the other controls too")
	}
	point.Y = bounds.Y + bounds.Height
	d.lockedHover.Set(lyricsContainsPointer(bounds, point))
	tt.Frame()
	if _, ok := tt.Find(l10n.DesktopLyricUnlockTip()); ok {
		t.Error("unlock button stayed visible when the desktop cursor left the overlay")
	}
	point.Y--
	d.lockedHover.Set(lyricsContainsPointer(bounds, point))
	tt.Frame()
	if err := tt.Click(l10n.DesktopLyricUnlockTip()); err != nil {
		t.Fatalf("click unlock button: %v", err)
	}
	if d.locked.Peek() {
		t.Error("pill did not unlock")
	}
	if live.DesktopLyricLocked() {
		t.Error("unlocked state not saved")
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	// The lock button keeps its slot when the pill grows around it, so the
	// pointer that clicked unlock stays over the same button.
	lock, ok := tt.Find(l10n.DesktopLyricLockTip())
	if !ok {
		t.Fatal("unlocked pill shows no lock button")
	}
	if absf(lock.Center().X-unlock.Center().X) > 0.5 || absf(lock.Center().Y-unlock.Center().Y) > 0.5 {
		t.Errorf("lock button moved under the pointer: unlock %v, lock %v", unlock.Center(), lock.Center())
	}
	if _, ok := tt.Find(l10n.DesktopLyricFontLarger()); !ok {
		t.Error("unlocked pill hides the other controls")
	}

	// A light background card switches the lyrics to dark ink with a light
	// halo, so no black stroke shows on white.
	live.SetDesktopLyricBackground("#FFFFFF")
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	line, ok := tt.Find("First line")
	if !ok {
		t.Fatal("current line missing with background")
	}
	img = tt.Image()
	if got := img.RGBAAt(int(line.X)-12, int(line.Y+line.H/2)); got.A != 255 || got.R < 245 || got.G < 245 || got.B < 245 {
		t.Errorf("white card not painted behind lyrics: %+v", got)
	}
	dark, total := 0, 0
	for y := int(line.Y); y < int(line.Y+line.H); y++ {
		for x := int(line.X); x < int(line.X+line.W); x++ {
			c := img.RGBAAt(x, y)
			if c.A > 0 {
				total++
				if c.R < 90 && c.G < 90 && c.B < 90 {
					dark++
				}
			}
		}
	}
	if total > 0 && dark < total/20 {
		t.Errorf("lyrics on white card have %d dark of %d painted pixels, want dark ink", dark, total)
	}
	if _, ok := tt.Find("First line"); !ok {
		t.Error("current line lost after background change")
	}
}

func absf(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
