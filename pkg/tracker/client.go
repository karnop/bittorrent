package tracker

import (
	"bufio"
	"encoding/binary"
	"errors"
	"gotorrent/pkg/bencode"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Peer represents the contact info of a single peer in the swarm
type Peer struct {
	IP   net.IP
	Port uint16
}

func (p Peer) String() string {
	return net.JoinHostPort(p.IP.String(), strconv.Itoa(int(p.Port)))
}

type Client struct {
	Announce string   // the tracker URL
	InfoHash [20]byte // the hash of torrent we want
	PeerId   [20]byte // our unique 20 byte id
	Port     uint16   // the port we listen on
	Length   int      // total length of files to download
}

// buildTrackerURL builds the full tracker URL with all required parameters
func (c *Client) buildTrackerURL() (string, error) {
	// parsing the base url
	base, err := url.Parse(c.Announce)
	if err != nil {
		return "", err
	}

	// adding required query parameters
	params := url.Values{
		"info_hash":  []string{string(c.InfoHash[:])},
		"peer_id":    []string{string(c.PeerId[:])},
		"port":       []string{strconv.Itoa(int(c.Port))},
		"left":       []string{strconv.Itoa(c.Length)},
		"compact":    []string{"1"},
		"uploaded":   []string{strconv.Itoa(0)},
		"downloaded": []string{strconv.Itoa(0)},
	}

	base.RawQuery = params.Encode()
	return base.String(), nil
}

// RequestPeers returns the slice of available peers
func (c *Client) RequestPeers() ([]Peer, error) {
	// checking if the protocol is udp or http
	if strings.HasPrefix(c.Announce, "udp://") {
		return nil, errors.New("UDP trackers not yet supported")
	}

	// building the url
	url, err := c.buildTrackerURL()
	if err != nil {
		return nil, err
	}

	// creating http client with 15s timeout
	httpClient := &http.Client{Timeout: 15 * time.Second}
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// reading the response body
	reader := bufio.NewReader(resp.Body)
	data, err := bencode.Decode(reader)
	if err != nil {
		return nil, err
	}

	// converting the response to map
	dict, ok := data.(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid response from tracker")
	}

	// checking for error message
	if failReason, ok := dict["failure reason"].([]byte); ok {
		return nil, errors.New(string(failReason))
	}

	// parsing peers
	peersRaw, ok := dict["peers"].([]byte)
	if !ok {
		return nil, errors.New("tracker response was missing 'peers' key")
	}

	// handing the raw bytes to helper func to parse peers
	return UnmarshalPeers(peersRaw)
}

// UnmaarshalPeers converts raw peer data into a slice of Peer structs
func UnmarshalPeers(peersRaw []byte) ([]Peer, error) {
	// compact format: 6 bytes per peer (4 bytes IP, 2 bytes port)

	// checking if length is a multiple of 6
	length := len(peersRaw)
	if length%6 != 0 {
		return nil, errors.New("invalid peer lengths (not a multiple of 6)")
	}

	// creating a slice to store peers
	numPeers := length / 6
	peers := make([]Peer, numPeers)

	// iterating over raw bytes to fill peer slice
	for i := 0; i < numPeers; i++ {
		offset := i * 6
		peers[i].IP = net.IP(peersRaw)[offset : offset+4]
		peers[i].Port = binary.BigEndian.Uint16(peersRaw[offset+4 : offset+6])
	}

	// returning peers
	return peers, nil
}
