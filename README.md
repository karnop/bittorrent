## GoTorrent
A production-grade, iterative implementation of the BitTorrent protocol in Go. This project is designed to move from a fundamental Bencode parser to a fully decentralized, high-performance P2P client.

###  Project Goals
In-depth Understanding: Implement every layer of the protocol from scratch.  
Production Standards: Focus on memory safety, concurrency limits, and robust error handling.  
Protocol Compliance: Adhere to BEP (BitTorrent Enhancement Proposals) standards.  

### Technical Stack
Language: Go (Golang)  
Concurrency: Goroutines & Channels  
Networking: TCP (for PWP), UDP (for DHT/uTP)  
Serialization: Bencode (Custom Implementation)  
Security: SHA-1 (v1) and SHA-256 (v2)  

### Iterative Development Roadmap
#### Phase 1: The Foundation (v0.1 - v0.2)
v0.1: The Bencode Parser  
Goal: Decode .torrent files into Go structs.  
Key Features: Recursive decoding for nested dictionaries/lists.  
Success Metric: Successfully printing the announce URL and info_hash of a Linux ISO torrent.  

v0.2: The Tracker Client  
Goal: Announce existence to a tracker and receive a list of peers.   
Key Features: HTTP/UDP announce support, parsing "compact" peer lists.  
Success Metric: Logging a list of active IP:Port pairs to the console.  

#### Phase 2: Peer-to-Peer Communication (v0.3 - v0.4)
v0.3: The Handshake  
Goal: Establish a TCP connection with a single peer.  
Key Features: Implementing the 68-byte Handshake and protocol string verification.  
Success Metric: Successful ID exchange with a reference client (e.g., Transmission).  

v0.4: The Data Exchange  
Goal: Download and verify a single block (16KB) and a full piece.  
Key Features: State management (Choke/Unchoke), Message parsing (Bitfield, Request, Piece).  
Success Metric: A green "Hash Verified" log for a downloaded piece.  

#### Phase 3: The Swarm Engine (v0.5 - v0.6)
v0.5: Concurrent Downloader  
Goal: Download an entire file using multiple peer connections.  
Key Features: Worker pools for peer connections, Channel-based block requesting  
Success Metric: Successfully downloading a complete small file (e.g., a text file or image).  

v0.6: Intelligent Strategy  
Goal: Optimize for speed and swarm health.  
Key Features: Rarest-First piece selection, Tit-for-Tat choking algorithm, End-Game mode.  
Success Metric: Faster download speeds compared to v0.5.  

#### Phase 4: Decentralization & Production (v0.7 - v1.0)
v0.7: Trackerless Discovery  
Goal: Find peers without a central server.  
Key Features: DHT (Mainline Kademlia) implementation, Magnet Link parsing.  

v0.8: Performance & Courtesy  
Goal: Be a "good citizen" on the network.  
Key Features: uTP (UDP-based congestion control), Global rate limiting.  

v1.0: Final Polish  
Goal: Production-ready CLI/API.  
Key Features: Persistent session state, Resume support, JSON-RPC API for remote control.  

### Project Structure (Proposed)

gotorrent/  
├── cmd/  
│   └── gotorrent/      # Main entry point  
├── pkg/  
│   ├── bencode/        # v0.1: Encoder/Decoder  
│   ├── tracker/        # v0.2: HTTP/UDP Tracker clients  
│   ├── p2p/            # v0.3-v0.4: Peer Wire Protocol  
│   ├── engine/         # v0.5-v0.6: Swarm management & Strategy  
│   └── dht/            # v0.7: Kademlia implementation  
├── internal/  
│   └── verify/         # Hash verification & Disk I/O  
└── README.md           # This file  


### Testing Strategy
Unit Tests: Every Bencode type must have a test case.  
Local Simulation: Running two instances of gotorrent locally to trade data over 127.0.0.1.  
Reference Testing: Connecting to Transmission or aria2 to verify protocol compliance.  

