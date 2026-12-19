package gui

import "void_cascador/internal/geometry"

type Card struct {
	Name  string
	Count int
}

type Layout [3]Card

type Corner string

const (
	TopLeft   Corner = "top-left"
	TopCenter Corner = "top-center"
	TopRight  Corner = "top-right"
)

func (c Corner) Valid() bool {
	return c == TopLeft || c == TopCenter || c == TopRight
}

type State uint8

const (
	Hidden State = iota
	RoomsShown
	FirstExolizerCleansed
	Dismissing
)

type View struct {
	State State
	Cards Layout
}

type Tray struct {
	Active    bool
	Tip       string
	Remaining string
}

type Notify func(title, body string)

type ShowMap func([]geometry.Room)
type Watch func(func(View), func(Tray), Notify, ShowMap)
