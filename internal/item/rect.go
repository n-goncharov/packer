package item

import "fmt"

type Rect struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

func (r Rect) String() string {
	return fmt.Sprintf(
		"Rect{Width: %d, Height: %d}",
		r.Width,
		r.Height,
	)
}

type PackedRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	Rect
}

func (p PackedRect) String() string {
	return fmt.Sprintf("%s at (%d, %d)", p.Rect.String(), p.X, p.Y)
}
