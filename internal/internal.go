package internal

import (
	"encoding/json"
	"fmt"
	"time"
)

// TODO: плейлист
// TODO: видео
// TODO: пользователь
// TODO: подкаст
// TODO: эпизод подкаста

type ArtistID string // can be either int or string

func (id *ArtistID) UnmarshalJSON(b []byte) error {
	var i int
	if err := json.Unmarshal(b, &i); err != nil {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*id = ArtistID(s)
		return nil
	}
	*id = ArtistID(fmt.Sprint(i))
	return nil
}

type TrackID uint64
type AlbumID uint64

type Artist struct {
	ID     ArtistID
	Name   string
	Albums []AlbumID
}

type Track struct {
	ID      TrackID
	Name    string
	Length  time.Duration
	Artists []ArtistID
	Albums  []AlbumID
}

type Album struct {
	ID      AlbumID
	Name    string
	Tracks  []TrackID
	Artists []ArtistID
}

type Objects struct {
	Artists []Artist
	Tracks  []Track
	Albums  []Album
}

type Entity struct {
	Type   string `json:"$type"`
	Entity any
}

func (e *Entity) UnmarshalJSON(b []byte) error {
	var tmp struct {
		Type string `json:"$type"`
	}
	if err := json.Unmarshal(b, &tmp); err != nil {
		return err
	}
	var x any
	switch tmp.Type {
	case "track":
		var t Track
		if err := json.Unmarshal(b, &t); err != nil {
			return err
		}
		x = t
	case "album":
		var a Album
		if err := json.Unmarshal(b, &a); err != nil {
			return err
		}
		x = a
	case "artist":
		var a Artist
		if err := json.Unmarshal(b, &a); err != nil {
			return err
		}
		x = a
	default:
		return fmt.Errorf("unknown type: %q", tmp.Type)
	}
	e.Type = tmp.Type
	e.Entity = x
	return nil
}

func (e Entity) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(e.Entity)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	m["$type"] = e.Type
	return json.Marshal(m)
}
