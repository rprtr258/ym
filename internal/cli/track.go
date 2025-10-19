package cli

import (
	"context"
	"strconv"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"

	ym "github.com/rprtr258/ym/internal"
)

func trackTitle(title, version string) string {
	if version == "" {
		return title
	}
	return title + " (" + version + ")"
}

func getTrack(ctx context.Context, id ym.TrackID) (ym.Track, error) {
	res, err := callAPI[TracksGet](ctx, handlerTrack(ym.TrackID(id)))
	if err != nil {
		return ym.Track{}, err
	}
	result := res.Result[0]

	albums := make([]ym.AlbumID, len(result.Albums))
	for i, album := range result.Albums {
		albums[i] = ym.AlbumID(album.ID)
	}

	artists := make([]ym.ArtistID, len(result.Artists))
	for i, artist := range result.Artists {
		artists[i] = artist.ID
	}

	return ym.Track{
		ID:      id,
		Name:    trackTitle(result.Title, result.Version),
		Length:  time.Duration(result.DurationMs) * time.Millisecond,
		Albums:  albums,
		Artists: artists,
	}, nil
}

var _cmdTrackGet = func() *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Get track by id or from album/playlist",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			tracks := []ym.Track{}
			if isInTTY {
				if len(args) < 1 {
					return errors.New("missing track id")
				}

				argID := args[0]

				id, err := strconv.ParseUint(argID, 10, 64)
				if err != nil {
					return err
				}

				track, err := getTrack(ctx, ym.TrackID(id))
				if err != nil {
					return err
				}

				tracks = []ym.Track{track}
			} else {
				ino, err := read()
				if err != nil {
					return errors.Wrap(err, "read stdin")
				}

				// TODO: batch
				for _, artist := range ino.Artists {
					for _, albumID := range artist.Albums {
						album, err := getAlbum(ctx, albumID)
						if err != nil {
							return err
						}

						for _, trackID := range album.Tracks {
							track, err := getTrack(ctx, trackID)
							if err != nil {
								return err
							}

							tracks = append(tracks, track)
						}
					}
				}
				for _, album := range ino.Albums {
					album, err := getAlbum(ctx, album.ID)
					if err != nil {
						return err
					}

					for _, trackID := range album.Tracks {
						track, err := getTrack(ctx, trackID)
						if err != nil {
							return err
						}

						tracks = append(tracks, track)
					}
				}
				tracks = append(tracks, ino.Tracks...)
			}

			print(ym.Objects{Tracks: tracks})
			return nil
		},
	}
}()

var _cmdTrack = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "track",
		Short: "Find tracks",
	}
	cmd.AddCommand(_cmdTrackGet)
	return cmd
}()
