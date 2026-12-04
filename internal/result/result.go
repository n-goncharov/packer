package result

import (
	"github.com/n-goncharov/packer/internal/item"
	"github.com/n-goncharov/packer/internal/mspp"
)

type PackResult struct {
	Algorithm   string            `json:"algorithm"`
	Dataset     string            `json:"dataset"`
	DurationNs  int64             `json:"duration_ns"`
	FitVal      int               `json:"fit_val"`
	Strips      []mspp.Strip      `json:"strips"`
	PackedRects []item.PackedRect `json:"packed_rects"`
}
