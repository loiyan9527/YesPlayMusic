package widget

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
)

// PlayMode is the one of the three playback modes a player shows.
type PlayMode int

const (
	PlayModeList PlayMode = iota
	PlayModeOne
	PlayModeShuffle
)

// Label names the mode as the interface shows it.
func (m PlayMode) Label() string {
	switch m {
	case PlayModeOne:
		return l10n.MiniRepeatOne()
	case PlayModeShuffle:
		return l10n.ActionShuffle()
	default:
		return l10n.MiniRepeatOn()
	}
}

// Icon is the icon of the mode.
func (m PlayMode) Icon() string {
	switch m {
	case PlayModeOne:
		return "repeat-one"
	case PlayModeShuffle:
		return "shuffle"
	default:
		return "repeat"
	}
}

// PlayModeOf reads the mode from the playback state. Repeat-off is shown as
// the default list loop, since the three-way control no longer exposes it.
func PlayModeOf(pb *playback.Playback) PlayMode {
	if pb.Shuffle().Get() {
		return PlayModeShuffle
	}
	if pb.Repeat().Get() == playback.RepeatOne {
		return PlayModeOne
	}
	return PlayModeList
}

func playModePeek(pb *playback.Playback) PlayMode {
	if pb.Shuffle().Peek() {
		return PlayModeShuffle
	}
	if pb.Repeat().Peek() == playback.RepeatOne {
		return PlayModeOne
	}
	return PlayModeList
}

// SetPlayMode puts playback into one of the three modes.
func SetPlayMode(pb *playback.Playback, m PlayMode) {
	switch m {
	case PlayModeOne:
		pb.SetShuffle(false)
		pb.SetRepeat(playback.RepeatOne)
	case PlayModeShuffle:
		pb.SetShuffle(true)
		pb.SetRepeat(playback.RepeatAll)
	default:
		pb.SetShuffle(false)
		pb.SetRepeat(playback.RepeatAll)
	}
}

// CyclePlayMode goes list loop -> one song -> shuffle -> list loop.
func CyclePlayMode(pb *playback.Playback) {
	next := map[PlayMode]PlayMode{PlayModeList: PlayModeOne, PlayModeOne: PlayModeShuffle, PlayModeShuffle: PlayModeList}
	SetPlayMode(pb, next[playModePeek(pb)])
}

// PlayModeState is the segment button for the current mode.
func PlayModeState(pb *playback.Playback, on, off s.Color) SegmentState {
	m := PlayModeOf(pb)
	return SegmentState{Icon: m.Icon(), Label: m.Label(), Color: on, On: true}
}

// PlayModeSegment is one button that opens a menu with the three modes.
func PlayModeSegment(look SegmentLook, iconSize float32, pb *playback.Playback, on, off s.Color) ui.Element {
	open := ui.NewSignal(false)
	seg := Segment(look, iconSize, nil, func() SegmentState { return PlayModeState(pb, on, off) })
	menu := seg.MenuBase(open)
	menu.Popup(func(panel ui.Element) {
		MenuPanel(panel, s.Of(), func() {
			item := func(m PlayMode) {
				MenuItem(menu.Item(), MenuRow{Label: m.Label(), Checked: PlayModeOf(pb) == m}).OnClick(func() {
					SetPlayMode(pb, m)
					open.Set(false)
				})
			}
			item(PlayModeList)
			item(PlayModeOne)
			item(PlayModeShuffle)
		})
	}, ui.Placement{Side: ui.SideTop, Align: s.End, Offset: 8, EdgeMargin: 8})
	return seg
}
