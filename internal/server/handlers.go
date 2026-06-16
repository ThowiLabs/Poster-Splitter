package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"os"
	"poster-splitter/internal/poster"
	"strconv"
	"strings"
)

const (
	maxUploadBytes = 25 << 20
	maxMemoryForm  = 4 << 20
)

type App struct {
	Store  *SessionStore
	Assets fs.FS
}

type uploadResponse struct {
	OK        bool   `json:"ok"`
	Message   string `json:"message,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Format    string `json:"format,omitempty"`
	Bytes     int64  `json:"bytes,omitempty"`
	ExpiresIn int    `json:"expiresIn,omitempty"`
}

type previewResponse struct {
	OK      bool          `json:"ok"`
	Message string        `json:"message,omitempty"`
	Layout  poster.Layout `json:"layout,omitempty"`
}

type generateResponse struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

func New(assets fs.FS) *App {
	return &App{Store: NewSessionStore(), Assets: assets}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	assets := http.FileServer(http.FS(a.Assets))
	mux.Handle("/static/", http.StripPrefix("/static/", assets))
	mux.HandleFunc("/", a.index)
	mux.HandleFunc("/healthz", a.health)
	mux.HandleFunc("/api/upload", a.upload)
	mux.HandleFunc("/api/preview", a.preview)
	mux.HandleFunc("/api/generate", a.generate)
	return securityHeaders(mux)
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := fs.ReadFile(a.Assets, "index.html")
	if err != nil {
		http.Error(w, "No se pudo cargar la interfaz web.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (a *App) upload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, uploadResponse{OK: false, Message: "Método no permitido."})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+1024)
	if err := r.ParseMultipartForm(maxMemoryForm); err != nil {
		writeJSON(w, http.StatusBadRequest, uploadResponse{OK: false, Message: "La imagen supera el límite de 25 MB o el formulario es inválido."})
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, uploadResponse{OK: false, Message: "No se recibió ninguna imagen."})
		return
	}
	defer file.Close()

	img, format, size, err := decodeUploadedImage(file, header)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, uploadResponse{OK: false, Message: err.Error()})
		return
	}
	bounds := img.Bounds()
	megaPixels := bounds.Dx() * bounds.Dy()
	if megaPixels > poster.MaxMegaPixels*1_000_000 {
		writeJSON(w, http.StatusBadRequest, uploadResponse{OK: false, Message: fmt.Sprintf("La imagen es demasiado grande al descomprimirse; máximo %d megapíxeles.", poster.MaxMegaPixels)})
		return
	}

	sess, err := a.Store.Put(img, format, size)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, uploadResponse{OK: false, Message: "No se pudo crear la sesión temporal."})
		return
	}

	writeJSON(w, http.StatusOK, uploadResponse{
		OK:        true,
		SessionID: sess.ID,
		Width:     sess.Width,
		Height:    sess.Height,
		Format:    sess.Format,
		Bytes:     sess.Bytes,
		ExpiresIn: int(sessionTTL.Seconds()),
	})
}

func (a *App) preview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, previewResponse{OK: false, Message: "Método no permitido."})
		return
	}
	cfg, err := parseConfigFromValues(r.URL.Query().Get)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, previewResponse{OK: false, Message: err.Error()})
		return
	}
	layout, err := poster.NewLayout(cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, previewResponse{OK: false, Message: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, previewResponse{OK: true, Layout: layout})
}

func (a *App) generate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, generateResponse{OK: false, Message: "Método no permitido."})
		return
	}
	if err := r.ParseMultipartForm(maxMemoryForm); err != nil {
		writeJSON(w, http.StatusBadRequest, generateResponse{OK: false, Message: "Formulario inválido."})
		return
	}
	sessionID := strings.TrimSpace(r.FormValue("sessionId"))
	if sessionID == "" {
		writeJSON(w, http.StatusBadRequest, generateResponse{OK: false, Message: "Primero sube una imagen."})
		return
	}
	sess, ok := a.Store.Get(sessionID)
	if !ok {
		writeJSON(w, http.StatusBadRequest, generateResponse{OK: false, Message: "La sesión expiró. Sube la imagen de nuevo."})
		return
	}
	cfg, err := parseConfigFromValues(r.FormValue)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, generateResponse{OK: false, Message: err.Error()})
		return
	}

	tmp, err := os.CreateTemp("", "poster-splitter-*.pdf")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, generateResponse{OK: false, Message: "No se pudo crear el PDF temporal."})
		return
	}
	defer os.Remove(tmp.Name())
	layout, err := poster.GeneratePDF(tmp, sess.Image, cfg)
	if closeErr := tmp.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, generateResponse{OK: false, Message: "No se pudo generar el PDF: " + err.Error()})
		return
	}

	filename := fmt.Sprintf("poster_%s_%dx%d_%ddpi.pdf", cfg.Paper, cfg.Columns, cfg.Rows, cfg.DPI)
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("X-Poster-Pages", strconv.Itoa(layout.Pages))
	http.ServeFile(w, r, tmp.Name())
}

func decodeUploadedImage(file multipart.File, header *multipart.FileHeader) (image.Image, string, int64, error) {
	name := strings.ToLower(header.Filename)
	if !(strings.HasSuffix(name, ".jpg") || strings.HasSuffix(name, ".jpeg") || strings.HasSuffix(name, ".png")) {
		return nil, "", 0, fmt.Errorf("solo se aceptan imágenes JPG o PNG")
	}
	limited := io.LimitReader(file, maxUploadBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, "", 0, fmt.Errorf("no se pudo leer la imagen")
	}
	if len(data) > maxUploadBytes {
		return nil, "", 0, fmt.Errorf("la imagen supera el límite de 25 MB")
	}
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", 0, fmt.Errorf("archivo inválido; sube un JPG o PNG real")
	}
	if format != "jpeg" && format != "png" {
		return nil, "", 0, fmt.Errorf("formato no soportado: %s", format)
	}
	return img, format, int64(len(data)), nil
}

func parseConfigFromValues(get func(string) string) (poster.Config, error) {
	cfg := poster.DefaultConfig()
	if v := strings.TrimSpace(get("paper")); v != "" {
		cfg.Paper = v
	}
	if v := strings.TrimSpace(get("orientation")); v != "" {
		cfg.Orientation = v
	}
	if v := strings.TrimSpace(get("columns")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("columnas inválidas")
		}
		cfg.Columns = n
	}
	if v := strings.TrimSpace(get("rows")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("filas inválidas")
		}
		cfg.Rows = n
	}
	if v := strings.TrimSpace(get("overlapMm")); v != "" {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return cfg, fmt.Errorf("solapamiento inválido")
		}
		cfg.OverlapMM = n
	}
	if v := strings.TrimSpace(get("dpi")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("DPI inválido")
		}
		cfg.DPI = n
	}
	if v := strings.TrimSpace(get("quality")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("calidad inválida")
		}
		cfg.Quality = n
	}
	if v := strings.TrimSpace(get("guides")); v != "" {
		cfg.Guides = v == "1" || v == "true" || v == "on"
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
