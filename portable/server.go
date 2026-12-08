package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const gridLogicFaviconSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none">
  <rect width="24" height="24" rx="5" fill="#0d1016"/>
  <rect x="3.5" y="3.5" width="7.5" height="7.5" rx="1.8" fill="#E8ECF2"/>
  <rect x="13" y="3.5" width="7.5" height="7.5" rx="1.8" fill="#E09132"/>
  <rect x="3.5" y="13" width="17" height="7.5" rx="1.8" stroke="#7A8699" stroke-width="1.5"/>
  <line x1="7" y1="16.75" x2="14" y2="16.75" stroke="#E8ECF2" stroke-width="1.5" stroke-linecap="round"/>
  <circle cx="17" cy="16.75" r="1.1" fill="#45B384"/>
</svg>`

type healthPayload struct {
	App     string `json:"app"`
	Mode    string `json:"mode"`
	Version string `json:"version"`
}

func newHandler(indexHTML []byte, ver string) http.Handler {
	mux := http.NewServeMux()

	serveIndex := func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(indexHTML)
		}
	}

	mux.HandleFunc("/", serveIndex)
	mux.HandleFunc("/index.html", serveIndex)

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(healthPayload{
				App:     "gridlogic",
				Mode:    "portable",
				Version: ver,
			})
		}
	})

	mux.HandleFunc("/favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(gridLogicFaviconSVG))
		}
	})

	return mux
}

func checkExistingInstance(baseURL string) bool {
	client := &http.Client{Timeout: 350 * time.Millisecond}
	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var payload healthPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false
	}
	return payload.App == "gridlogic"
}
