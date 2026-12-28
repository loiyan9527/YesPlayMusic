package settings

import "github.com/qier222/YesPlayMusic/mygo/internal/platform"

// Desktop lyric font size limits and the default, in DIPs.
const (
	DesktopLyricFontDefault = 30
	DesktopLyricFontMin     = 18
	DesktopLyricFontMax     = 56
)

// clampDesktopLyricFont keeps a chosen size within what fits the overlay.
func clampDesktopLyricFont(size int) int {
	if size == 0 {
		size = DesktopLyricFontDefault
	}
	return min(max(size, DesktopLyricFontMin), DesktopLyricFontMax)
}

// DesktopLyricFontSize is the main line's font size of the desktop lyrics overlay.
func (s *Settings) DesktopLyricFontSize() int {
	return clampDesktopLyricFont(s.read(func(p *platform.Prefs) any { return p.DesktopLyricFontSize }).(int))
}

// SetDesktopLyricFontSize remembers the main line's font size.
func (s *Settings) SetDesktopLyricFontSize(size int) {
	size = clampDesktopLyricFont(size)
	s.change(func(p *platform.Prefs) { p.DesktopLyricFontSize = size })
}

// DesktopLyricLocked tells whether the desktop lyrics overlay is pinned and
// lets clicks pass through.
func (s *Settings) DesktopLyricLocked() bool {
	return s.read(func(p *platform.Prefs) any { return p.DesktopLyricLocked }).(bool)
}

// SetDesktopLyricLocked remembers whether the desktop lyrics overlay is locked.
func (s *Settings) SetDesktopLyricLocked(on bool) {
	s.change(func(p *platform.Prefs) { p.DesktopLyricLocked = on })
}

// DesktopLyricBackground is the color behind the desktop lyrics text, as
// "#rrggbb" or "#rrggbbaa"; empty means transparent.
func (s *Settings) DesktopLyricBackground() string {
	return s.read(func(p *platform.Prefs) any { return p.DesktopLyricBackground }).(string)
}

// SetDesktopLyricBackground remembers the desktop lyrics background color.
func (s *Settings) SetDesktopLyricBackground(color string) {
	s.change(func(p *platform.Prefs) { p.DesktopLyricBackground = color })
}
