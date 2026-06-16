package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"poster-splitter/internal/server"
	"strings"
	"syscall"
	"time"
)

//go:embed static/index.html static/css/app.css static/js/app.js
var embeddedAssets embed.FS

func main() {
	addr := flag.String("addr", ":8080", "dirección HTTP")
	staticDir := flag.String("static", "static", "carpeta opcional de archivos estáticos; si no existe se usa UI embebida")
	healthcheck := flag.Bool("healthcheck", false, "verifica /healthz y termina")
	flag.Parse()

	if *healthcheck {
		if err := runHealthcheck(*addr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	assets, source := loadAssets(*staticDir)
	app := server.New(assets)
	stopJanitor := make(chan struct{})
	app.Store.StartJanitor(stopJanitor)
	defer close(stopJanitor)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      15 * time.Minute,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Poster Splitter iniciado en %s (%s)", publicURL(*addr), source)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("servidor detenido por error: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("apagado forzado: %v", err)
	} else {
		log.Println("servidor apagado correctamente")
	}
}

func loadAssets(staticDir string) (fs.FS, string) {
	if staticDir != "" {
		indexPath := staticDir + string(os.PathSeparator) + "index.html"
		if info, err := os.Stat(indexPath); err == nil && !info.IsDir() {
			return os.DirFS(staticDir), "UI externa: " + staticDir
		}
	}

	assets, err := fs.Sub(embeddedAssets, "static")
	if err != nil {
		log.Fatalf("no se pudo cargar la UI embebida: %v", err)
	}
	return assets, "UI embebida"
}

func publicURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "http://localhost" + addr
	}
	if strings.HasPrefix(addr, "0.0.0.0:") || strings.HasPrefix(addr, "[::]:") {
		parts := strings.Split(addr, ":")
		return "http://localhost:" + parts[len(parts)-1]
	}
	return "http://" + addr
}

func runHealthcheck(addr string) error {
	url := publicURL(addr) + "/healthz"
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck falló: HTTP %d", resp.StatusCode)
	}
	return nil
}
