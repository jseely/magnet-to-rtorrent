// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"sync"

	"github.com/adrg/xdg"
	"github.com/jseely/magnet-to-rtorrent/magnet"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
)

func notifyLogger() (func(summary, body string), error) {
	notifySendPath, err := exec.LookPath("notify-send")
	if err != nil {
		return nil, fmt.Errorf("error finding notify-send: %v", err)
	}

	return func(summary, body string) {
		if err := exec.Command(notifySendPath, "-a", "Magnet to rTorrent", summary, body).Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error sending notification: %v\n", err)
			os.Exit(1)
		}
	}, nil
}

var handleCmd = &cobra.Command{
	Use:   "handle",
	Short: "Handles incoming magnet links",
	Run: func(cmd *cobra.Command, args []string) {
		notify, err := notifyLogger()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error initializing notify logger: %v\n", err)
			os.Exit(1)
		}

		mag, err := magnet.Parse(args[0])
		if err != nil {
			notify("Error parsing magnet link", err.Error())
			os.Exit(1)
		}

		config, err := LoadConfig(path.Join(xdg.ConfigHome, path.Base(os.Args[0]), "config.json"))
		if err != nil {
			notify("Error loading config", err.Error())
			os.Exit(1)
		}

		writeFunc := config.Writer()
		if err := writeFunc(mag); err != nil {
			notify("Error writing torrent file", err.Error())
			os.Exit(1)
		}

		notify("Magnet link added to rTorrent", mag.DisplayName)
	},
}

func (c *Config) Writer() func(m *magnet.Magnet) error {
	if c.SshUser != nil && c.SshHost != nil {
		sshConfig := &ssh.ClientConfig{
			User:            *c.SshUser,
			Auth:            []ssh.AuthMethod{},
			HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		}
		if c.SshKeyPath != nil {
			key, err := os.ReadFile(*c.SshKeyPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading SSH key: %v\n", err)
				os.Exit(1)
			}
			signer, err := ssh.ParsePrivateKey(key)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error parsing SSH key: %v\n", err)
				os.Exit(1)
			}
			sshConfig.Auth = append(sshConfig.Auth, ssh.PublicKeys(signer))
		}

		return func(m *magnet.Magnet) error {
			client, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", *c.SshHost, *c.SshPort), sshConfig)
			if err != nil {
				return fmt.Errorf("error connecting to SSH server: %v", err)
			}
			defer client.Close()

			session, err := client.NewSession()
			if err != nil {
				return fmt.Errorf("error creating SSH session: %v", err)
			}
			defer session.Close()

			var sendErr error
			wg := sync.WaitGroup{}
			wg.Add(1)
			go func() {
				defer wg.Done()
				w, err := session.StdinPipe()
				if err != nil {
					sendErr = fmt.Errorf("error creating SSH stdin pipe: %v", err)
				}
				defer w.Close()

				torrentString := m.TorrentString()
				if _, err := fmt.Fprintf(w, "C0664 %d %s\n", len(torrentString), m.DisplayName+".torrent"); err != nil {
					sendErr = fmt.Errorf("error sending SCP command: %v", err)
				}
				if _, err := io.WriteString(w, torrentString); err != nil {
					sendErr = fmt.Errorf("error sending torrent data: %v", err)
				}
				if _, err := fmt.Fprint(w, "\x00"); err != nil {
					sendErr = fmt.Errorf("error sending SCP null byte: %v", err)
				}
			}()

			if err := session.Run(fmt.Sprintf("scp -t %s", c.Directory)); err != nil {
				return fmt.Errorf("error running SCP command: %v", err)
			}
			wg.Wait()
			return sendErr
		}
	}
	return func(m *magnet.Magnet) error {
		torrentPath := path.Join(c.Directory, m.DisplayName+".torrent")
		return os.WriteFile(torrentPath, []byte(m.TorrentString()), 0644)
	}
}

func init() {
	rootCmd.AddCommand(handleCmd)
}
