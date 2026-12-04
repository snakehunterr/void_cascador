package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
)

//go:embed data/rooms.json
var roomsJSON []byte

type room struct {
	Name    string
	Bridges int
	Count   int `json:"exolizer_count"`
}

func catalog() (map[string]room, error) {
	var entries []room
	if err := json.Unmarshal(roomsJSON, &entries); err != nil {
		return nil, fmt.Errorf("data/rooms.json: %w", err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("room catalog is empty")
	}
	rooms := make(map[string]room, len(entries))
	for _, r := range entries {
		k := strconv.Itoa(r.Bridges)
		if r.Bridges <= 0 || r.Name == "" || r.Count <= 0 {
			return nil, fmt.Errorf("invalid room catalog entry: bridges=%s", k)
		}
		if _, exists := rooms[k]; exists {
			return nil, fmt.Errorf("duplicate room catalog key: bridges=%s", k)
		}
		rooms[k] = r
	}
	return rooms, nil
}
