package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
)

// Bencode Types
// Integers: i<number>e  -> i42e
// Strings: <length>:<contents> -> 4:spam
// Lists: l<items>e -> l4:spam4:eggse
// Dictionaries: d<key><value>e -> d3:agei25ee

// Metainfo represents the high level structure f a .torrent file
type Metainfo struct {
	Announce string
	InfoHash [20]byte
	FileName string
}

// Decode reads bencoded data from an io.Reader and returns the parsed object
func Decode(r *bufio.Reader) (interface{}, error) {
	b, err := r.Peek(1)
	if err != nil {
		return nil, err
	}

	switch b[0] {
	case 'i':
		return decodeInt(r)
	case 'l':
		return decodeList(r)
	case 'd':
		return decodeDict(r)
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return decodeString(r)
	default:
		return nil, fmt.Errorf("invalid bencode type: %q", b[0])
	}
}

// decodeInt parses i<number>e
func decodeInt(r *bufio.Reader) (int, error) {
	r.ReadByte() // consume i
	data, err := r.ReadBytes('e')
	if err != nil {
		return 0, err
	}
	data = data[:len(data)-1] // removing e
	return strconv.Atoi(string(data))

}

// decodeString parses <len>:<content>
func decodeString(r *bufio.Reader) ([]byte, error) {
	lengthBytes, err := r.ReadBytes(':')
	if err != nil {
		return nil, err
	}
	lengthStr := string(lengthBytes[:len(lengthBytes)-1])
	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return nil, err
	}

	buf := make([]byte, length)
	_, err = io.ReadFull(r, buf)
	return buf, err
}

// decodeList parses l<items>e
func decodeList(r *bufio.Reader) ([]interface{}, error) {
	r.ReadByte() // consume 'l'
	var list []interface{}

	for {
		b, err := r.Peek(1) // removing 'l'
		if err != nil {
			return nil, err
		}

		if b[0] == 'e' {
			r.ReadByte() // consume 'e'
			break
		}

		item, err := Decode(r)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	return list, nil
}

// decodeDict parses d<key><value>e
func decodeDict(r *bufio.Reader) (map[string]interface{}, error) {
	r.ReadByte()
	dict := make(map[string]interface{})
	for {
		b, err := r.Peek(1)
		if err != nil {
			return nil, err
		}
		if b[0] == 'e' {
			r.ReadByte()
			break
		}

		// keys are always string
		keyRaw, err := decodeString(r)
		if err != nil {
			return nil, err
		}
		key := string(keyRaw)

		value, err := Decode(r)
		if err != nil {
			return nil, err
		}
		dict[key] = value
	}

	return dict, nil
}

// Marshal turns a Go object back into bencoded bytes
// essential for calculating info hash
func Marshal(v interface{}) ([]byte, error) {
	var buf bytes.Buffer
	err := marshalValue(&buf, v)
	return buf.Bytes(), err
}

func marshalValue(w io.Writer, v interface{}) error {
	switch val := v.(type) {
	case string:
		fmt.Fprintf(w, "%d:%s", len(val), val)
	case []byte:
		fmt.Fprintf(w, "%d:", len(val))
		w.Write(val)
	case int:
		fmt.Fprintf(w, "i%de", val)
	case []interface{}:
		w.Write([]byte{'l'})
		for _, item := range val {
			marshalValue(w, item)
		}
		w.Write([]byte{'e'})
	case map[string]interface{}:
		w.Write([]byte{'d'})
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			marshalValue(w, k)
			marshalValue(w, val[k])
		}
		w.Write([]byte{'e'})
	default:
		return fmt.Errorf("unsupported type for marshaling: %T", v)
	}
	return nil
}

// ParseTorrent takes a path to a .torrent file and returns simplified metadata
func ParseTorrent(path string) (*Metainfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Decoding the whole file
	reader := bufio.NewReader(file)
	data, err := Decode(reader)
	if err != nil {
		return nil, err
	}

	dict, ok := data.(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid torrent file format")
	}

	meta := &Metainfo{}

	// gettting announce url
	if ann, ok := dict["announce"].([]byte); ok {
		meta.Announce = string(ann)
	}

	// getting info hash
	// the info hash is the SHA-1 of bencoded info dict
	if info, ok := dict["info"].(map[string]interface{}); ok {
		if name, ok := info["name"].([]byte); ok {
			meta.FileName = string(name)
		}

		bencodeInfo, err := Marshal(info)
		if err != nil {
			return nil, err
		}
		meta.InfoHash = sha1.Sum(bencodeInfo)
	}

	return meta, nil
}

func main() {
	fmt.Println("\nGoTorrent v0.1: Bencode Parser")
	// Usage: go run bencode.go filename.torrent

	if len(os.Args) < 2 {
		fmt.Println("Please provide a .torrent file path")
		return
	}

	meta, err := ParseTorrent(os.Args[1])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("File Name:    %s\n", meta.FileName)
	fmt.Printf("Announce URL: %s\n", meta.Announce)
	fmt.Printf("Info Hash:    %x\n", meta.InfoHash)
}
