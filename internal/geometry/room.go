package geometry

import (
	"math"

	"void_cascador/internal/parsers/base64"
)

type Point struct{ X, Y float64 }

func (p Point) rotate(turns int) Point {
	for range turns {
		p = Point{-p.Y, p.X}
	}
	return p
}

type Role int

const (
	Closed Role = iota
	In
	Through
	DeadEnd
)

type Door struct {
	Point
	Normal Point
	Role   Role
	Floor  string
}

type Room struct {
	Name                  string
	Width, Height, Radius float64
	Doors                 []Door
}

func (r Room) Find(role Role) Door {
	for _, d := range r.Doors {
		if d.Role == role {
			return d
		}
	}
	return Door{}
}

func side(id int, label string) int {
	switch label[0] {
	case 'N':
		return 0
	case 'E', 'C':
		return 1
	case 'S', 'D':
		return 2
	case 'W':
		return 3
	case 'A':
		if id == 6 {
			return 3
		}
		return 0
	case 'B':
		if id == 6 {
			return 0
		}
		return 3
	}
	panic("unknown door position")
}

func Orient(loc base64.Location) Room {
	r := Room{Name: loc.Name, Width: 100, Height: 100, Radius: 50}
	switch loc.ID {
	case 7:
		r.Width, r.Height, r.Radius = 102, 144, 10
	case 6, 9, 11:
		r.Width, r.Height, r.Radius = 136, 90, 10
	case 8, 12:
		r.Width, r.Height, r.Radius = 106, 98, 11
	}
	turns := (6 - side(loc.ID, loc.Doors[loc.Entry])) % 4
	for i, label := range loc.Doors {
		d := Door{}
		switch {
		case i == loc.Entry:
			d.Role = In
		case loc.Next != nil && i == loc.Next.Door:
			d.Role = Through
		case loc.DeadEnd != nil && i == loc.DeadEnd.Door:
			d.Role = DeadEnd
		}
		var shift float64
		if loc.ID == 11 && label == "D" {
			shift = r.Width * (0.15 - 0.5)
		} else if loc.ID == 10 && (label == "W" || label == "E") {
			shift = -r.Radius / 2
		} else if loc.ID == 8 {
			switch label {
			case "D":
				shift = r.Width * (0.5 - 0.10)
			case "A":
				shift = r.Width * 0.075
			}
		} else if len(label) > 1 {
			if loc.ID == 2 || loc.ID == 7 {
				d.Floor = label[1:] + "F"
			}
			switch loc.ID {
			case 7:
				switch label {
				case "B1", "C1":
					shift = r.Height * (0.20 - 0.5)
				case "B2":
					shift = 19
				case "D2":
					shift = r.Width * (0.5 - 0.15)
				}
			case 9:
				switch label {
				case "D1":
					shift = -50
				case "D2":
					shift = 32
				}
			case 2, 6:
				shift = 32
				if loc.ID == 2 {
					shift = 19
				}
				if label[1] == '1' {
					shift = -shift
				}
			}
		}
		dir := side(loc.ID, label)
		depth, span := r.Height/2, r.Width/2
		if dir%2 != 0 {
			depth, span = span, depth
		}
		if offset := math.Abs(shift) - (span - r.Radius); offset > 0 {
			depth += math.Sqrt(r.Radius*r.Radius-offset*offset) - r.Radius
		}
		if dir >= 2 {
			shift = -shift
		}
		d.Point = Point{shift, -depth}.rotate((dir + turns) % 4)
		d.Normal = Point{0, -1}.rotate((dir + turns) % 4)
		r.Doors = append(r.Doors, d)
	}
	if turns%2 != 0 {
		r.Width, r.Height = r.Height, r.Width
	}
	return r
}

func Route(layout base64.Layout) []Room {
	rooms := make([]Room, len(layout))
	for i, r := range layout {
		rooms[i] = Orient(r)
	}
	return rooms
}
