package poster

import "fmt"

type Layout struct {
	Config Config    `json:"config"`
	Paper  PaperSize `json:"paper"`

	PageWidthMM   float64 `json:"pageWidthMm"`
	PageHeightMM  float64 `json:"pageHeightMm"`
	StepWidthMM   float64 `json:"stepWidthMm"`
	StepHeightMM  float64 `json:"stepHeightMm"`
	FinalWidthMM  float64 `json:"finalWidthMm"`
	FinalHeightMM float64 `json:"finalHeightMm"`

	PageWidthPx   int `json:"pageWidthPx"`
	PageHeightPx  int `json:"pageHeightPx"`
	StepWidthPx   int `json:"stepWidthPx"`
	StepHeightPx  int `json:"stepHeightPx"`
	FinalWidthPx  int `json:"finalWidthPx"`
	FinalHeightPx int `json:"finalHeightPx"`
	OverlapXPx    int `json:"overlapXPx"`
	OverlapYPx    int `json:"overlapYPx"`
	Pages         int `json:"pages"`
}

func NewLayout(config Config) (Layout, error) {
	if err := config.Validate(); err != nil {
		return Layout{}, err
	}

	paper := config.PaperSize()
	stepW := paper.Width - config.OverlapMM
	stepH := paper.Height - config.OverlapMM
	if stepW <= 0 || stepH <= 0 {
		return Layout{}, fmt.Errorf("el solapamiento deja un área inválida")
	}

	pageWpx := MMPx(paper.Width, config.DPI)
	pageHpx := MMPx(paper.Height, config.DPI)
	overlapXPx := MMPx(config.OverlapMM, config.DPI)
	overlapYPx := MMPx(config.OverlapMM, config.DPI)
	if config.OverlapMM == 0 {
		overlapXPx = 0
		overlapYPx = 0
	}
	stepWpx := pageWpx - overlapXPx
	stepHpx := pageHpx - overlapYPx
	if stepWpx <= 0 || stepHpx <= 0 {
		return Layout{}, fmt.Errorf("el DPI/solapamiento produce páginas inválidas")
	}

	finalWpx := stepWpx*(config.Columns-1) + pageWpx
	finalHpx := stepHpx*(config.Rows-1) + pageHpx

	return Layout{
		Config:        config,
		Paper:         paper,
		PageWidthMM:   paper.Width,
		PageHeightMM:  paper.Height,
		StepWidthMM:   stepW,
		StepHeightMM:  stepH,
		FinalWidthMM:  stepW*float64(config.Columns-1) + paper.Width,
		FinalHeightMM: stepH*float64(config.Rows-1) + paper.Height,
		PageWidthPx:   pageWpx,
		PageHeightPx:  pageHpx,
		StepWidthPx:   stepWpx,
		StepHeightPx:  stepHpx,
		FinalWidthPx:  finalWpx,
		FinalHeightPx: finalHpx,
		OverlapXPx:    overlapXPx,
		OverlapYPx:    overlapYPx,
		Pages:         config.Columns * config.Rows,
	}, nil
}

func (l Layout) TileOriginPx(row, col int) (x, y int) {
	return col * l.StepWidthPx, row * l.StepHeightPx
}

func (l Layout) TileName(row, col int) string {
	return fmt.Sprintf("Hoja %02d - F%d C%d", row*l.Config.Columns+col+1, row+1, col+1)
}
