package p2p

import (
	"fmt"
	"io"
)

type Handshake struct {
	Pstr     string
	InfoHash [20]byte
	PeerId   [20]byte
}

// Serialize serializes the handshake message into a byte slice
func (h *Handshake) Serialize() []byte {
	// buffer to store the handshake message
	buf := make([]byte, 68)

	// the first byte is the length of the string
	buf[0] = byte(len(h.Pstr))

	// bytes 1-19 are the protocol string
	copy(buf[1:20], []byte(h.Pstr))

	// bytes 20-27 are 0s
	copy(buf[20:28], []byte{0, 0, 0, 0, 0, 0, 0, 0})

	// bytes 28-47 are the info hash
	copy(buf[28:48], []byte(h.InfoHash[:]))

	// bytes 48-67 are the peer id
	copy(buf[48:68], []byte(h.PeerId[:]))

	return buf
}

// ReadHandshake reads the response from the peer and checks if it's a valid handshake
func ReadHandshake(r io.Reader) (*Handshake, error) {
	// buffer to store the handshake message
	buf := make([]byte, 68)

	// reading the handshake message
	_, err := io.ReadFull(r, buf)
	if err != nil {
		return nil, err
	}

	// extracting the protocol string
	pstr := string(buf[1:20])

	// checking if the protocol string is valid
	if pstr != "BitTorrent protocol" {
		return nil, fmt.Errorf("invalid protocol string: %s", pstr)
	}

	// extracting the info hash
	infoHash := [20]byte(buf[28:48])

	// extracting the peer id
	peerId := [20]byte(buf[48:68])

	// returning the handshake
	return &Handshake{
		Pstr:     pstr,
		InfoHash: infoHash,
		PeerId:   peerId,
	}, nil
}
