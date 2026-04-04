package main

import (
	"fmt"
	"gotorrent/pkg/bencode"
	"gotorrent/pkg/tracker"
	"os"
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

	fmt.Printf("Found %d peers:\n", len(peers))
	for _, p := range peers {
		fmt.Printf("  %s\n", p) // String function will be called in peers struct
	}
}
