package base64

import (
	b64 "encoding/base64"
	"encoding/json"
	"fmt"
	"math/bits"
	"strings"

	"void_cascador/data"
)

type Room struct {
	ID    int
	Name  string
	Count int `json:"exolizer_count"`
	Doors []string
}

type Passage struct {
	Door  int
	ID    int
	Model string
}

type Layout [3]Location

type Location struct {
	Room
	Entry   int
	Next    *Passage
	DeadEnd *Passage
}

type base64 struct {
	rooms [14]Room
}

func New() (*base64, error) {
	var rooms []Room
	if err := json.Unmarshal(data.RoomsJSON, &rooms); err != nil {
		return nil, fmt.Errorf("data/rooms.json: %w", err)
	}
	p := new(base64)
	for _, r := range rooms {
		if r.ID < 1 || r.ID >= len(p.rooms) || p.rooms[r.ID].ID != 0 {
			return nil, fmt.Errorf("invalid or duplicate room ID %d in data/rooms.json", r.ID)
		}
		if r.Count <= 0 || r.Name == "" || len(r.Doors) < 3 || len(r.Doors) > 5 {
			return nil, fmt.Errorf("invalid room %d in data/rooms.json", r.ID)
		}
		p.rooms[r.ID] = r
	}
	if len(rooms) != len(p.rooms)-1 {
		return nil, fmt.Errorf("incomplete room catalog: %d rooms", len(rooms))
	}
	return p, nil
}

var filenameAlphabet = strings.NewReplacer("-", "/", "_", "/")

func (p *base64) Parse(filename string) (Layout, error) {
	payload, ok := strings.CutSuffix(filename, ".lp")
	if !ok || payload == "" || strings.ContainsAny(payload, "/\r\n") {
		return Layout{}, fmt.Errorf("invalid layout filename")
	}
	payload = filenameAlphabet.Replace(payload)
	encoding := b64.RawStdEncoding
	if strings.HasSuffix(payload, "=") {
		encoding = b64.StdEncoding
	}
	raw, err := encoding.Strict().DecodeString(payload)
	if err != nil {
		return Layout{}, fmt.Errorf("invalid layout encoding: %w", err)
	}

	b := reader{data: raw}
	b.expect(13, 0b0010110001110)
	b.take(2)
	var layout Layout
	for i := range layout {
		id := b.take(6)
		if b.err != nil {
			return Layout{}, b.err
		}
		if id < 1 || id >= len(p.rooms) {
			return Layout{}, fmt.Errorf("unknown room ID %d at bit %d", id, b.pos-6)
		}
		for j := 0; j < i; j++ {
			if layout[j].ID == id {
				return Layout{}, fmt.Errorf("repeated room ID %d", id)
			}
		}
		r := &layout[i]
		r.Room = p.rooms[id]
		width := bits.Len(uint(len(r.Doors) - 1))
		r.Entry = b.take(width)
		b.expect(1, 0)
		door := b.take(width)
		switch i {
		case 0:
			r.DeadEnd = b.passage(door, true)
			b.expect(9, 0b000000101)
			r.Next = b.passage(b.take(width), true)
		case 1:
			r.Next = b.passage(door, true)
		case 2:
			r.DeadEnd = b.passage(door, false)
		}
		if b.err != nil {
			return Layout{}, b.err
		}
	}
	b.expect(2, 0b11)
	if b.take(1) == 0 {
		second := &layout[1]
		door := b.take(bits.Len(uint(len(second.Doors) - 1)))
		second.DeadEnd = b.passage(door, false)
	}
	if b.err != nil {
		return Layout{}, b.err
	}
	for _, r := range layout {
		if r.Entry >= len(r.Doors) {
			return Layout{}, fmt.Errorf("invalid entrance for room %d", r.ID)
		}
		used := 1 << r.Entry
		for _, pass := range []*Passage{r.Next, r.DeadEnd} {
			if pass == nil {
				continue
			}
			if pass.Door >= len(r.Doors) || used&(1<<pass.Door) != 0 {
				return Layout{}, fmt.Errorf("invalid or duplicate door %d in room %d", pass.Door, r.ID)
			}
			used |= 1 << pass.Door
		}
	}
	return layout, nil
}
