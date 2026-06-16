package poster

import (
	"image"
	"image/color"
	"image/draw"
	"math"
)

func ToRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Over)
	return dst
}

func RenderTile(src image.Image, layout Layout, row, col int) *image.RGBA {
	rgba := ToRGBA(src)
	return RenderTileRGBA(rgba, layout, row, col)
}

func RenderTileRGBA(src *image.RGBA, layout Layout, row, col int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, layout.PageWidthPx, layout.PageHeightPx))
	originX, originY := layout.TileOriginPx(row, col)
	srcW := float64(src.Bounds().Dx())
	srcH := float64(src.Bounds().Dy())
	finalW := float64(layout.FinalWidthPx)
	finalH := float64(layout.FinalHeightPx)

	for y := 0; y < layout.PageHeightPx; y++ {
		globalY := float64(originY+y) + 0.5
		sy := globalY*srcH/finalH - 0.5
		for x := 0; x < layout.PageWidthPx; x++ {
			globalX := float64(originX+x) + 0.5
			sx := globalX*srcW/finalW - 0.5
			c := sampleBilinear(src, sx, sy)
			off := out.PixOffset(x, y)
			out.Pix[off+0] = c.R
			out.Pix[off+1] = c.G
			out.Pix[off+2] = c.B
			out.Pix[off+3] = 255
		}
	}
	return out
}

func sampleBilinear(src *image.RGBA, x, y float64) color.RGBA {
	b := src.Bounds()
	maxX := b.Dx() - 1
	maxY := b.Dy() - 1
	if x < 0 {
		x = 0
	} else if x > float64(maxX) {
		x = float64(maxX)
	}
	if y < 0 {
		y = 0
	} else if y > float64(maxY) {
		y = float64(maxY)
	}

	x0 := int(math.Floor(x))
	y0 := int(math.Floor(y))
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 > maxX {
		x1 = maxX
	}
	if y1 > maxY {
		y1 = maxY
	}

	tx := x - float64(x0)
	ty := y - float64(y0)
	c00 := rgbaAt(src, x0, y0)
	c10 := rgbaAt(src, x1, y0)
	c01 := rgbaAt(src, x0, y1)
	c11 := rgbaAt(src, x1, y1)

	return color.RGBA{
		R: uint8(lerp(lerp(float64(c00.R), float64(c10.R), tx), lerp(float64(c01.R), float64(c11.R), tx), ty) + 0.5),
		G: uint8(lerp(lerp(float64(c00.G), float64(c10.G), tx), lerp(float64(c01.G), float64(c11.G), tx), ty) + 0.5),
		B: uint8(lerp(lerp(float64(c00.B), float64(c10.B), tx), lerp(float64(c01.B), float64(c11.B), tx), ty) + 0.5),
		A: 255,
	}
}

func rgbaAt(src *image.RGBA, x, y int) color.RGBA {
	off := src.PixOffset(x, y)
	return color.RGBA{R: src.Pix[off], G: src.Pix[off+1], B: src.Pix[off+2], A: src.Pix[off+3]}
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}
