package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/n-goncharov/packer/internal/generator"
	"github.com/n-goncharov/packer/internal/mspp"
	"github.com/n-goncharov/packer/internal/mspp/skyline"
	"github.com/n-goncharov/packer/internal/render"
	"github.com/n-goncharov/packer/internal/result"
	"github.com/pkg/browser"
)

func main() {
	// Init strips and rectangles.
	params := generator.MSPPParams{
		StripCount: 3,
		MinStripW:  60,
		MaxStripW:  120,
		RectCount:  30,
		MinRectW:   1,
		MinRectH:   15,
		MaxRectH:   80,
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
		Dataset:     "random",
		DurationNs:  time.Since(start).Nanoseconds() / runs,
		FitVal:      solution.FitVal,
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

	// Visualize packing in the browser.
	htmlPath := filepath.Join(dirPath, packer.Name()+".html")
	if err = render.SaveHTML(htmlPath, res); err != nil {
		panic(err)
	}
	err = browser.OpenFile(htmlPath)
	if err != nil {
		panic(err)
	}
}
