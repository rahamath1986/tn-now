package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestIDMiddleware(t *testing.T) {
	// Simple handler that reads request ID from context
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := GetRequestID(r.Context())
		if reqID == "" {
			t.Error("RequestID was not injected in context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	respHeader := rr.Header().Get("X-Request-ID")
	if respHeader == "" {
		t.Error("X-Request-ID header was not written to response")
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	// Handler that explicitly triggers a panic
	handler := Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("intentional crash test")
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()

	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", rr.Code)
	}

	body := rr.Body.String()
	if !strings.Contains(body, "Internal Server Error") {
		t.Errorf("Expected response body to be formatted JSON error, got %s", body)
	}
}

func TestCORSMiddleware(t *testing.T) {
	allowedOrigins := []string{"http://example.com"}
	handler := CORS(allowedOrigins)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Match origin
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
		t.Errorf("Expected Access-Control-Allow-Origin to match, got %s", rr.Header().Get("Access-Control-Allow-Origin"))
	}

	// Mismatched origin
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://malicious.com")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("Expected Access-Control-Allow-Origin to be empty, got %s", rr.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCompressMiddleware(t *testing.T) {
	payload := strings.Repeat("TN24 Tamil Nadu News 24x7 Live Coverage — ", 200)
	handler := Compress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(payload))
	}))

	// 1. With Accept-Encoding: gzip -> compressed response
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected Content-Encoding: gzip, got %q", rr.Header().Get("Content-Encoding"))
	}
	if !strings.Contains(rr.Header().Get("Vary"), "Accept-Encoding") {
		t.Errorf("expected Vary: Accept-Encoding header")
	}
	if rr.Body.Len() >= len(payload)/2 {
		t.Errorf("expected compressed payload (< %d bytes), got %d bytes", len(payload)/2, rr.Body.Len())
	}

	gr, err := gzip.NewReader(rr.Body)
	if err != nil {
		t.Fatalf("failed to read gzip body: %v", err)
	}
	defer gr.Close()
	decompressed, err := io.ReadAll(gr)
	if err != nil || string(decompressed) != payload {
		t.Errorf("decompressed payload mismatch")
	}

	// 2. Binary image (image/jpeg) -> should NOT be gzipped
	imgHandler := Compress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write([]byte("raw-jpeg-bytes"))
	}))
	reqImg := httptest.NewRequest(http.MethodGet, "/assets/brand/tn24-profile.jpg", nil)
	reqImg.Header.Set("Accept-Encoding", "gzip")
	rrImg := httptest.NewRecorder()
	imgHandler.ServeHTTP(rrImg, reqImg)
	if rrImg.Header().Get("Content-Encoding") != "" {
		t.Errorf("expected binary image/jpeg not to be gzip-encoded, got %q", rrImg.Header().Get("Content-Encoding"))
	}
}
