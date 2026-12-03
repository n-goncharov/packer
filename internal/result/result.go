package result

import (
	"github.com/n-goncharov/packer/internal/item"
	"github.com/n-goncharov/packer/internal/mspp"
)

type PackResult struct {
	Algorithm   string            `json:"algorithm"`
	DurationNs  int64             `json:"duration_ns"`
	FitValue    int               `json:"fit_value"`
	Strips      []mspp.Strip      `json:"strips"`
	PackedRects []item.PackedRect `json:"packed_rects"`
}
