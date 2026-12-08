package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewHandlerRoutes(t *testing.T) {
	sampleHTML := []byte("<!doctype html><html><head><title>GridLogic</title></head><body>ok</body></html>")
	h := newHandler(sampleHTML, "1.2.3")

	for _, path := range []string{"/", "/index.html"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("GET %s Content-Type = %q, want text/html", path, ct)
		}
		if rec.Body.String() != string(sampleHTML) {
			t.Fatalf("GET %s body mismatch", path)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health status = %d, want 200", rec.Code)
	}
	var payload healthPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode /api/health JSON: %v", err)
	}
	if payload.App != "gridlogic" || payload.Mode != "portable" || payload.Version != "1.2.3" {
		t.Fatalf("unexpected health payload: %+v", payload)
	}

	reqFav := httptest.NewRequest(http.MethodGet, "/favicon.svg", nil)
	recFav := httptest.NewRecorder()
	h.ServeHTTP(recFav, reqFav)
	if recFav.Code != http.StatusOK {
		t.Fatalf("GET /favicon.svg status = %d, want 200", recFav.Code)
	}
	if ct := recFav.Header().Get("Content-Type"); !strings.Contains(ct, "image/svg+xml") {
		t.Fatalf("GET /favicon.svg Content-Type = %q, want image/svg+xml", ct)
	}

	req404 := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("GET /nonexistent status = %d, want 404", rec404.Code)
	}
}

func TestCheckExistingInstance(t *testing.T) {
	srv := httptest.NewServer(newHandler([]byte("<html></html>"), "1.0.0"))
	defer srv.Close()

	if !checkExistingInstance(srv.URL) {
		t.Fatalf("expected checkExistingInstance(%q) to return true", srv.URL)
	}

	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"app":"other"}`))
	}))
	defer otherSrv.Close()

	if checkExistingInstance(otherSrv.URL) {
		t.Fatalf("expected checkExistingInstance(%q) to return false for non-gridlogic app", otherSrv.URL)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()

	if checkExistingInstance("http://" + closedAddr) {
		t.Fatalf("expected checkExistingInstance to return false on closed port")
	}
}

func TestLoadIndexHTMLCustomAndError(t *testing.T) {
	dir := t.TempDir()
	custom := filepath.Join(dir, "index.html")
	want := "<html><title>GridLogic</title></html>"
	if err := os.WriteFile(custom, []byte(want), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := loadIndexHTML(custom)
	if err != nil {
		t.Fatalf("loadIndexHTML(%q) failed: %v", custom, err)
	}
	if string(got) != want {
		t.Fatalf("got %q, want %q", string(got), want)
	}

	if _, err := loadIndexHTML(filepath.Join(dir, "missing.html")); err == nil {
		t.Fatalf("expected error for missing custom --dist file")
	}
}

func TestListenWithFallback(t *testing.T) {
	// 1. Free port succeeds directly
	res, err := listenWithFallback("127.0.0.1", 0, false)
	if err != nil {
		t.Fatalf("free port listen failed: %v", err)
	}
	_ = res.listener.Close()

	// 2. Port held by running GridLogic instance detects existing instance
	gridSrv := httptest.NewServer(newHandler([]byte("<html></html>"), "1.0.0"))
	defer gridSrv.Close()
	gridPort := gridSrv.Listener.Addr().(*net.TCPAddr).Port

	resExisting, err := listenWithFallback("127.0.0.1", gridPort, false)
	if err != nil {
		t.Fatalf("existing GridLogic detection failed: %v", err)
	}
	if !resExisting.alreadyRunning || resExisting.existingURL == "" {
		t.Fatalf("expected alreadyRunning=true, got %+v", resExisting)
	}

	// 3. Port held by unrelated service falls back to ephemeral port when portExplicit=false
	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer otherSrv.Close()
	otherPort := otherSrv.Listener.Addr().(*net.TCPAddr).Port

	resFallback, err := listenWithFallback("127.0.0.1", otherPort, false)
	if err != nil {
		t.Fatalf("ephemeral fallback failed: %v", err)
	}
	defer resFallback.listener.Close()
	if !resFallback.fallbackPort || resFallback.alreadyRunning {
		t.Fatalf("expected fallbackPort=true, got %+v", resFallback)
	}

	// 4. Explicit busy port held by unrelated service returns an error
	if _, err := listenWithFallback("127.0.0.1", otherPort, true); err == nil {
		t.Fatalf("expected error when explicit port is busy with non-GridLogic service")
	}
}
