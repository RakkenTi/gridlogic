package main

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed all:assets
var embeddedAssets embed.FS

func loadIndexHTML(customPath string) ([]byte, error) {
	if customPath != "" {
		data, err := os.ReadFile(customPath)
		if err != nil {
			return nil, fmt.Errorf("read --dist file %q: %w", customPath, err)
		}
		if len(data) == 0 {
			return nil, fmt.Errorf("--dist file %q is empty", customPath)
		}
		return data, nil
	}

	if data, err := embeddedAssets.ReadFile("assets/index.html"); err == nil && len(data) > 0 {
		return data, nil
	}

	// Development fallback when running directly via `go run` after `npm run build`.
	devCandidates := []string{
		filepath.Join("dist", "index.html"),
		filepath.Join("..", "dist", "index.html"),
	}
	for _, candidate := range devCandidates {
		if data, err := os.ReadFile(candidate); err == nil && len(data) > 0 {
			return data, nil
		}
	}

	return nil, errors.New("embedded index.html not found; build via `npm run build:portable` or pass --dist path/to/dist/index.html")
}
