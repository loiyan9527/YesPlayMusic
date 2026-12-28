package artwork

import (
	"errors"
	"image"
	"image/color"
	"slices"
	"sync"
	"testing"
	"time"
)

type memoryStore struct {
	saved chan map[string]uint32
	start map[string]uint32
}

func (m *memoryStore) Load() map[string]uint32 { return m.start }
func (m *memoryStore) Save(c map[string]uint32) error {
	m.saved <- c
	return nil
}

func TestPalettes(t *testing.T) {
	red := color.RGBA{200, 30, 60, 255}
	posts := make(chan func(), 8)
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{"/kept.jpg": 0xff00ff00}}
	p := NewPalettes(func(string, int) (image.Image, error) {
		return pixels(func(int) color.RGBA { return red }), nil
	}, func(f func()) { posts <- f }, store)

	if got := p.Of("/kept.jpg"); got != PaletteOf(color.RGBA{0, 255, 0, 255}) {
		t.Errorf("a kept color reads as %v", got)
	}
	if got := p.Of("/new.jpg"); got != PlainPalette {
		t.Errorf("before the colors are taken: %v", got)
	}
	select {
	case f := <-posts:
		f()
	case <-time.After(5 * time.Second):
		t.Fatal("the colors never came")
	}
	if got := p.Of("/new.jpg"); got != PaletteOf(red) {
		t.Errorf("after: %v, want %v", got, PaletteOf(red))
	}
	saved := <-store.saved
	if saved["/new.jpg"] != 0xffc81e3c || saved["/kept.jpg"] != 0xff00ff00 {
		t.Errorf("saved %x", saved)
	}
}

func TestPalettesWarm(t *testing.T) {
	red := color.RGBA{200, 30, 60, 255}
	posts := make(chan func(), 8)
	loaded := make(chan string, 8)
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{}}
	p := NewPalettes(func(path string, _ int) (image.Image, error) {
		loaded <- path
		return pixels(func(int) color.RGBA { return red }), nil
	}, func(f func()) { posts <- f }, store)

	p.Warm("/warm.jpg")
	select {
	case <-loaded:
	case <-time.After(5 * time.Second):
		t.Fatal("warmed cover never loaded")
	}
	select {
	case f := <-posts:
		f()
	case <-time.After(5 * time.Second):
		t.Fatal("warmed colors never arrived")
	}
	if got := p.Of("/warm.jpg"); got != PaletteOf(red) {
		t.Errorf("warmed cover = %v, want its colors at once", got)
	}
	select {
	case path := <-loaded:
		t.Fatalf("warmed cover loaded again as %q", path)
	default:
	}
}

func TestPalettesFailedWarmIsNotAskedAgain(t *testing.T) {
	posts := make(chan func(), 8)
	var mu sync.Mutex
	loads := 0
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{}}
	p := NewPalettes(func(string, int) (image.Image, error) {
		mu.Lock()
		loads++
		mu.Unlock()
		return nil, errors.New("no colors")
	}, func(f func()) { posts <- f }, store)

	p.Warm("/missing.jpg")
	select {
	case f := <-posts:
		f()
	case <-time.After(5 * time.Second):
		t.Fatal("failed cover never came back")
	}
	p.Warm("/missing.jpg")
	if got := p.Of("/missing.jpg"); got != PlainPalette {
		t.Errorf("failed cover = %v, want plain", got)
	}
	select {
	case <-posts:
		t.Fatal("failed cover asked again")
	case <-time.After(50 * time.Millisecond):
	}
	mu.Lock()
	defer mu.Unlock()
	if loads != 1 {
		t.Errorf("failed cover loaded %d times, want 1", loads)
	}
}

func TestPalettesUrgentLoadsBeforeWarm(t *testing.T) {
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{}}
	p := NewPalettes(func(string, int) (image.Image, error) {
		return nil, errors.New("unused")
	}, func(func()) {}, store)
	// Hold the queue without starting workers.
	p.workers = colorWorkers
	p.Warm("/warm-1.jpg")
	p.Warm("/warm-2.jpg")
	p.Of("/shown.jpg")
	if want := []string{"/warm-1.jpg", "/warm-2.jpg"}; !slices.Equal(p.warm, want) {
		t.Errorf("warm queue = %v, want %v", p.warm, want)
	}
	if want := []string{"/shown.jpg"}; !slices.Equal(p.urgent, want) {
		t.Errorf("urgent queue = %v, want %v", p.urgent, want)
	}
	// A warmed cover that shows moves ahead of the rest of the warm queue.
	p.Of("/warm-1.jpg")
	if want := []string{"/warm-2.jpg"}; !slices.Equal(p.warm, want) {
		t.Errorf("warm queue after showing one = %v, want %v", p.warm, want)
	}
	if want := []string{"/shown.jpg", "/warm-1.jpg"}; !slices.Equal(p.urgent, want) {
		t.Errorf("urgent queue after showing one = %v, want %v", p.urgent, want)
	}
}

func TestPalettesWarmAskedAgainMovesToFront(t *testing.T) {
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{}}
	p := NewPalettes(func(string, int) (image.Image, error) {
		return nil, errors.New("unused")
	}, func(func()) {}, store)
	// Hold the queue without starting workers.
	p.workers = colorWorkers
	p.Warm("/a.jpg")
	p.Warm("/b.jpg")
	p.Warm("/c.jpg")
	// The shelf asks the farthest records first, so asking one again as the
	// view moves closer gives it the place of the next one to load.
	p.Warm("/a.jpg")
	if want := []string{"/b.jpg", "/c.jpg", "/a.jpg"}; !slices.Equal(p.warm, want) {
		t.Errorf("warm queue = %v, want %v", p.warm, want)
	}
}

func TestPalettesLoadsUrgentBeforeWarm(t *testing.T) {
	red := color.RGBA{200, 30, 60, 255}
	started := make(chan string, 8)
	release := make(chan struct{})
	posts := make(chan func(), 32)
	store := &memoryStore{saved: make(chan map[string]uint32, 1), start: map[string]uint32{}}
	p := NewPalettes(func(path string, _ int) (image.Image, error) {
		started <- path
		<-release
		return pixels(func(int) color.RGBA { return red }), nil
	}, func(f func()) { posts <- f }, store)
	p.mu.Lock()
	p.workers = colorWorkers - 1
	p.mu.Unlock()

	// Start one load and hold it there, so the requests made meanwhile wait
	// in the queues for the same worker.
	p.Warm("/warm-1.jpg")
	expectLoad := func(want string) {
		t.Helper()
		select {
		case got := <-started:
			if got != want {
				t.Fatalf("loaded %q, want %q", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("no load for %q", want)
		}
	}
	expectLoad("/warm-1.jpg")
	p.Warm("/warm-2.jpg")
	p.Warm("/warm-3.jpg")
	p.Of("/shown.jpg")
	close(release)
	expectLoad("/shown.jpg")
	expectLoad("/warm-3.jpg")
	expectLoad("/warm-2.jpg")
}

func TestPaletteOf(t *testing.T) {
	light := PaletteOf(color.RGBA{250, 230, 120, 255})
	if !light.DarkText() {
		t.Errorf("a light card %v has white text", light.Card)
	}
	gray := PaletteOf(color.RGBA{128, 128, 128, 255})
	if gray.Card.R != gray.Card.G || gray.Deep != (color.RGBA{51, 51, 51, 255}) {
		t.Errorf("a gray cover got a hue: %+v", gray)
	}
}
