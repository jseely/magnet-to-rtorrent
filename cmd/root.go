// SPDX-License-Identifier: MIT

package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "magnet-to-rtorrent",
	Short: "Utility to handle magnet links and add them to rTorrent",
	Long:  `magnet-to-rtorrent is a command-line tool designed to process magnet links and add them to rTorrent, a popular BitTorrent client. This utility simplifies the management of torrent downloads by allowing users to easily add magnet links directly from the command line.`,
	Run: func(cmd *cobra.Command, args []string) {
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
