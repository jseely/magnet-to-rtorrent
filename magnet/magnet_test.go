// SPDX-License-Identifier: MIT

package magnet

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		link    string
		want    *Magnet
		wantErr error
	}{
		{
			name: "valid magnet link with display name and trackers",
			link: "magnet:?xt=urn:btih:abcdef1234567890&dn=Example+File&tr=http%3A%2F%2Ftracker1.com%2Fannounce&tr=http%3A%2F%2Ftracker2.com%2Fannounce",
			want: &Magnet{
				UrnProtocol: "btih",
				UrnHash:     "abcdef1234567890",
				DisplayName: "Example File",
				AddressTrackers: []string{
					"http://tracker1.com/announce",
					"http://tracker2.com/announce",
				},
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.link)
			if err != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestMagnet_String(t *testing.T) {
	tests := []struct {
		name string
		m    *Magnet
		want string
	}{
		{
			name: "magnet with display name and trackers",
			m: &Magnet{
				UrnProtocol: "btih",
				UrnHash:     "abcdef1234567890",
				DisplayName: "Example File",
				AddressTrackers: []string{
					"http://tracker1.com/announce",
					"http://tracker2.com/announce",
				},
			},
			want: "magnet:?xt=urn:btih:abcdef1234567890&dn=Example+File&tr=http%3A%2F%2Ftracker1.com%2Fannounce&tr=http%3A%2F%2Ftracker2.com%2Fannounce",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.m.String(); got != tt.want {
				t.Errorf("Magnet.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
