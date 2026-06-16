package poster

import (
	"image"
	"image/color"
	"testing"
)

func TestAdjacentTilesShareSameOverlapPixels(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x * 7), G: uint8(y * 9), B: uint8((x + y) * 4), A: 255})
		}
	}
	cfg := DefaultConfig()
	cfg.Columns = 2
	cfg.Rows = 1
	cfg.OverlapMM = 12
	cfg.DPI = 72
	layout, err := NewLayout(cfg)
	if err != nil {
		t.Fatal(err)
	}
	left := RenderTileRGBA(src, layout, 0, 0)
	right := RenderTileRGBA(src, layout, 0, 1)
	for y := 0; y < layout.PageHeightPx; y += 37 {
		for i := 0; i < layout.OverlapXPx; i++ {
			lc := left.RGBAAt(layout.PageWidthPx-layout.OverlapXPx+i, y)
			rc := right.RGBAAt(i, y)
			if lc != rc {
				t.Fatalf("overlap no coincide en i=%d y=%d: %+v != %+v", i, y, lc, rc)
			}
		}
	}
}
