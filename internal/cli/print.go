package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	ym "github.com/rprtr258/ym/internal"
)

func printTable[T any](headers []string, rows []T, row func(T) []string) {
	if len(rows) == 0 {
		return
	}

	re := lipgloss.NewRenderer(os.Stdout)
	baseStyle := re.NewStyle().Padding(0, 1)
	headerStyle := baseStyle.Foreground(lipgloss.Color("252")).Bold(true)

	data := make([][]string, len(rows))
	for i, r := range rows {
		data[i] = row(r)
	}

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(re.NewStyle().Foreground(lipgloss.Color("#e6e6e6"))).
		Headers(headers...).
		Rows(data...).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}

			return baseStyle.Foreground(lipgloss.Color("252"))
		})
	fmt.Println(t)
}

func formatDuration(d time.Duration) string {
	seconds := int(d.Seconds())
	secS := seconds % 60
	minutes := seconds / 60
	minutS := minutes % 60
	hourS := minutes / 60

	switch {
	case hourS > 0:
		return fmt.Sprintf("%02d:%02d:%02d", hourS, minutS, secS)
	default:
		return fmt.Sprintf("%02d:%02d", minutS, secS)
	}
}

func printArtist(t ym.Artist) {
	fmt.Printf("ID:     %s\n", t.ID)
	fmt.Printf("Name:   %s\n", t.Name)
	fmt.Printf("Albums: %v\n", t.Albums)
}

func printArtists(as []ym.Artist) {
	slices.SortFunc(as, func(a, b ym.Artist) int { return cmp.Compare(a.ID, b.ID) })
	printTable(
		[]string{"ID", "Title", "# of Albums"},
		as,
		func(a ym.Artist) []string {
			return []string{
				string(a.ID),
				a.Name,
				fmt.Sprint(len(a.Albums)),
			}
		},
	)
}

func printTrack(t ym.Track) {
	fmt.Printf("ID:     %d\n", t.ID)
	fmt.Printf("Name:   %s\n", t.Name)
	fmt.Printf("Length: %s\n", formatDuration(t.Length))
	fmt.Printf("Albums: %v\n", t.Albums)
}

func printTracks(ts []ym.Track) {
	slices.SortFunc(ts, func(a, b ym.Track) int { return cmp.Compare(a.ID, b.ID) })
	printTable(
		[]string{"ID", "Title", "Length"},
		ts,
		func(t ym.Track) []string {
			return []string{
				fmt.Sprint(t.ID),
				t.Name,
				formatDuration(t.Length),
			}
		},
	)
}

func printAlbum(a ym.Album) {
	fmt.Printf("ID:      %d\n", a.ID)
	fmt.Printf("Name:    %s\n", a.Name)
	fmt.Printf("Artists: %v\n", a.Artists)
	fmt.Printf("Tracks:  %v\n", a.Tracks)
}

func printAlbums(as []ym.Album) {
	slices.SortFunc(as, func(a, b ym.Album) int { return cmp.Compare(a.ID, b.ID) })
	printTable(
		[]string{"ID", "Artists", "Name", "# of Tracks"},
		as,
		func(a ym.Album) []string {
			return []string{
				fmt.Sprint(a.ID),
				fmt.Sprint(a.Artists),
				a.Name,
				fmt.Sprint(len(a.Tracks)),
			}
		},
	)
}

func read() (ym.Objects, error) {
	var o ym.Objects
	d := json.NewDecoder(os.Stdin)
	for {
		var e ym.Entity
		if err := d.Decode(&e); err != nil {
			if err == io.EOF {
				break
			}
			return ym.Objects{}, err
		}
		switch e.Type {
		case "track":
			o.Tracks = append(o.Tracks, e.Entity.(ym.Track))
		case "album":
			o.Albums = append(o.Albums, e.Entity.(ym.Album))
		case "artist":
			o.Artists = append(o.Artists, e.Entity.(ym.Artist))
		}
	}
	return o, nil
}

func print(o ym.Objects) {
	if !isOutTTY {
		e := json.NewEncoder(os.Stdout)
		for _, track := range o.Tracks {
			_ = e.Encode(ym.Entity{"track", track})
		}
		for _, album := range o.Albums {
			_ = e.Encode(ym.Entity{"album", album})
		}
		for _, artist := range o.Artists {
			_ = e.Encode(ym.Entity{"artist", artist})
		}
		return
	}

	if len(o.Tracks) == 1 {
		printTrack(o.Tracks[0])
	} else {
		printTracks(o.Tracks)
	}
	if len(o.Albums) == 1 {
		printAlbum(o.Albums[0])
	} else {
		printAlbums(o.Albums)
	}
	if len(o.Artists) == 1 {
		printArtist(o.Artists[0])
	} else {
		printArtists(o.Artists)
	}
}

var _cmdPrint = func() *cobra.Command {
	return &cobra.Command{
		Use:   "print",
		Short: "Print results",
		RunE: func(cmd *cobra.Command, args []string) error {
			oin, err := read()
			if err != nil {
				return err
			}

			print(oin)
			return nil
		},
	}
}()
