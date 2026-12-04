package render

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/n-goncharov/packer/internal/item"
	"github.com/n-goncharov/packer/internal/result"
)

//go:embed template.html
var htmlTemplate string

type Payload struct {
	Title      string     `json:"title"`
	TotalWidth int        `json:"totalWidth"`
	MaxHeight  int        `json:"maxHeight"`
	Dividers   []int      `json:"dividers"`
	Rects      []rectItem `json:"rects"`
}

type rectItem struct {
	item.PackedRect
	Color string `json:"color"`
}

type templateVars struct {
	ScriptPath string
	Data       template.JS
}

func SaveHTML(outPath string, res result.PackResult) error {
	payload := resultToPayload(res)

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	relScript, err := filepath.Rel(filepath.Dir(outPath), filepath.Join("assets", "echarts.min.js"))
	if err != nil {
		return err
	}

	tmpl, err := template.New("packing").Parse(htmlTemplate)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(
		&buf,
		templateVars{
			ScriptPath: filepath.ToSlash(relScript),
			Data:       template.JS(jsonBytes),
		},
	); err != nil {
		return err
	}

	return os.WriteFile(outPath, buf.Bytes(), 0644)
}

func resultToPayload(res result.PackResult) Payload {
	rects := make([]rectItem, len(res.PackedRects))
	for i, rect := range res.PackedRects {
		rects[i] = rectItem{
			PackedRect: rect,
			Color:      colorByIndex(rect.ID),
		}
	}

	totalWidth := 0
	for _, strip := range res.Strips {
		totalWidth += strip.Width
	}

	var dividers []int
	if len(res.Strips) > 1 {
		dividers = make([]int, len(res.Strips)-1)
		x := 0
		for i := range len(res.Strips) - 1 {
			x += res.Strips[i].Width
			dividers[i] = x
		}
	}

	return Payload{
		Title:      fmt.Sprintf("Dataset: %s | Algo: %s | FitVal: %d | Time: %d ns", res.Dataset, res.Algorithm, res.FitVal, res.DurationNs),
		TotalWidth: totalWidth,
		MaxHeight:  res.FitVal,
		Dividers:   dividers,
		Rects:      rects,
	}
}

func colorByIndex(i int) string {
	hue := int(float64(i)*137.508) % 360
	return fmt.Sprintf("hsl(%d, 70%%, 60%%)", hue)
}
