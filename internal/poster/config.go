package poster

import (
	"fmt"
	"math"
)

const (
	MinDPI         = 72
	MaxDPI         = 300
	DefaultDPI     = 180
	MinJPEGQuality = 65
	MaxJPEGQuality = 95
	DefaultQuality = 90
	MaxColumns     = 10
	MaxRows        = 10
	MaxPages       = 100
	MinOverlapMM   = 0.0
	MaxOverlapMM   = 60.0
	MaxMegaPixels  = 50
)

type PaperSize struct {
	Name   string  `json:"name"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Config struct {
	Paper       string  `json:"paper"`
	Orientation string  `json:"orientation"`
	Columns     int     `json:"columns"`
	Rows        int     `json:"rows"`
	OverlapMM   float64 `json:"overlapMm"`
	DPI         int     `json:"dpi"`
	Quality     int     `json:"quality"`
	Guides      bool    `json:"guides"`
}

var PaperSizes = map[string]PaperSize{
	"a4":      {Name: "A4", Width: 210.0, Height: 297.0},
	"letter":  {Name: "Carta", Width: 215.9, Height: 279.4},
	"legal":   {Name: "Oficio", Width: 215.9, Height: 355.6},
	"tabloid": {Name: "Tabloide", Width: 279.4, Height: 431.8},
	"a3":      {Name: "A3", Width: 297.0, Height: 420.0},
}

func DefaultConfig() Config {
	return Config{
		Paper:       "a4",
		Orientation: "portrait",
		Columns:     2,
		Rows:        2,
		OverlapMM:   15,
		DPI:         DefaultDPI,
		Quality:     DefaultQuality,
		Guides:      true,
	}
}

func (c Config) Validate() error {
	if _, ok := PaperSizes[c.Paper]; !ok {
		return fmt.Errorf("tamaño de papel no válido")
	}
	if c.Orientation != "portrait" && c.Orientation != "landscape" {
		return fmt.Errorf("orientación no válida")
	}
	if c.Columns < 1 || c.Columns > MaxColumns {
		return fmt.Errorf("columnas fuera de rango: 1-%d", MaxColumns)
	}
	if c.Rows < 1 || c.Rows > MaxRows {
		return fmt.Errorf("filas fuera de rango: 1-%d", MaxRows)
	}
	if c.Columns*c.Rows > MaxPages {
		return fmt.Errorf("demasiadas páginas: máximo %d", MaxPages)
	}
	if math.IsNaN(c.OverlapMM) || math.IsInf(c.OverlapMM, 0) || c.OverlapMM < MinOverlapMM || c.OverlapMM > MaxOverlapMM {
		return fmt.Errorf("solapamiento fuera de rango: %.0f-%.0f mm", MinOverlapMM, MaxOverlapMM)
	}
	paper := c.PaperSize()
	limit := math.Min(paper.Width, paper.Height) / 3
	if c.OverlapMM >= limit {
		return fmt.Errorf("el solapamiento es demasiado grande para ese papel; usa menos de %.1f mm", limit)
	}
	if c.DPI < MinDPI || c.DPI > MaxDPI {
		return fmt.Errorf("DPI fuera de rango: %d-%d", MinDPI, MaxDPI)
	}
	if c.Quality < MinJPEGQuality || c.Quality > MaxJPEGQuality {
		return fmt.Errorf("calidad JPEG fuera de rango: %d-%d", MinJPEGQuality, MaxJPEGQuality)
	}
	return nil
}

func (c Config) PaperSize() PaperSize {
	paper := PaperSizes[c.Paper]
	if c.Orientation == "landscape" {
		paper.Width, paper.Height = paper.Height, paper.Width
	}
	return paper
}

func MMPx(mm float64, dpi int) int {
	px := int(math.Round(mm * float64(dpi) / 25.4))
	if px < 1 {
		return 1
	}
	return px
}

func MMToPt(mm float64) float64 {
	return mm * 72 / 25.4
}
