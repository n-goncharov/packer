package generator

import (
	"errors"
	"math/rand/v2"

	"github.com/n-goncharov/packer/internal/mspp"
)

func RandomStrips(count, minW, maxW int) ([]mspp.Strip, error) {
	if count <= 0 {
		return nil, errors.New("count must be greater than zero")
	}

	if minW <= 0 || maxW <= 0 {
		return nil, errors.New("minW and maxW must be greater than zero")
	}

	if minW > maxW {
		return nil, errors.New("minW must be less or equal to maxW")
	}

	strips := make([]mspp.Strip, count)
	for i := range strips {
		strips[i] = mspp.Strip{
			Width: minW + rand.IntN(maxW-minW+1),
		}
	}
	return strips, nil
}
