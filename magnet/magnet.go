// SPDX-License-Identifier: MIT

package magnet

import (
	"fmt"
	"net/url"
	"regexp"
)

type Magnet struct {
	UrnProtocol     string
	UrnHash         string
	DisplayName     string
	AddressTrackers []string
}

var exactTopicRegex = regexp.MustCompile(`xt=urn:([a-zA-Z0-9\-]+):([^&/]+)`)
var displayNameRegex = regexp.MustCompile(`dn=([^&/]+)`)
var addressTrackerRegex = regexp.MustCompile(`tr=([^&/]+)`)

func Parse(link string) (*Magnet, error) {
	xtParts := exactTopicRegex.FindStringSubmatch(link)
	if len(xtParts) != 3 {
		return nil, fmt.Errorf("link did not contain a valid xt parameter")
	}

	m := &Magnet{
		UrnProtocol: xtParts[1],
		UrnHash:     xtParts[2],
	}

	findingDisplayName := displayNameRegex.FindStringSubmatch(link)
	if len(findingDisplayName) == 2 {
		decoded, err := url.QueryUnescape(findingDisplayName[1])
		if err != nil {
			return nil, fmt.Errorf("error decoding display name: %v", err)
		}
		m.DisplayName = decoded
	}

	findingAddressTrackers := addressTrackerRegex.FindAllStringSubmatch(link, -1)
	for _, match := range findingAddressTrackers {
		if len(match) == 2 {
			decoded, err := url.QueryUnescape(match[1])
			if err != nil {
				return nil, fmt.Errorf("error decoding tracker URL: %v", err)
			}
			m.AddressTrackers = append(m.AddressTrackers, decoded)
		}
	}

	return m, nil
}

func (m *Magnet) String() string {
	result := fmt.Sprintf("magnet:?xt=urn:%s:%s", m.UrnProtocol, m.UrnHash)
	if m.DisplayName != "" {
		result += fmt.Sprintf("&dn=%s", url.QueryEscape(m.DisplayName))
	}
	for _, tracker := range m.AddressTrackers {
		result += fmt.Sprintf("&tr=%s", url.QueryEscape(tracker))
	}
	return result
}

func (m *Magnet) TorrentString() string {
	magnetLink := m.String()
	return fmt.Sprintf("d10:magnet-uri%d:%se", len(magnetLink), magnetLink)
}
