package pages

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/qier222/YesPlayMusic/mygo/internal/app/navigation"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/playback"
	"github.com/qier222/YesPlayMusic/mygo/internal/app/settings"
	"github.com/qier222/YesPlayMusic/mygo/internal/model"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/l10n"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/theme"
	"github.com/qier222/YesPlayMusic/mygo/internal/ui/widget"
)

// shelfEntry is one record on the shelf, whatever kind of music it stands for:
// a song, an album or a playlist.
type shelfEntry struct {
	ID       string
	Title    string
	Subtitle string
	Note     string // year, duration or song count, shown beside the subtitle
	Cover    string
	Rating   model.ContentRating
	Year     int
	Play     func() // what the card's play button does
	Open     func() // what clicking the card does
	Menu     func() menu
}

// Every record has the same width, so the covers on their spines are the same
// size and the shelf stays even.
func spineOfEntry(e shelfEntry) float32 { return shelfSpineWidth }

func (l *Library) playList(s playback.Songs)    { l.Playback.PlayInOrder(s) }
func (l *Library) shuffleList(s playback.Songs) { l.Playback.PlayShuffled(s) }

func (l *Library) displayMode() settings.LibraryDisplayMode {
	if l.Settings == nil {
		return settings.LibraryAlbumDisplay
	}
	return l.Settings.LibraryDisplay()
}

// displayModePeek reads the display without subscribing to it, for a handler.
func (l *Library) displayModePeek() settings.LibraryDisplayMode {
	if l.Settings == nil {
		return settings.LibraryAlbumDisplay
	}
	return l.Settings.LibraryDisplayPeek()
}

// collectionBar is the shared row over a shelf: 播放 and 随机播放 play the
// whole collection, 定位当前歌曲 jumps to what is playing.
func (l *Library) collectionBar(play, shuffle func(), locate *locator, summary func() string) {
	ui.Row().Style(s.Height(48), s.NoShrink(true), s.Padding(8, 40, 0), s.Align(s.Center), s.Justify(s.SpaceBetween)).
		Children(func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				widget.PlayPill(play)
				widget.SoftPill("shuffle", l10n.ActionShuffle(), shuffle)
			})
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				locate.button()
				if summary != nil {
					ui.Text(summary).Style(theme.Text(13, 600, theme.Body), s.TextColor(theme.Faint))
				}
			})
		})
}

// locator is a way to jump to the playing song in a view: whether it can be
// found there now, and the jump itself.
type locator struct {
	can  func() bool
	go_  func()
	jump func()
}

func (lo *locator) button() {
	if lo == nil {
		return
	}
	widget.IconButtonUnless(func() bool { return lo.can == nil || !lo.can() }, 0.4, "locate", l10n.ActionLocateCurrent(), 28, func() {
		if lo.jump != nil {
			lo.jump()
			return
		}
		if lo.go_ != nil {
			lo.go_()
		}
	})
}

// albumTracksFrom is the songs of an album in playing order: those it carries,
// or, for an album of a plugin that lists none, the library's songs of it.
func albumTracksFrom(a *model.Album, tracks []*model.Track) []*model.Track {
	if len(a.Tracks) > 0 {
		return a.Tracks
	}
	if a.ID == "" {
		return nil
	}
	var out []*model.Track
	for _, t := range tracks {
		if t != nil && t.Album.ID == a.ID {
			out = append(out, t)
		}
	}
	slices.SortStableFunc(out, func(x, y *model.Track) int {
		return cmp.Or(cmp.Compare(x.Disc, y.Disc), cmp.Compare(x.Number, y.Number), strings.Compare(x.ID, y.ID))
	})
	return out
}

func (l *Library) albumTracksOf(a *model.Album) []*model.Track {
	if len(a.Tracks) > 0 {
		return a.Tracks
	}
	return albumTracksFrom(a, l.myTracks())
}

// albumCollection is every song of the albums, in their order, played one
// after the other by the toolbar's 播放 and 随机播放.
func albumCollection(albums []*model.Album, tracksOf func(*model.Album) []*model.Track) playback.Songs {
	songs := playback.Songs{Origin: model.Origin{Kind: model.FromLibrary, Name: l10n.TabAlbums()}}
	for _, a := range albums {
		songs.Tracks = append(songs.Tracks, tracksOf(a)...)
	}
	return songs
}

