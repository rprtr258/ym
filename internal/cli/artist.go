package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"

	ym "github.com/rprtr258/ym/internal"
)

func getArtist(ctx context.Context, id ym.ArtistID) (ym.Artist, error) {
	res, err := callAPI[ArtistsGet](ctx, handlerArtist(ym.ArtistID(id)))
	if err != nil {
		return ym.Artist{}, err
	}
	result := res.Result

	albums := make([]ym.AlbumID, 0, len(result.Albums))
	for _, album := range result.Albums {
		albums = append(albums, ym.AlbumID(album.ID))
	}
	for _, album := range result.AlsoAlbums { // NOTE: ebal rot avtorov etovo govna
		albums = append(albums, ym.AlbumID(album.ID))
	}

	return ym.Artist{
		ID:     id,
		Name:   result.Artist.Name,
		Albums: albums,
	}, nil
}

var _cmdArtistGet = func() *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Get artist by id or by tracks",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			var o ym.Objects
			if isInTTY {
				if len(args) < 1 {
					return errors.New("missing artist id")
				}

				argID := args[0]

				id, err := strconv.ParseUint(argID, 10, 64)
				if err != nil {
					return err
				}

				artist, err := getArtist(ctx, ym.ArtistID(fmt.Sprint(id)))
				if err != nil {
					return errors.Wrap(err, "parse track response")
				}

				o = ym.Objects{Artists: []ym.Artist{artist}}
			} else {
				ino, err := read()
				if err != nil {
					return errors.Wrap(err, "read stdin")
				}

				// TODO: batch/cache
				for _, track := range ino.Tracks {
					track, err := getTrack(ctx, track.ID)
					if err != nil {
						return err
					}

					for _, artistID := range track.Artists {
						artist, err := getArtist(ctx, artistID)
						if err != nil {
							return err
						}

						o.Artists = append(o.Artists, artist)
					}
				}
				for _, album := range ino.Albums {
					album, err := getAlbum(ctx, album.ID)
					if err != nil {
						return err
					}

					for _, artistID := range album.Artists {
						artist, err := getArtist(ctx, artistID)
						if err != nil {
							return err
						}

						o.Artists = append(o.Artists, artist)
					}
				}
				o.Artists = append(o.Artists, ino.Artists...)
			}

			print(o)
			return nil
		},
	}
}()

var _cmdArtist = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "artist",
		Short: "Find artists",
	}
	cmd.AddCommand(_cmdArtistGet)
	return cmd
}()
