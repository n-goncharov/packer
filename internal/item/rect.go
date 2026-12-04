package item

import "fmt"

type Rect struct {
	ID     int `json:"id"`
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
	Rect
	X int `json:"x"`
	Y int `json:"y"`
}

func (p PackedRect) String() string {
	return fmt.Sprintf("%s at (%d, %d)", p.Rect.String(), p.X, p.Y)
}
