package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	ym "github.com/rprtr258/ym/internal"
)

const _addr = "https://api.music.yandex.net"
const _proxyAddr = "socks5://185.149.240.155:1080"

var _proxyURL = func() url.URL {
	proxyUrl, err := url.Parse(_proxyAddr)
	if err != nil {
		panic(err)
	}
	return *proxyUrl
}()

var _client = &http.Client{
	Transport: &http.Transport{
		Proxy: http.ProxyURL(&_proxyURL),
	},
}

type Response[T any] struct {
	InvocationInfo struct {
		ReqID              string `json:"req-id"`
		Hostname           string `json:"hostname"`
		ExecDurationMillis int    `json:"exec-duration-millis"`
	} `json:"invocationInfo"`
	Result T `json:"result"`
}

var _cache = map[string]any{} // TODO: save to filesystem also

func callAPI[T any](ctx context.Context, handler string) (Response[T], error) {
	if v, ok := _cache[handler]; ok {
		return v.(Response[T]), nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, _addr+handler, nil)
	if err != nil {
		return Response[T]{}, err
	}

	resp, err := _client.Do(req)
	if err != nil {
		return Response[T]{}, err
	}
	defer resp.Body.Close()

	var res Response[T]
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return Response[T]{}, err
	}
	_cache[handler] = res
	return res, nil
}

type ArtistsGetAlbum struct {
	Album
	ListeningFinished bool     `json:"listeningFinished"`
	Version           string   `json:"version"`
	Artists           []Artist `json:"artists"`
	Duplicates        []struct {
		Album
		ListeningFinished bool     `json:"listeningFinished"`
		Artists           []Artist `json:"artists"`
	} `json:"duplicates"`
	Type string `json:"type"`
}

type ArtistsGet struct {
	Artist struct {
		Artist
		OgImage string `json:"ogImage"`
		Counts  struct {
			Tracks       int `json:"tracks"`
			DirectAlbums int `json:"directAlbums"`
			AlsoAlbums   int `json:"alsoAlbums"`
			AlsoTracks   int `json:"alsoTracks"`
		} `json:"counts"`
		Ratings struct {
			Week  int `json:"week"`
			Month int `json:"month"`
			Day   int `json:"day"`
		} `json:"ratings"`
		Links []struct {
			Title         string `json:"title"`
			Href          string `json:"href"`
			Type          string `json:"type"`
			SocialNetwork string `json:"socialNetwork"`
		} `json:"links"`
		TicketsAvailable bool     `json:"ticketsAvailable"`
		LikesCount       int      `json:"likesCount"`
		DbAliases        []string `json:"dbAliases"`
		ExtraActions     []any    `json:"extraActions"`
		DerivedColors    struct {
			Average    string `json:"average"`
			WaveText   string `json:"waveText"`
			MiniPlayer string `json:"miniPlayer"`
			Accent     string `json:"accent"`
		} `json:"derivedColors"`
	} `json:"artist"`
	Albums         []ArtistsGetAlbum `json:"albums"`
	AlsoAlbums     []ArtistsGetAlbum `json:"alsoAlbums"` // NOTE: чзх
	LastReleaseIds []int             `json:"lastReleaseIds"`
	PopularTracks  []struct {
		Track
		Albums []struct {
			Album
			ListeningFinished bool     `json:"listeningFinished"`
			Artists           []Artist `json:"artists"`
			Type              string   `json:"type"`
			TrackPosition     struct {
				Volume int `json:"volume"`
				Index  int `json:"index"`
			} `json:"trackPosition"`
		} `json:"albums"`
		Chart struct {
			Position  int    `json:"position"`
			Progress  string `json:"progress"`
			Listeners int    `json:"listeners"`
			Shift     int    `json:"shift"`
		} `json:"chart"`
	} `json:"popularTracks"`
	BandlinkScannerLink struct {
		Title    string `json:"title"`
		Subtitle string `json:"subtitle"`
		URL      string `json:"url"`
		ImgURL   string `json:"imgUrl"`
	} `json:"bandlinkScannerLink"`
	SimilarArtists []struct {
		Artist
		Counts struct {
			Tracks       int `json:"tracks"`
			AlsoTracks   int `json:"alsoTracks"` // NOTE: чзх
			DirectAlbums int `json:"directAlbums"`
			AlsoAlbums   int `json:"alsoAlbums"` // NOTE: чзх 2
		} `json:"counts"`
		TicketsAvailable bool `json:"ticketsAvailable"`
	} `json:"similarArtists"`
	AllCovers []struct {
		Type   string `json:"type"`
		URI    string `json:"uri"`
		Prefix string `json:"prefix"`
	} `json:"allCovers"`
	Concerts []struct {
		ID            string    `json:"id"`
		Images        []string  `json:"images"`
		ImageURL      string    `json:"imageUrl"`
		ConcertTitle  string    `json:"concertTitle"`
		City          string    `json:"city"`
		Place         string    `json:"place"`
		Address       string    `json:"address"`
		Datetime      time.Time `json:"datetime"`
		DataSessionID string    `json:"data-session-id"`
		AfishaURL     string    `json:"afishaUrl"`
		ContentRating string    `json:"contentRating"`
		MinPrice      struct {
			Value          int    `json:"value"`
			Currency       string `json:"currency"`
			CurrencySymbol string `json:"currencySymbol"`
		} `json:"minPrice"`
		Cashback struct {
			Title string `json:"title"`
		} `json:"cashback"`
	} `json:"concerts"`
	Videos []struct {
		Title           string `json:"title"`
		Cover           string `json:"cover"`
		EmbedURL        string `json:"embedUrl"`
		Provider        string `json:"provider"`
		ProviderVideoID string `json:"providerVideoId"`
	} `json:"videos"`
	Clips         []any `json:"clips"`
	Vinyls        []any `json:"vinyls"`
	HasPromotions bool  `json:"hasPromotions"`
	TracksInChart []struct {
		TrackID struct {
			ID string `json:"id"`
		} `json:"trackId"`
		Position  int    `json:"position"`
		Progress  string `json:"progress"`
		Listeners int    `json:"listeners"`
		Shift     int    `json:"shift"`
	} `json:"tracksInChart"`
	LastReleases []struct {
		Album
		ListeningFinished bool     `json:"listeningFinished"`
		Artists           []Artist `json:"artists"`
		Type              string   `json:"type"`
	} `json:"lastReleases"`
	ExtraActions []any `json:"extraActions"`
	CustomWave   struct {
		Title              string `json:"title"`
		AnimationURL       string `json:"animationUrl"`
		Header             string `json:"header"`
		BackgroundImageURL string `json:"backgroundImageUrl"`
	} `json:"customWave"`
}

