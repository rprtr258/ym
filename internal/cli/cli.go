package cli

import (
	"os"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var isInTTY = isatty.IsTerminal(os.Stdin.Fd())
var isOutTTY = isatty.IsTerminal(os.Stdout.Fd())

var Root = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ym",
		Short: "Yandex Music CLI client",
	}
	cmd.AddCommand(
		_cmdPrint,
		_cmdArtist,
		_cmdTrack,
		_cmdAlbum,
	)
	return cmd
}()
