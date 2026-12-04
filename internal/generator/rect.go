package generator

import (
	"errors"
	"math/rand"

	"github.com/n-goncharov/packer/internal/item"
)

func RandomRects(count, minW, maxW, minH, maxH int) ([]item.Rect, error) {
	if count <= 0 {
		return nil, errors.New("count must be greater than zero")
	}

	if minW <= 0 || maxW <= 0 || minH <= 0 || maxH <= 0 {
		return nil, errors.New("minW, maxW, minH, maxH must be greater than zero")
	}

	if minW > maxW {
		return nil, errors.New("minW must be less or equal to maxW")
	}

	if minH > maxH {
		return nil, errors.New("minH must be less or equal to maxH")
	}

	rects := make([]item.Rect, count)
	for i := range rects {
		rects[i] = item.Rect{
			ID:     i + 1,
			Width:  minW + rand.Intn(maxW-minW+1),
			Height: minH + rand.Intn(maxH-minH+1),
		}
	}
	return rects, nil
}
