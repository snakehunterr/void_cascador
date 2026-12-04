package gui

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
