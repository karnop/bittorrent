package main

import (
	"fmt"
	"gotorrent/pkg/bencode"
	"gotorrent/pkg/p2p"
	"gotorrent/pkg/tracker"
	"net"
	"os"
	"time"
)

func main() {
	fmt.Println("\nGoTorrent v1.0")
	// Usage: go run bencode.go filename.torrent

	if len(os.Args) < 2 {
		fmt.Println("Please provide a .torrent file path")
		return
	}

	meta, err := bencode.ParseTorrent(os.Args[1])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("File Name:    %s\n", meta.FileName)
	fmt.Printf("Announce URL: %s\n", meta.Announce)
	fmt.Printf("Info Hash:    %x\n", meta.InfoHash)

	// generating the peer id for our client
	var peerID [20]byte
	copy(peerID[:], []byte("-GT0002-123456789012"))

	// creating a new tracker client
	client := tracker.Client{
		Announce: meta.Announce,
		InfoHash: meta.InfoHash,
		PeerId:   peerID,
		Port:     6881,
		Length:   meta.Length,
	}

	fmt.Printf("\nConnecting to tracker...\n")

	peers, err := client.RequestPeers()
	if err != nil {
		fmt.Printf("Tracker error: %v\n", err)
		return
	}

	// printing the peers
	fmt.Printf("Found %d peers:\n", len(peers))
	for _, p := range peers {
		fmt.Printf("  %s\n", p) // String function will be called in peers struct
	}

	// connecting to the first peer
	if len(peers) == 0 {
		return
	}
	peer := peers[0]
	conn, err := net.DialTimeout("tcp", peer.String(), 3*time.Second)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer conn.Close()

	// init the handshake struct
	handshake := &p2p.Handshake{
		Pstr:     "BitTorrent protocol",
		InfoHash: meta.InfoHash,
		PeerId:   peerID,
	}

	// sending the handshake
	_, err = conn.Write(handshake.Serialize())
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// reading the response
	resp, err := p2p.ReadHandshake(conn)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Handshake successful\n")
	fmt.Printf("Info hash received: %x\n", resp.InfoHash)
}
