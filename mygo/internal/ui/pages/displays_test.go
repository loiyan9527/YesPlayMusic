package pages

import (
	"testing"

	"github.com/qier222/YesPlayMusic/mygo/internal/model"
)

// The toolbar's 播放 queues every song of the albums in shelf order, so one
// album goes on to the next; a card's own play button plays only that album.
func TestTheAlbumCollectionFollowsShelfOrder(t *testing.T) {
	a := &model.Album{ID: "a", Tracks: []*model.Track{{ID: "a1"}, {ID: "a2"}}}
	b := &model.Album{ID: "b", Tracks: []*model.Track{{ID: "b1"}}}
	c := &model.Album{ID: "c"}
	songs := albumCollection([]*model.Album{a, b, c}, func(x *model.Album) []*model.Track { return x.Tracks })
	var got []string
	for _, tr := range songs.Tracks {
		got = append(got, tr.ID)
	}
	if len(got) != 3 || got[0] != "a1" || got[1] != "a2" || got[2] != "b1" {
		t.Fatalf("queue %v, want [a1 a2 b1]", got)
	}
	if songs.Origin.Kind != model.FromLibrary {
		t.Fatalf("origin %+v", songs.Origin)
	}
}

// An album of a plugin lists no songs of its own: those come from the
// library, by album, in playing order.
func TestAnAlbumOfAPluginTakesItsSongsFromTheLibrary(t *testing.T) {
	a := &model.Album{ID: "al", Source: "p"}
	library := []*model.Track{
		{ID: "x", Album: model.AlbumRef{ID: "other"}, Number: 1},
		{ID: "c", Album: model.AlbumRef{ID: "al"}, Number: 2},
		{ID: "b", Album: model.AlbumRef{ID: "al"}, Number: 1},
		{ID: "a", Album: model.AlbumRef{ID: "al"}, Number: 1, Disc: 0},
	}
	got := albumTracksFrom(a, library)
	var ids []string
	for _, tr := range got {
		ids = append(ids, tr.ID)
	}
	if len(ids) != 3 || ids[0] != "b" && ids[0] != "a" || ids[1] != "a" && ids[1] != "b" || ids[2] != "c" {
		t.Fatalf("songs %v, want the album's three, by number then ID", ids)
	}
	// An album that carries its own songs keeps them as they are.
	own := &model.Album{ID: "al", Tracks: []*model.Track{{ID: "z"}}}
	if got := albumTracksFrom(own, library); len(got) != 1 || got[0].ID != "z" {
		t.Fatalf("songs %v, want z", got)
	}
}

func TestAnAlbumsSongsAreOrdered(t *testing.T) {
	tracks := []*model.Track{{Title: "beta"}, {Title: "Alpha"}, {Title: "gamma"}}
	ids := func(list []*model.Track) []string {
		out := make([]string, len(list))
		for i, tr := range list {
			out[i] = tr.Title
		}
		return out
	}
	if got := ids(orderAlbumTracks(tracks, false)); got[0] != "Alpha" || got[1] != "beta" || got[2] != "gamma" {
		t.Fatalf("by title %v", got)
	}
	if got := ids(orderAlbumTracks(tracks, true)); got[0] != "gamma" || got[1] != "beta" || got[2] != "Alpha" {
		t.Fatalf("by title turned round %v", got)
	}
	if tracks[0].Title != "beta" {
		t.Fatal("the album's own order changed")
	}
}

func TestAlbumAndPlaylistPlaying(t *testing.T) {
	cur := &model.Track{Album: model.AlbumRef{ID: "a"}}
	if !albumPlaying(cur, "a") || albumPlaying(cur, "b") || albumPlaying(nil, "a") {
		t.Error("albumPlaying")
	}
	if !playlistPlaying(model.Origin{Kind: model.FromPlaylist, ID: "p"}, "p") ||
		playlistPlaying(model.Origin{Kind: model.FromAlbum, ID: "p"}, "p") {
		t.Error("playlistPlaying")
	}
}
