package main

import (
	"io/fs"
	"strings"
	"testing"
)

func TestLoadAssetsFallsBackToEmbeddedUI(t *testing.T) {
	assets, source := loadAssets("/ruta/que/no/existe")
	if !strings.Contains(source, "embebida") {
		t.Fatalf("se esperaba UI embebida, recibido: %s", source)
	}
	data, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		t.Fatalf("index embebido no disponible: %v", err)
	}
	if !strings.Contains(string(data), "Poster Splitter") {
		t.Fatalf("index embebido inesperado")
	}
}

func TestPublicURL(t *testing.T) {
	cases := map[string]string{
		":8080":          "http://localhost:8080",
		"0.0.0.0:8080":   "http://localhost:8080",
		"127.0.0.1:9090": "http://127.0.0.1:9090",
	}
	for input, want := range cases {
		if got := publicURL(input); got != want {
			t.Fatalf("publicURL(%q) = %q, esperado %q", input, got, want)
		}
	}
}