func handlerArtist(id ym.ArtistID) string {
	return fmt.Sprintf("/artists/%s", id)
}

type Artist struct {
	ID        ym.ArtistID `json:"id"`
	Name      string      `json:"name"`
	Various   bool        `json:"various"`
	Composer  bool        `json:"composer"`
	Available bool        `json:"available"`
	Cover     struct {
		Type   string `json:"type"`
		URI    string `json:"uri"`
		Prefix string `json:"prefix"`
	} `json:"cover"`
	Genres      []string `json:"genres"`
	Disclaimers []string `json:"disclaimers"`
}

type Track struct {
	ID             string `json:"id"`
	RealID         string `json:"realId"`
	Title          string `json:"title"`
	Version        string `json:"version"`
	ContentWarning string `json:"contentWarning"`
	Major          struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"major"`
	Available                      bool     `json:"available"`
	AvailableForPremiumUsers       bool     `json:"availableForPremiumUsers"`
	AvailableFullWithoutPermission bool     `json:"availableFullWithoutPermission"`
	AvailableForOptions            []string `json:"availableForOptions"`
	Disclaimers                    []string `json:"disclaimers"`
	StorageDir                     string   `json:"storageDir"`
	DurationMs                     int      `json:"durationMs"`
	PreviewDurationMs              int      `json:"previewDurationMs"`
	FileSize                       int      `json:"fileSize"`
	R128                           struct {
		I  float64 `json:"i"`
		Tp float64 `json:"tp"`
	} `json:"r128"`
	Fade struct {
		InStart  float64 `json:"inStart"`
		InStop   float64 `json:"inStop"`
		OutStart float64 `json:"outStart"`
		OutStop  float64 `json:"outStop"`
	} `json:"fade"`
	CoverURI      string `json:"coverUri"`
	DerivedColors struct {
		Average    string `json:"average"`
		WaveText   string `json:"waveText"`
		MiniPlayer string `json:"miniPlayer"`
		Accent     string `json:"accent"`
	} `json:"derivedColors"`
	OgImage            string `json:"ogImage"`
	LyricsAvailable    bool   `json:"lyricsAvailable"`
	Type               string `json:"type"`
	RememberPosition   bool   `json:"rememberPosition"`
	BackgroundVideoURI string `json:"backgroundVideoUri"`
	TrackSharingFlag   string `json:"trackSharingFlag"`
	PlayerID           string `json:"playerId"`
	LyricsInfo         struct {
		HasAvailableSyncLyrics bool `json:"hasAvailableSyncLyrics"`
		HasAvailableTextLyrics bool `json:"hasAvailableTextLyrics"`
	} `json:"lyricsInfo"`
	TrackSource           string   `json:"trackSource"`
	SpecialAudioResources []string `json:"specialAudioResources"`
	Artists               []Artist `json:"artists"`
}

type TracksGet []struct {
	Track
	Albums []struct {
		Album
		ListeningFinished bool `json:"listeningFinished"`
		TrackPosition     struct {
			Volume int `json:"volume"`
			Index  int `json:"index"`
		} `json:"trackPosition"`
		Artists []Artist `json:"artists"`
	} `json:"albums"`
}

func handlerTrack(id ym.TrackID) string {
	return fmt.Sprintf("/tracks/%d", id)
}

type AlbumType string

const (
	AlbumTypeSingle      AlbumType = "single"
	AlbumTypeCompilation AlbumType = "podcast"
)

type AlbumMetaType string

const (
	AlbumMetaTypeMusic       AlbumMetaType = "music"
	AlbumMetaTypeSingle      AlbumMetaType = "single"
	AlbumMetaTypeCompilation AlbumMetaType = "compilation"
)

type Album struct {
	ID                       uint64        `json:"id"`
	Title                    string        `json:"title"`
	MetaType                 AlbumMetaType `json:"metaType"`
	ContentWarning           string        `json:"contentWarning"`
	Year                     int           `json:"year"`
	ReleaseDate              time.Time     `json:"releaseDate"`
	CoverURI                 string        `json:"coverUri"`
	Genre                    string        `json:"genre"`
	Available                bool          `json:"available"`
	AvailableForPremiumUsers bool          `json:"availableForPremiumUsers"`
	AvailableForOptions      []string      `json:"availableForOptions"`
	AvailableForMobile       bool          `json:"availableForMobile"`
	AvailablePartially       bool          `json:"availablePartially"`
	Bests                    []uint64      `json:"bests"`
	Disclaimers              []string      `json:"disclaimers"`
	TrackCount               int           `json:"trackCount"`
	LikesCount               int           `json:"likesCount"`
	OgImage                  string        `json:"ogImage"`
	Labels                   []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"labels"`
	Recent        bool `json:"recent"`
	VeryImportant bool `json:"veryImportant"`
}

