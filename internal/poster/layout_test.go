package poster

import "testing"

func TestLayoutUsesPhysicalPosterFormula(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Paper = "a4"
	cfg.Columns = 3
	cfg.Rows = 2
	cfg.OverlapMM = 10
	cfg.DPI = 100
	layout, err := NewLayout(cfg)
	if err != nil {
		t.Fatal(err)
	}
	wantW := 3*210.0 - 2*10.0
	wantH := 2*297.0 - 1*10.0
	if layout.FinalWidthMM != wantW || layout.FinalHeightMM != wantH {
		t.Fatalf("tamaño final incorrecto: %.2fx%.2f, esperado %.2fx%.2f", layout.FinalWidthMM, layout.FinalHeightMM, wantW, wantH)
	}
}

func TestLandscapeSwapsPaperDimensions(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Orientation = "landscape"
	layout, err := NewLayout(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if layout.PageWidthMM != 297 || layout.PageHeightMM != 210 {
		t.Fatalf("orientación horizontal no aplicada: %.1fx%.1f", layout.PageWidthMM, layout.PageHeightMM)
	}
}

func TestInvalidPageCount(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Columns = 11
	if _, err := NewLayout(cfg); err == nil {
		t.Fatal("se esperaba error por columnas inválidas")
	}
}