func (l *Library) albumCollection() playback.Songs {
	albums := orderShelf(l.myAlbums(), l.shelfSort.Peek() == 0)
	return albumCollection(albums, l.albumTracksOf)
}

// albumShelfEntry turns an album into a generic shelf record. Its play button
// plays only that album; the toolbar plays all of them.
func (l *Library) albumShelfEntry(a *model.Album) shelfEntry {
	return shelfEntry{
		ID: a.ID, Title: a.Name, Subtitle: a.Artist, Cover: a.Cover, Rating: a.ContentRating,
		Year: a.Year,
		Play: func() { l.playAlbum(a, false) },
		Open: func() { l.open(navigation.Route{Page: navigation.Album, ID: a.ID, Source: a.Source}) },
		Menu: func() menu { return l.albumMenu(a) },
	}
}

func (l *Library) albumShelfEntries() []shelfEntry {
	albums := orderShelf(l.myAlbums(), l.shelfSort.Get() == 0)
	out := make([]shelfEntry, 0, len(albums))
	for _, a := range albums {
		out = append(out, l.albumShelfEntry(a))
	}
	return out
}

// songShelfEntry turns a track into a generic shelf record. Clicking it plays
// that song from the same song list.
func (l *Library) songShelfEntry(songs playback.Songs, index int, t *model.Track) shelfEntry {
	title := t.Title
	if title == "" {
		title = t.ID
	}
	note := ""
	if t.Duration > 0 {
		note = l10n.Clock(t.Duration)
	}
	play := func() { l.Playback.Play(songs, index) }
	return shelfEntry{
		ID: t.Key(), Title: title, Subtitle: t.ArtistNames(), Note: note, Cover: t.Cover, Rating: t.ContentRating,
		Year: t.Year,
		Play: play, Open: play,
		Menu: func() menu { return l.trackMenu(t) },
	}
}

func (l *Library) songShelfEntries(songs playback.Songs, tracks []*model.Track) []shelfEntry {
	out := make([]shelfEntry, 0, len(tracks))
	for i, t := range tracks {
		out = append(out, l.songShelfEntry(songs, i, t))
	}
	return out
}

// playlistShelfEntry turns a playlist into a generic shelf record. Its play
// button plays only that playlist; the toolbar plays all of them.
func (l *Library) playlistShelfEntry(pl model.Playlist) shelfEntry {
	return shelfEntry{
		ID: pl.ID, Title: pl.Name, Subtitle: playlistMeta(pl), Cover: pl.Cover,
		Play: func() { l.playPlaylist(pl.Source, pl.ID, false) },
		Open: func() { l.open(navigation.Route{Page: navigation.Playlist, ID: pl.ID, Source: pl.Source}) },
		Menu: func() menu { return l.remotePlaylistMenu(pl, playlistMeta(pl)) },
	}
}

func (l *Library) playlistShelfEntries(shown []model.Playlist) []shelfEntry {
	out := make([]shelfEntry, 0, len(shown))
	for _, pl := range shown {
		out = append(out, l.playlistShelfEntry(pl))
	}
	return out
}

// playAlbumList plays every song of the albums tab, or the same shuffled:
// when one album ends, the next begins.
func (l *Library) playAlbumList(shuffled bool) {
	songs := l.albumCollection()
	if len(songs.Tracks) == 0 {
		if albums := l.myAlbums(); len(albums) > 0 {
			l.playAlbum(albums[0], shuffled)
		}
		return
	}
	if shuffled {
		l.Playback.PlayShuffled(songs)
		return
	}
	l.Playback.PlayInOrder(songs)
}

// playAllPlaylists gathers the songs of every playlist in order, so playing
// one goes on to the next, and plays or shuffles them all.
func (l *Library) playAllPlaylists(shuffled bool) {
	list := l.sortedPlaylistEntries()
	if len(list) == 0 {
		return
	}
	stays := l.Playback.Staying()
	songs := playback.Songs{Origin: model.Origin{Kind: model.FromLibrary, Name: l10n.TabPlaylists()}}
	var gather func(i int)
	gather = func(i int) {
		if i >= len(list) {
			if stays() && len(songs.Tracks) > 0 {
				if shuffled {
					l.Playback.PlayShuffled(songs)
				} else {
					l.Playback.PlayInOrder(songs)
				}
			}
			return
		}
		pl := list[i]
		l.Playlists.Fetch(pl.Source, pl.ID, func(d *model.PlaylistDetail, err error) {
			if !stays() {
				return
			}
			if err == nil && d != nil {
				for _, r := range d.Rows {
					if r.Track != nil && !r.Track.Unavailable {
						songs.Tracks = append(songs.Tracks, r.Track)
					}
				}
			}
			gather(i + 1)
		})
	}
	gather(0)
}

