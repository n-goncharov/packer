package generator

import (
	"github.com/n-goncharov/packer/internal/item"
	"github.com/n-goncharov/packer/internal/mspp"
)

type MSPPParams struct {
	StripCount, MinStripW, MaxStripW, RectCount, MinRectW, MinRectH, MaxRectH int
}

func RandomMSPPDataset(params MSPPParams) ([]mspp.Strip, []item.Rect, error) {
	strips, err := RandomStrips(params.StripCount, params.MinStripW, params.MaxStripW)
	if err != nil {
		return nil, nil, err
	}

	maxStripWidth := 0
	for _, strip := range strips {
		if strip.Width > maxStripWidth {
			maxStripWidth = strip.Width
		}
	}

	rects, err := RandomRects(params.RectCount, params.MinRectW, maxStripWidth, params.MinRectH, params.MaxRectH)
	if err != nil {
		return nil, nil, err
	}

	return strips, rects, nil
}
