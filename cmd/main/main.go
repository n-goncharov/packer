package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/n-goncharov/packer/internal/generator"
	"github.com/n-goncharov/packer/internal/mspp"
	"github.com/n-goncharov/packer/internal/mspp/skyline"
	"github.com/n-goncharov/packer/internal/result"
)

func main() {
	// Init strips and rectangles.
	params := generator.MSPPParams{
		StripCount: 3,
		MinStripW:  5,
		MaxStripW:  40,
		RectCount:  100,
		MinRectW:   20,
		MinRectH:   20,
		MaxRectH:   200,
	}
	strips, rects, err := generator.RandomMSPPDataset(params)
	if err != nil {
		panic(err)
	}

	// Pack rectangles into strips using skyline algo.
	var solution mspp.Solution
	packer := skyline.NewPacker()
	var runs int64
	start := time.Now()
	for time.Since(start) < 50*time.Millisecond {
		solution, err = packer.Pack(strips, rects)
		if err != nil {
			panic(err)
		}
		runs++
	}

	// Save result.
	res := result.PackResult{
		Algorithm:   packer.Name(),
		DurationNs:  time.Since(start).Nanoseconds() / runs,
		FitValue:    solution.FitVal,
		Strips:      strips,
		PackedRects: solution.PackedRects,
	}

	jsonBytes, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		panic(err)
	}

	timestamp := time.Now().Format("2006-01-02_15-04-05.000")
	dirPath := filepath.Join("results", "random", timestamp)
	err = os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(filepath.Join(dirPath, packer.Name()+".json"), jsonBytes, 0644)
	if err != nil {
		panic(err)
	}
}
