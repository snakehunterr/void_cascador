package scope

import (
	"encoding/json"
	"fmt"
	"strconv"

	"void_cascador/data"
)

type Room struct {
	Name     string
	Scope    string
	Backdrop []string
	Bridges  int
	Count    int `json:"exolizer_count"`
}

type roomCatalog struct {
	byScope       map[string]Room
	byBridges     map[string]Room
	backdropScope map[string]string
}

func loadCatalog() (roomCatalog, error) {
	var entries []Room
	if err := json.Unmarshal(data.RoomsJSON, &entries); err != nil {
		return roomCatalog{}, fmt.Errorf("data/rooms.json: %w", err)
	}
	if len(entries) == 0 {
		return roomCatalog{}, fmt.Errorf("room catalog is empty")
	}
	rooms := roomCatalog{byScope: make(map[string]Room), byBridges: make(map[string]Room), backdropScope: make(map[string]string)}
	for _, r := range entries {
		k := strconv.Itoa(r.Bridges)
		if r.Bridges <= 0 || r.Scope == "" || r.Name == "" || r.Count <= 0 {
			return roomCatalog{}, fmt.Errorf("invalid room catalog entry: bridges=%s", k)
		}
		if _, exists := rooms.byBridges[k]; exists {
			return roomCatalog{}, fmt.Errorf("duplicate room catalog key: bridges=%s", k)
		}
		if _, exists := rooms.byScope[r.Scope]; exists {
			return roomCatalog{}, fmt.Errorf("duplicate room scope: %s", r.Scope)
		}
		rooms.byBridges[k] = r
		rooms.byScope[r.Scope] = r
		for _, name := range r.Backdrop {
			if prev, exists := rooms.backdropScope[name]; exists && prev != r.Scope {
				rooms.backdropScope[name] = ""
			} else {
				rooms.backdropScope[name] = r.Scope
			}
		}
	}
	return rooms, nil
}