type AlbumsGet struct {
	Album
	Cover struct {
		URI   string `json:"uri"`
		Color string `json:"color"`
	} `json:"cover"`
	MetaTagID  string   `json:"metaTagId"`
	Artists    []Artist `json:"artists"`
	HasTrailer bool     `json:"hasTrailer"`
	Trailer    struct {
		Available bool `json:"available"`
	} `json:"trailer"`
	DerivedColors struct {
		Average    string `json:"average"`
		WaveText   string `json:"waveText"`
		MiniPlayer string `json:"miniPlayer"`
		Accent     string `json:"accent"`
	} `json:"derivedColors"`
	BackgroundImageURL string `json:"backgroundImageUrl"`
	CustomWave         struct {
		Title              string `json:"title"`
		AnimationURL       string `json:"animationUrl"`
		Header             string `json:"header"`
		BackgroundImageURL string `json:"backgroundImageUrl"`
	} `json:"customWave"`
	SortOrder string `json:"sortOrder"`
	Volumes   [][]struct {
		Track
		Best   bool `json:"best"`
		Albums []struct {
			Album
			Artists            []Artist `json:"artists"`
			HasTrailer         bool     `json:"hasTrailer"`
			BackgroundImageURL string   `json:"backgroundImageUrl"`
			Cover              struct {
				URI string `json:"uri"`
			} `json:"cover"`
			TrackPosition struct {
				Volume int `json:"volume"`
				Index  int `json:"index"`
			} `json:"trackPosition"`
		} `json:"albums"`
	} `json:"volumes"`
	Pager struct {
		Page    int `json:"page"`
		PerPage int `json:"perPage"`
		Total   int `json:"total"`
	} `json:"pager"`
}

func handlerAlbum(id ym.AlbumID) string {
	return fmt.Sprintf("/albums/%d/with-tracks", id)
}
