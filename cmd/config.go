// SPDX-License-Identifier: MIT

package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"strconv"

	"github.com/adrg/xdg"
	"github.com/spf13/cobra"
)

type Config struct {
	Directory  string  `json:"directory"`
	SshUser    *string `json:"ssh-user,omitempty"`
	SshHost    *string `json:"ssh-host,omitempty"`
	SshPort    *int    `json:"ssh-port,omitempty"`
	SshKeyPath *string `json:"ssh-key-path,omitempty"`
}

var defaultConfig = Config{
	Directory: xdg.UserDirs.Download,
}

func LoadConfig(path string) (*Config, error) {
	config := defaultConfig

	configFile, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &config, nil
		}
		return nil, err
	}
	defer configFile.Close()

	err = json.NewDecoder(configFile).Decode(&config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Save(path string) error {
	configFile, err := os.Create(path)
	if err != nil {
		return err
	}
	defer configFile.Close()

	return json.NewEncoder(configFile).Encode(c)
}

var sshRegex = regexp.MustCompile(`^([^@]+)@([^:]+)(:(\d+))?$`)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manages configuration for the application",
	Long:  `The config command allows you to manage the application's configuration settings.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := os.MkdirAll(path.Join(xdg.ConfigHome, path.Base(os.Args[0])), 0750)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating config directory: %v\n", err)
			os.Exit(1)
		}

		configPath := path.Join(xdg.ConfigHome, path.Base(os.Args[0]), "config.json")
		// Load the existing config or use the default config
		config, err := LoadConfig(configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
			os.Exit(1)
		}

		// Update config with flags if they are set
		if cmd.Flags().Changed("directory") {
			dir, _ := cmd.Flags().GetString("directory")
			config.Directory = dir
		}
		if cmd.Flags().Changed("ssh") {
			ssh, _ := cmd.Flags().GetString("ssh")
			matches := sshRegex.FindStringSubmatch(ssh)
			if len(matches) != 5 && len(matches) != 3 {
				fmt.Fprintf(os.Stderr, "SSH connection string must be in the format user@host:port %d:(%v)\n", len(matches), matches)
				os.Exit(1)
			}
			config.SshUser = &matches[1]
			config.SshHost = &matches[2]
			port := 22
			if matches[4] != "" {
				port, err = strconv.Atoi(matches[4])
				if err != nil {
					fmt.Fprintf(os.Stderr, "Invalid SSH port: %v\n", err)
					os.Exit(1)
				}
			}
			config.SshPort = &port
		}
		if cmd.Flags().Changed("ssh-key") {
			keyPath, _ := cmd.Flags().GetString("ssh-key")
			config.SshKeyPath = &keyPath
		}

		// Save the updated config
		err = config.Save(configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error saving config: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	configCmd.Flags().StringP("directory", "d", xdg.UserDirs.Download, "Directory to save torrent files to")
	configCmd.Flags().StringP("ssh", "s", "", "SSH connection string for rTorrent (e.g., user@host:port)")
	configCmd.Flags().StringP("ssh-key", "k", "", "Path to SSH private key for authentication")
}
