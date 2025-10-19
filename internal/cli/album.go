package cli

import (
	"context"
	"strconv"

	"github.com/pkg/errors"
	ym "github.com/rprtr258/ym/internal"
	"github.com/spf13/cobra"
)

func getAlbum(ctx context.Context, id ym.AlbumID) (ym.Album, error) {
	res, err := callAPI[AlbumsGet](ctx, handlerAlbum(ym.AlbumID(id)))
	if err != nil {
		return ym.Album{}, err
	}
	result := res.Result

	tracks := make([]ym.TrackID, 0, len(result.Volumes))
	for _, volume := range result.Volumes {
		for _, track := range volume {
			id, err := strconv.ParseUint(track.ID, 10, 64)
			if err != nil {
				return ym.Album{}, err
			}

			tracks = append(tracks, ym.TrackID(id))
		}
	}

	artists := make([]ym.ArtistID, len(result.Artists))
	for i, artist := range result.Artists {
		artists[i] = ym.ArtistID(artist.ID)
	}

	return ym.Album{
		ID:      ym.AlbumID(result.ID),
		Name:    result.Title,
		Tracks:  tracks,
		Artists: artists,
	}, nil
}

var _cmdAlbumGet = func() *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Get album by id or by tracks",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			var albums []ym.Album
			if isInTTY {
				if len(args) < 1 {
					return errors.New("missing album id")
				}

				argID := args[0]

				id, err := strconv.ParseUint(argID, 10, 64)
				if err != nil {
					return err
				}

				album, err := getAlbum(ctx, ym.AlbumID(id))
				if err != nil {
					return errors.Wrap(err, "parse track response")
				}

				albums = []ym.Album{album}
			} else {
				ino, err := read()
				if err != nil {
					return errors.Wrap(err, "read stdin")
				}

				// TODO: batch
				for _, artist := range ino.Artists {
					res, err := callAPI[ArtistsGet](ctx, handlerArtist(artist.ID))
					if err != nil {
						return err
					}
					result := res.Result

					for _, album := range result.Albums {
						album, err := getAlbum(ctx, ym.AlbumID(album.ID))
						if err != nil {
							return err
						}

						albums = append(albums, album)
					}
					for _, album := range result.AlsoAlbums {
						album, err := getAlbum(ctx, ym.AlbumID(album.ID))
						if err != nil {
							return err
						}

						albums = append(albums, album)
					}
				}
				for _, track := range ino.Tracks {
					result, err := getTrack(ctx, track.ID)
					if err != nil {
						return err
					}

					for _, albumID := range result.Albums {
						album, err := getAlbum(ctx, ym.AlbumID(albumID))
						if err != nil {
							return err
						}

						albums = append(albums, album)
					}
				}
				albums = append(albums, ino.Albums...)
			}

			print(ym.Objects{Albums: albums})
			return nil
		},
	}
}()

var _cmdAlbum = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "album",
		Short: "Find albums",
	}
	cmd.AddCommand(_cmdAlbumGet)
	return cmd
}()
