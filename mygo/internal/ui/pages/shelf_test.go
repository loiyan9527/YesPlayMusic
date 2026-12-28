package pages

import (
	"slices"
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// Every record on the shelf has the same width, whatever it stands for, so
// the covers on their spines all have the same size.
func TestRecordsHaveTheSameWidth(t *testing.T) {
	for _, e := range []shelfEntry{
		{ID: "album-1", Title: "Album", Year: 2026},
		{ID: "晚风", Title: "晚风"},
		{ID: "song-1", Title: "Song"},
		{ID: "playlist-1", Title: "Playlist"},
	} {
		if got := spineOfEntry(e); got != shelfSpineWidth {
			t.Errorf("%q is %v wide, want %v", e.ID, got, shelfSpineWidth)
		}
	}
}

// The shelf's A-Z ruler shows every letter, dimming those with no records and
// sending a press there to the nearest one that has some.
func TestTheShelfRulerShowsEveryLetter(t *testing.T) {
	entries := []shelfEntry{{Title: "Alpha"}, {Title: "Charlie"}, {Title: "Zebra"}}
	marks := shelfMarks(entries, true)
	if len(marks) != len(azLetters) {
		t.Fatalf("%d marks, want %d", len(marks), len(azLetters))
	}
	for slot, m := range marks {
		if m.text != azLetters[slot] {
			t.Errorf("slot %d is %q, want %q", slot, m.text, azLetters[slot])
		}
	}
	if marks[azSlot("A")].disabled || marks[azSlot("A")].target != 0 {
		t.Errorf("A: %+v", marks[azSlot("A")])
	}
	if marks[azSlot("C")].disabled || marks[azSlot("C")].target != 1 {
		t.Errorf("C: %+v", marks[azSlot("C")])
	}
	if b := marks[azSlot("B")]; !b.disabled || b.target != 1 {
		t.Errorf("B should be dimmed and skip to C: %+v", b)
	}
	if z := marks[azSlot("Z")]; z.disabled || z.target != 2 {
		t.Errorf("Z: %+v", z)
	}
}

// The shelf takes the colors of records around its view ahead of time, the
// nearest last so the palette workers load them first, and more on the side
// it is moving toward.
func TestShelfWarmOrder(t *testing.T) {
	const n = 100
	order := shelfWarmOrder(40, 44, n, 0)
	if slices.ContainsFunc(order, func(i int) bool { return i >= 40 && i < 44 }) {
		t.Errorf("records in view were warmed: %v", order)
	}
	for i := 40 - shelfWarmStill; i < 40; i++ {
		if !slices.Contains(order, i) {
			t.Errorf("record %d before view not warmed: %v", i, order)
		}
	}
	for i := 44; i < 44+shelfWarmStill; i++ {
		if !slices.Contains(order, i) {
			t.Errorf("record %d after view not warmed: %v", i, order)
		}
	}
	if got := order[len(order)-1]; got != 44 {
		t.Errorf("last asked is %d, want the record after the view", got)
	}

	right := shelfWarmOrder(40, 44, n, 1)
	before, after := 40-shelfWarmBehind, 44+shelfWarmAhead
	if len(right) != shelfWarmBehind+shelfWarmAhead {
		t.Errorf("moving right warms %d records, want %d", len(right), shelfWarmBehind+shelfWarmAhead)
	}
	if !slices.Contains(right, before) || slices.Contains(right, before-1) {
		t.Errorf("moving right before side = %v, want %d..39", right, before)
	}
	if !slices.Contains(right, after-1) || slices.Contains(right, after) {
		t.Errorf("moving right after side = %v, want 44..%d", right, after-1)
	}

	left := shelfWarmOrder(40, 44, n, -1)
	if len(left) != shelfWarmAhead+shelfWarmBehind {
		t.Errorf("moving left warms %d records, want %d", len(left), shelfWarmAhead+shelfWarmBehind)
	}
	if got := left[len(left)-1]; got != 39 {
		t.Errorf("moving left last asked is %d, want the record before the view", got)
	}
	if !slices.Contains(left, 40-shelfWarmAhead) || slices.Contains(left, 40-shelfWarmAhead-1) {
		t.Errorf("moving left before side = %v, want %d..39", left, 40-shelfWarmAhead)
	}
	if !slices.Contains(left, 44+shelfWarmBehind-1) || slices.Contains(left, 44+shelfWarmBehind) {
		t.Errorf("moving left after side = %v, want 44..%d", left, 44+shelfWarmBehind-1)
	}

	for _, i := range shelfWarmOrder(0, 3, 5, 1) {
		if i < 3 || i >= 5 {
			t.Errorf("warm at start includes %d: %v", i, shelfWarmOrder(0, 3, 5, 1))
		}
	}
	if got := shelfWarmOrder(2, 5, 5, 0); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("warm at end = %v, want [0 1]", got)
	}
	if got := shelfWarmOrder(0, 0, 0, 0); got != nil {
		t.Errorf("warm of empty shelf = %v", got)
	}
}

func TestOrderShelf(t *testing.T) {
	albums := []*model.Album{
		{ID: "b", Name: "B", Year: 2020},
		{ID: "a", Name: "A", Year: 2024},
		{ID: "c", Name: "C"},
	}
	byTitle := orderShelf(albums, true)
	if byTitle[0].ID != "a" || byTitle[1].ID != "b" || byTitle[2].ID != "c" {
		t.Errorf("by title: %v %v %v", byTitle[0].ID, byTitle[1].ID, byTitle[2].ID)
	}
	byYear := orderShelf(albums, false)
	if byYear[0].ID != "a" || byYear[1].ID != "b" || byYear[2].ID != "c" {
		t.Errorf("by year: %v %v %v", byYear[0].ID, byYear[1].ID, byYear[2].ID)
	}
}