func (l *Library) displaySongs(source string, mode settings.LibraryDisplayMode) {
	if mode == settings.LibraryListDisplay {
		l.songs(source)
		return
	}
	l.songsShelf(source)
}

func (l *Library) songsShelf(source string) {
	timeline := ui.NewMemoFunc(func() *songTimeline {
		return newSongTimeline(l.myTracks(), l.songOrder.Get())
	}, nil)
	entries := func() []shelfEntry {
		return l.songShelfEntries(l.listed(timeline), timeline.Get().tracks)
	}
	sh := l.newShelf(navigation.Songs, entries, func() bool { return true })
	l.collectionBar(
		func() { l.playList(l.listed(timeline)) },
		func() { l.shuffleList(l.listed(timeline)) },
		l.shelfLocator(sh, func(e shelfEntry) bool {
			cur := l.Playback.Current().Peek()
			return cur != nil && e.ID == cur.Key()
		}),
		func() string { return l10n.LongDuration(timeline.Get().duration) },
	)
	sh.view()
}

func (l *Library) albumsShelf() {
	byTitle := func() bool { return l.shelfSort.Get() == 0 }
	sh := l.newShelf(navigation.Albums, l.albumShelfEntries, byTitle)
	l.collectionBar(
		func() { l.playAlbumList(false) },
		func() { l.playAlbumList(true) },
		l.shelfLocator(sh, func(e shelfEntry) bool {
			return albumPlaying(l.Playback.Current().Peek(), e.ID)
		}),
		func() string { return l10n.TrackCountShort(len(l.myAlbums())) },
	)
	sh.view()
}

// albumPlaying reports whether the song playing is one of the album.
func albumPlaying(cur *model.Track, albumID string) bool {
	return cur != nil && albumID != "" && cur.Album.ID == albumID
}

func (l *Library) playlistsShelf(source string) {
	shown := func() []model.Playlist { return l.sortedPlaylistEntries() }
	entries := func() []shelfEntry { return l.playlistShelfEntries(shown()) }
	sh := l.newShelf(navigation.Playlists, entries, func() bool { return true })
	l.collectionBar(
		func() { l.playAllPlaylists(false) },
		func() { l.playAllPlaylists(true) },
		l.shelfLocator(sh, func(e shelfEntry) bool {
			return playlistPlaying(l.Playback.Origin().Peek(), e.ID)
		}),
		func() string { return l10n.TrackCountShort(len(shown())) },
	)
	sh.view()
}

func playlistPlaying(o model.Origin, playlistID string) bool {
	return o.Kind == model.FromPlaylist && o.ID == playlistID
}

// shelfLocator locates on a shelf: slides it to the matching record.
func (l *Library) shelfLocator(sh *shelf, match func(shelfEntry) bool) *locator {
	find := func() int {
		g := sh.geometry.Peek()
		for i, e := range g.entries {
			if match(e) {
				return i
			}
		}
		return -1
	}
	return &locator{
		can: func() bool {
			_ = l.Playback.Current().Get()
			_ = l.Playback.Origin().Get()
			return find() >= 0
		},
		go_: func() {
			if i := find(); i >= 0 {
				sh.goTo(i)
			}
		},
	}
}

// sortedPlaylistEntries is the playlists of one of the playlist tabs, in the
// order they show.
func (l *Library) sortedPlaylistEntries() []model.Playlist {
	tab := l.playlistTab.Get()
	var out []model.Playlist
	for _, pl := range l.Playlists.List().Get() {
		if tab == 0 || (tab == 1) == pl.Mine {
			out = append(out, pl)
		}
	}
	return out
}

func shelfYearNote(year int) string {
	if year <= 0 {
		return ""
	}
	return strconv.Itoa(year)
}
