package poster

import (
	"bufio"
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"strings"
)

type pdfWriter struct {
	w       *bufio.Writer
	offsets map[int]int64
	pos     int64
	nextID  int
}

func GeneratePDF(w io.Writer, src image.Image, cfg Config) (Layout, error) {
	layout, err := NewLayout(cfg)
	if err != nil {
		return Layout{}, err
	}

	rgba := ToRGBA(src)
	pw := &pdfWriter{
		w:       bufio.NewWriter(w),
		offsets: make(map[int]int64),
		nextID:  4,
	}
	pw.writeRaw("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	catalogID := 1
	pagesID := 2
	fontID := 3
	pw.writeObject(fontID, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"))

	pageIDs := make([]int, 0, layout.Pages)
	pageWPt := MMToPt(layout.PageWidthMM)
	pageHPt := MMToPt(layout.PageHeightMM)
	quality := cfg.Quality

	for row := 0; row < cfg.Rows; row++ {
		for col := 0; col < cfg.Columns; col++ {
			pageNo := row*cfg.Columns + col + 1
			tile := RenderTileRGBA(rgba, layout, row, col)

			var imgBuf bytes.Buffer
			if err := jpeg.Encode(&imgBuf, tile, &jpeg.Options{Quality: quality}); err != nil {
				return Layout{}, fmt.Errorf("codificar hoja %d: %w", pageNo, err)
			}

			imageID := pw.allocID()
			contentID := pw.allocID()
			pageID := pw.allocID()
			pageIDs = append(pageIDs, pageID)

			pw.writeStreamObject(imageID, []byte(fmt.Sprintf(
				"<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>",
				layout.PageWidthPx, layout.PageHeightPx, imgBuf.Len(),
			)), imgBuf.Bytes())

			content := pageContent(layout, pageNo, row, col, pageWPt, pageHPt, cfg.Guides)
			pw.writeStreamObject(contentID, []byte(fmt.Sprintf("<< /Length %d >>", len(content))), []byte(content))

			pageObj := fmt.Sprintf(
				"<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %.3f %.3f] /Resources << /Font << /F1 %d 0 R >> /XObject << /Im%d %d 0 R >> >> /Contents %d 0 R >>",
				pagesID, pageWPt, pageHPt, fontID, pageNo, imageID, contentID,
			)
			pw.writeObject(pageID, []byte(pageObj))
		}
	}

	kids := strings.Builder{}
	for _, id := range pageIDs {
		kids.WriteString(fmt.Sprintf("%d 0 R ", id))
	}
	pw.writeObject(pagesID, []byte(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), len(pageIDs))))
	pw.writeObject(catalogID, []byte(fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R >>", pagesID)))
	pw.writeXref(catalogID)
	if err := pw.w.Flush(); err != nil {
		return Layout{}, err
	}
	return layout, nil
}

func (p *pdfWriter) allocID() int {
	id := p.nextID
	p.nextID++
	return id
}

func (p *pdfWriter) writeRaw(s string) {
	n, _ := p.w.WriteString(s)
	p.pos += int64(n)
}

func (p *pdfWriter) writeBytes(b []byte) {
	n, _ := p.w.Write(b)
	p.pos += int64(n)
}

func (p *pdfWriter) writeObject(id int, body []byte) {
	p.offsets[id] = p.pos
	p.writeRaw(fmt.Sprintf("%d 0 obj\n", id))
	p.writeBytes(body)
	p.writeRaw("\nendobj\n")
}

func (p *pdfWriter) writeStreamObject(id int, dict, stream []byte) {
	p.offsets[id] = p.pos
	p.writeRaw(fmt.Sprintf("%d 0 obj\n", id))
	p.writeBytes(dict)
	p.writeRaw("\nstream\n")
	p.writeBytes(stream)
	p.writeRaw("\nendstream\nendobj\n")
}

func (p *pdfWriter) writeXref(rootID int) {
	start := p.pos
	maxID := p.nextID - 1
	p.writeRaw(fmt.Sprintf("xref\n0 %d\n", maxID+1))
	p.writeRaw("0000000000 65535 f \n")
	for id := 1; id <= maxID; id++ {
		p.writeRaw(fmt.Sprintf("%010d 00000 n \n", p.offsets[id]))
	}
	p.writeRaw(fmt.Sprintf("trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", maxID+1, rootID, start))
}

func pageContent(layout Layout, pageNo, row, col int, pageWPt, pageHPt float64, guides bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "q\n%.3f 0 0 %.3f 0 0 cm\n/Im%d Do\nQ\n", pageWPt, pageHPt, pageNo)
	if !guides {
		return b.String()
	}

	overlapPt := MMToPt(layout.Config.OverlapMM)
	b.WriteString("0.92 0.08 0.08 RG\n1.2 w\n[5 4] 0 d\n")
	if col > 0 {
		line(&b, overlapPt, 0, overlapPt, pageHPt)
	}
	if col < layout.Config.Columns-1 {
		line(&b, pageWPt-overlapPt, 0, pageWPt-overlapPt, pageHPt)
	}
	if row > 0 {
		line(&b, 0, pageHPt-overlapPt, pageWPt, pageHPt-overlapPt)
	}
	if row < layout.Config.Rows-1 {
		line(&b, 0, overlapPt, pageWPt, overlapPt)
	}

	b.WriteString("[] 0 d\n0.12 0.15 0.20 RG\n0.55 w\n")
	line(&b, 0.6, 0.6, pageWPt-0.6, 0.6)
	line(&b, pageWPt-0.6, 0.6, pageWPt-0.6, pageHPt-0.6)
	line(&b, pageWPt-0.6, pageHPt-0.6, 0.6, pageHPt-0.6)
	line(&b, 0.6, pageHPt-0.6, 0.6, 0.6)

	label := fmt.Sprintf("Hoja %d/%d - F%d C%d", pageNo, layout.Pages, row+1, col+1)
	writeText(&b, 8, 8, 10, label)
	writeText(&b, 8, pageHPt-14, 8, "Imprimir al 100% / tamano real")

	if layout.Config.OverlapMM > 0 {
		if col < layout.Config.Columns-1 {
			writeText(&b, pageWPt-overlapPt+3, pageHPt-14, 7, "solape")
		}
		if row < layout.Config.Rows-1 {
			writeText(&b, 8, overlapPt+3, 7, "solape")
		}
	}

	drawRuler(&b, pageWPt, pageHPt)
	return b.String()
}

func line(b *strings.Builder, x1, y1, x2, y2 float64) {
	fmt.Fprintf(b, "%.3f %.3f m %.3f %.3f l S\n", x1, y1, x2, y2)
}

func writeText(b *strings.Builder, x, y, size float64, text string) {
	fmt.Fprintf(b, "BT /F1 %.1f Tf 0.05 0.07 0.10 rg %.3f %.3f Td (%s) Tj ET\n", size, x, y, escapePDFText(text))
}

func drawRuler(b *strings.Builder, pageWPt, pageHPt float64) {
	x := pageWPt - MMToPt(58)
	y := MMToPt(8)
	length := MMToPt(50)
	b.WriteString("0.02 0.03 0.05 RG\n0.7 w\n")
	line(b, x, y, x+length, y)
	for i := 0; i <= 5; i++ {
		tx := x + MMToPt(float64(i*10))
		tick := MMToPt(3)
		if i == 0 || i == 5 {
			tick = MMToPt(5)
		}
		line(b, tx, y, tx, y+tick)
	}
	writeText(b, x, y+MMToPt(6), 6.5, "regla 50 mm")
}

func escapePDFText(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, `(`, `\(`)
	s = strings.ReplaceAll(s, `)`, `\)`)
	return s
}
