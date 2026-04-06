// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path"

	"github.com/spf13/cobra"
)

var desktopEntry = `[Desktop Entry]
Name=Magnet to rTorrent Watcher
Comment=Handles magnet:// links adding them to rTorrent
Exec=%s handle %%u
Terminal=false
MimeType=x-scheme-handler/magnet;
Type=Application
`

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initializes the application by registering it with XDG to handle magnet links",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		ex, err := os.Executable()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error determining executable path: %v\n", err)
			os.Exit(1)
		}
		desktopContent := fmt.Sprintf(desktopEntry, ex)
		applicationsDir := path.Join(os.Getenv("HOME"), ".local/share/applications")
		desktopPath := path.Join(applicationsDir, "magnet-to-rtorrent.desktop")

		err = os.WriteFile(desktopPath, []byte(desktopContent), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error writing desktop entry: %v\n", err)
			os.Exit(1)
		}

		if err := exec.Command("update-desktop-database", applicationsDir).Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error updating desktop database: %v\n", err)
			os.Exit(1)
		}

		if err := exec.Command("xdg-mime", "default", "magnet-to-rtorrent.desktop", "x-scheme-handler/magnet").Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error setting default handler for magnet links: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Successfully registered magnet-to-rtorrent as the handler for magnet links.")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
