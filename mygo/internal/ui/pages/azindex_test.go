package pages

import "testing"

// The whole A-Z index always shows, with empty letters dimmed and sent to the
// nearest letter that has records.
func TestTheAZIndexHasEveryLetterAndSkipsEmptyOnes(t *testing.T) {
	titles := []string{"Alpha", "Charlie", "Zebra"}
	places := azPlaces(titles, func(i int) float32 { return float32(i) * 10 })
	if len(places) != len(azLetters) || len(places) != 27 {
		t.Fatalf("%d slots, want 27", len(places))
	}
	check := func(letter string, on bool, want float32) {
		t.Helper()
		slot := azSlot(letter)
		p := places[slot]
		if p.letter != letter || p.on != on || p.y != want {
			t.Errorf("%s: %+v, want on=%v y=%v", letter, p, on, want)
		}
	}
	check("#", false, 0)
	check("A", true, 0)
	check("B", false, 10) // nearest with rows: A is 1 away, C is 1 away -> next wins
	check("C", true, 10)
	check("D", false, 10)
	check("Y", false, 20)
	check("Z", true, 20)
}

// The same from the section starts of a list.
func TestTheAZIndexFromMarks(t *testing.T) {
	marks := []markStart{
		{section: section{mark: "B"}, row: 0, y: 28},
		{section: section{mark: "D"}, row: 3, y: 184},
	}
	places := azPlacesFromMarks(marks)
	if len(places) != 27 {
		t.Fatalf("%d slots, want 27", len(places))
	}
	if p, on := azSkip(places, azSlot("A")); on || p.y != 28 {
		t.Errorf("A: %+v on=%v, want y=28", p, on)
	}
	if p, on := azSkip(places, azSlot("C")); on || p.y != 184 {
		t.Errorf("C: %+v on=%v, want y=184", p, on)
	}
	if p, on := azSkip(places, azSlot("D")); !on || p.y != 184 {
		t.Errorf("D: %+v on=%v, want y=184", p, on)
	}
}
