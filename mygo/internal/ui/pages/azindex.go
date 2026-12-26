package pages

import (
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// azHash holds names that begin with no letter; the rest go from A to Z.
const azHash = "#"

var azLetters = func() []string {
	out := []string{azHash}
	for c := 'A'; c <= 'Z'; c++ {
		out = append(out, string(c))
	}
	return out
}()

// azPlace is one slot of the full A-Z index. When a letter has no rows, on is
// false and row/y name the nearest letter that does, which is where pressing
// that slot goes.
type azPlace struct {
	letter string
	on     bool
	row    int
	y      float32
}

func azSlot(initial string) int {
	for i, l := range azLetters {
		if l == initial {
			return i
		}
	}
	return 0
}

func azPlaces(letters []string, yOf func(int) float32) []azPlace {
	found := make(map[string]int, len(azLetters))
	for i, s := range letters {
		initial := model.SortInitial(s)
		if _, ok := found[initial]; !ok {
			found[initial] = i
		}
	}
	out := make([]azPlace, len(azLetters))
	for slot, l := range azLetters {
		out[slot] = azPlace{letter: l}
	}
	for slot, l := range azLetters {
		if i, ok := found[l]; ok {
			out[slot] = azPlace{letter: l, on: true, row: i, y: yOf(i)}
		}
	}
	fillAZSkips(out)
	return out
}

// azPlacesFromMarks builds the full index from the starts of the sections of a
// list, which already know where each letter begins.
func azPlacesFromMarks(marks []markStart) []azPlace {
	out := make([]azPlace, len(azLetters))
	for i, l := range azLetters {
		out[i] = azPlace{letter: l}
	}
	for _, m := range marks {
		slot := azSlot(m.section.mark)
		if slot >= 0 && !out[slot].on {
			out[slot] = azPlace{letter: m.section.mark, on: true, row: m.row, y: m.y}
		}
	}
	fillAZSkips(out)
	return out
}

// fillAZSkips sends every empty letter to the nearest one that has rows,
// preferring the next letter when two are equally near.
func fillAZSkips(places []azPlace) {
	for slot := range places {
		if places[slot].on {
			continue
		}
		before, after := -1, -1
		for s := slot - 1; s >= 0; s-- {
			if places[s].on {
				before = s
				break
			}
		}
		for s := slot + 1; s < len(places); s++ {
			if places[s].on {
				after = s
				break
			}
		}
		near := after
		if near < 0 || (before >= 0 && slot-before < near-slot) {
			near = before
		}
		if near >= 0 {
			places[slot].row, places[slot].y = places[near].row, places[near].y
		}
	}
}

// azSkip is where pressing slot goes, and whether that slot has rows of its own.
func azSkip(places []azPlace, slot int) (azPlace, bool) {
	if len(places) == 0 {
		return azPlace{}, false
	}
	slot = min(max(slot, 0), len(places)-1)
	return places[slot], places[slot].on
}
