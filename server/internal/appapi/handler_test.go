package appapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAppAPIConfigAndLocationsAndJobs(t *testing.T) {
	h := NewHandler(nil, nil)

	// 1. GET /api/app/config returns 8 languages & feature flags
	reqCfg := httptest.NewRequest(http.MethodGet, "/api/app/config", nil)
	rrCfg := httptest.NewRecorder()
	h.HandleConfig(rrCfg, reqCfg)
	if rrCfg.Code != http.StatusOK {
		t.Fatalf("Expected 200 for config, got %d", rrCfg.Code)
	}
	var cfgResp struct {
		Success bool `json:"success"`
		Data    struct {
			AppName   string              `json:"appName"`
			Languages []map[string]string `json:"languages"`
			Features  map[string]bool     `json:"features"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rrCfg.Body.Bytes(), &cfgResp); err != nil {
		t.Fatalf("Failed to decode config JSON: %v", err)
	}
	if cfgResp.Data.AppName != "TN24" || len(cfgResp.Data.Languages) != 8 {
		t.Errorf("Unexpected config payload: app=%s langs=%d", cfgResp.Data.AppName, len(cfgResp.Data.Languages))
	}
	if !cfgResp.Data.Features["dislikes"] || !cfgResp.Data.Features["comments"] {
		t.Errorf("Expected likes/dislikes/comments enabled in features")
	}

	// 2. GET /api/app/locations?q=625 returns Madurai PIN matches
	reqLoc := httptest.NewRequest(http.MethodGet, "/api/app/locations?q=625", nil)
	rrLoc := httptest.NewRecorder()
	h.HandleLocations(rrLoc, reqLoc)
	if rrLoc.Code != http.StatusOK {
		t.Fatalf("Expected 200 for locations, got %d", rrLoc.Code)
	}
	var locResp struct {
		Data []LocationItem `json:"data"`
	}
	if err := json.Unmarshal(rrLoc.Body.Bytes(), &locResp); err != nil {
		t.Fatalf("Failed to decode locations JSON: %v", err)
	}
	if len(locResp.Data) < 3 {
		t.Errorf("Expected at least 3 Madurai 625xxx matches, got %d", len(locResp.Data))
	}

	// 3. GET /api/app/jobs returns default TN jobs
	reqJobs := httptest.NewRequest(http.MethodGet, "/api/app/jobs", nil)
	rrJobs := httptest.NewRecorder()
	h.HandleJobs(rrJobs, reqJobs)
	if rrJobs.Code != http.StatusOK {
		t.Fatalf("Expected 200 for jobs, got %d", rrJobs.Code)
	}
	var jobsResp struct {
		Data []JobItem `json:"data"`
	}
	if err := json.Unmarshal(rrJobs.Body.Bytes(), &jobsResp); err != nil {
		t.Fatalf("Failed to decode jobs JSON: %v", err)
	}
	if len(jobsResp.Data) == 0 {
		t.Errorf("Expected non-empty default jobs list")
	}

	// 4. POST /api/app/feedback validation
	badFB, _ := json.Marshal(map[string]interface{}{"rating": 9, "message": ""})
	reqFB := httptest.NewRequest(http.MethodPost, "/api/app/feedback", bytes.NewReader(badFB))
	rrFB := httptest.NewRecorder()
	h.HandleFeedback(rrFB, reqFB)
	if rrFB.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for invalid feedback rating, got %d", rrFB.Code)
	}

	// 5. POST /api/app/articles/post validation
	badArt, _ := json.Marshal(map[string]string{"title": "", "summary": "Hello"})
	reqArt := httptest.NewRequest(http.MethodPost, "/api/app/articles/post", bytes.NewReader(badArt))
	rrArt := httptest.NewRecorder()
	h.HandlePostArticle(rrArt, reqArt)
	if rrArt.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for missing article title, got %d", rrArt.Code)
	}

	// 6. POST /api/app/cms/reports/resolve validation
	badRes, _ := json.Marshal(map[string]string{"type": "unknown", "id": "123"})
	reqRes := httptest.NewRequest(http.MethodPost, "/api/app/cms/reports/resolve", bytes.NewReader(badRes))
	rrRes := httptest.NewRecorder()
	h.HandleCMSResolveReport(rrRes, reqRes)
	if rrRes.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for invalid report type, got %d", rrRes.Code)
	}
}
