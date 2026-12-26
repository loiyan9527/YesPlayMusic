package pages

import (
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
