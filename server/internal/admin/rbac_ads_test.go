package admin

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"tn-now/server/internal/config"
)

func TestRBACRolesAndPermissions(t *testing.T) {
	secret := "test-secret-key-123"

	// 1. Role session round-trip preserves admin / reviewer / reporter
	for _, role := range []string{RoleAdmin, RoleReviewer, RoleReporter} {
		tok := GenerateRoleSession("user_"+role, role, secret)
		u, r, ok := ValidateRoleSession(tok, secret)
		if !ok || u != "user_"+role || r != role {
			t.Fatalf("expected valid session for %s, got ok=%v u=%s r=%s", role, ok, u, r)
		}
	}

	// 2. Permission separation checks
	if !RolePermissions(RoleAdmin)["manageUsers"] || !RolePermissions(RoleAdmin)["manageAds"] {
		t.Errorf("admin must manage users and ads")
	}
	revPerms := RolePermissions(RoleReviewer)
	if !revPerms["approveContent"] || !revPerms["resolveReports"] || revPerms["manageUsers"] || revPerms["manageAds"] {
		t.Errorf("reviewer permissions mismatch: %+v", revPerms)
	}
	repPerms := RolePermissions(RoleReporter)
	if !repPerms["submitContent"] || repPerms["approveContent"] || repPerms["deleteContent"] || repPerms["manageAds"] {
		t.Errorf("reporter permissions mismatch: %+v", repPerms)
	}

	// 3. RequireRole blocks reporter from admin-only endpoints with 403
	h := &Handler{cfg: &config.Config{JWTSecret: secret}}
	protected := h.RequireRole([]string{RoleAdmin}, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	reporterTok := GenerateRoleSession("ravi", RoleReporter, secret)
	req := httptest.NewRequest(http.MethodGet, "/admin/api/users", nil)
	req.Header.Set("Authorization", "Bearer "+reporterTok)
	rr := httptest.NewRecorder()
	protected(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Errorf("expected 403 for reporter accessing admin endpoint, got %d", rr.Code)
	}

	adminTok := GenerateRoleSession("boss", RoleAdmin, secret)
	req2 := httptest.NewRequest(http.MethodGet, "/admin/api/users", nil)
	req2.Header.Set("Authorization", "Bearer "+adminTok)
	rr2 := httptest.NewRecorder()
	protected(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Errorf("expected 200 for admin accessing admin endpoint, got %d", rr2.Code)
	}

	// 4. Reviewer allowed to view /admin/ads page, denied creating ads via POST
	revTok := GenerateRoleSession("meera", RoleReviewer, secret)
	reqAdsPage := httptest.NewRequest(http.MethodGet, "/admin/ads", nil)
	reqAdsPage.Header.Set("X-Admin-User", "meera")
	reqAdsPage.Header.Set("X-Admin-Role", RoleReviewer)
	rrAdsPage := httptest.NewRecorder()
	h.HandleInFeedAdsPage(rrAdsPage, reqAdsPage)
	if rrAdsPage.Code != http.StatusOK || !strings.Contains(rrAdsPage.Body.String(), "In-Feed Post Ads") {
		t.Errorf("expected ads HTML page for reviewer, got %d", rrAdsPage.Code)
	}

	adBody, _ := json.Marshal(map[string]interface{}{
		"title":               "Test Ad",
		"imageUrl":            "https://example.com/ad.png",
		"insertAfterPosition": 2,
	})
	reqCreateAd := httptest.NewRequest(http.MethodPost, "/admin/api/ads", bytes.NewReader(adBody))
	reqCreateAd.Header.Set("X-Admin-Role", RoleReviewer)
	reqCreateAd.Header.Set("Authorization", "Bearer "+revTok)
	rrCreateAd := httptest.NewRecorder()
	h.HandleAdminAds(rrCreateAd, reqCreateAd)
	if rrCreateAd.Code != http.StatusForbidden {
		t.Errorf("expected 403 for reviewer creating ad, got %d", rrCreateAd.Code)
	}

	// 5. Roles HTML page renders all 3 role levels
	reqRoles := httptest.NewRequest(http.MethodGet, "/admin/roles", nil)
	reqRoles.Header.Set("X-Admin-User", "boss")
	reqRoles.Header.Set("X-Admin-Role", RoleAdmin)
	rrRoles := httptest.NewRecorder()
	h.HandleRolesPage(rrRoles, reqRoles)
	bodyStr := rrRoles.Body.String()
	if rrRoles.Code != http.StatusOK || !strings.Contains(bodyStr, "Reporter") || !strings.Contains(bodyStr, "Reviewer") {
		t.Errorf("expected roles HTML page with all 3 roles")
	}

	// 6. Ad tracking validation
	reqTrackBad := httptest.NewRequest(http.MethodPost, "/api/app/ads/track", bytes.NewReader([]byte(`{"adId":"","event":"bad"}`)))
	rrTrackBad := httptest.NewRecorder()
	h.HandleTrackInFeedAd(rrTrackBad, reqTrackBad)
	if rrTrackBad.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected 422 for invalid ad track event, got %d", rrTrackBad.Code)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestHandleUploadAdImageNeonObjectStorage(t *testing.T) {
	// Minimal valid 1x1 PNG header + bytes recognized by http.DetectContentType
	pngData := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89,
	}

	var gotMethod, gotHost, gotPath, gotContentType, gotCacheControl, gotAuth, gotHash, gotDate string
	var gotBody []byte

	origClient := neonS3HTTPClient
	neonS3HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotMethod = r.Method
			gotHost = r.URL.Host
			gotPath = r.URL.Path
			gotContentType = r.Header.Get("Content-Type")
			gotCacheControl = r.Header.Get("Cache-Control")
			gotAuth = r.Header.Get("Authorization")
			gotHash = r.Header.Get("x-amz-content-sha256")
			gotDate = r.Header.Get("x-amz-date")
			gotBody, _ = io.ReadAll(r.Body)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	defer func() { neonS3HTTPClient = origClient }()

	const mockEndpoint = "https://storage.ap-southeast-1.neon.tech"
	t.Setenv("AWS_ENDPOINT_URL_S3", mockEndpoint)
	t.Setenv("AWS_ACCESS_KEY_ID", "test-ak")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-sk")
	t.Setenv("AWS_REGION", "ap-southeast-1")
	t.Setenv("NEON_AD_BUCKET", "")
	t.Setenv("NEON_AD_PUBLIC_BASE_URL", "")

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "promo_banner.png")
	if err != nil {
		t.Fatalf("create multipart form file: %v", err)
	}
	_, _ = part.Write(pngData)
	_ = writer.Close()

	h := &Handler{cfg: &config.Config{JWTSecret: "test-secret"}}
	req := httptest.NewRequest(http.MethodPost, "/admin/api/ads/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rr := httptest.NewRecorder()

	h.HandleUploadAdImage(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if gotMethod != http.MethodPut || gotHost != "storage.ap-southeast-1.neon.tech" {
		t.Errorf("expected PUT to Neon Object Storage, got %s %s", gotMethod, gotHost)
	}
	if !strings.HasPrefix(gotPath, "/ad-uploads/ads/ad_") || !strings.HasSuffix(gotPath, ".png") {
		t.Errorf("unexpected path-style S3 path: %s", gotPath)
	}
	if gotContentType != "image/png" {
		t.Errorf("expected image/png, got %s", gotContentType)
	}
	if gotCacheControl != "public, max-age=31536000, immutable" {
		t.Errorf("unexpected Cache-Control: %s", gotCacheControl)
	}
	if gotHash != sha256Hex(pngData) {
		t.Errorf("payload sha256 mismatch: got %s", gotHash)
	}
	if gotDate == "" || !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=test-ak/") ||
		!strings.Contains(gotAuth, "/ap-southeast-1/s3/aws4_request, SignedHeaders=cache-control;content-type;host;x-amz-content-sha256;x-amz-date, Signature=") {
		t.Errorf("invalid SigV4 Authorization header: %s", gotAuth)
	}
	if !bytes.Equal(gotBody, pngData) {
		t.Errorf("uploaded body bytes did not match original PNG")
	}

	var resp struct {
		Success bool `json:"success"`
		Data    struct {
			ImageURL string `json:"imageUrl"`
			Storage  string `json:"storage"`
			Bucket   string `json:"bucket"`
			Key      string `json:"key"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !resp.Success || resp.Data.Storage != "neon_object_storage" || resp.Data.Bucket != "ad-uploads" {
		t.Errorf("unexpected upload response: %+v", resp)
	}
	if resp.Data.ImageURL != mockEndpoint+gotPath {
		t.Errorf("expected imageUrl %s, got %s", mockEndpoint+gotPath, resp.Data.ImageURL)
	}
}

func TestHandleUploadAdImageNeonS3FallbackOnError(t *testing.T) {
	pngData := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}

	origClient := neonS3HTTPClient
	neonS3HTTPClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(strings.NewReader("upstream error")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	defer func() { neonS3HTTPClient = origClient }()

	t.Setenv("AWS_ENDPOINT_URL_S3", "https://storage.ap-southeast-1.neon.tech")
	t.Setenv("AWS_ACCESS_KEY_ID", "test-ak")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test-sk")

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreateFormFile("image", "fallback.png")
	_, _ = part.Write(pngData)
	_ = writer.Close()

	h := &Handler{cfg: &config.Config{JWTSecret: "test-secret"}}
	req := httptest.NewRequest(http.MethodPost, "/admin/api/ads/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rr := httptest.NewRecorder()

	h.HandleUploadAdImage(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 fallback, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Data struct {
			ImageURL string `json:"imageUrl"`
			Storage  string `json:"storage"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Data.Storage != "local" || !strings.HasPrefix(resp.Data.ImageURL, "/uploads/ads/") {
		t.Errorf("expected local fallback, got %+v", resp.Data)
	}
	// Clean up test artifact
	_ = os.Remove(filepath.Join(adUploadsDir, filepath.Base(resp.Data.ImageURL)))
}

// TestLiveNeonObjectStorageUpload runs an opt-in live upload + anonymous public GET
// against Neon Object Storage when RUN_LIVE_NEON_S3_TEST=1 and AWS_* env vars are set.
func TestLiveNeonObjectStorageUpload(t *testing.T) {
	if os.Getenv("RUN_LIVE_NEON_S3_TEST") != "1" {
		t.Skip("set RUN_LIVE_NEON_S3_TEST=1 to run live Neon Object Storage smoke test")
	}
	cfg, ok := loadNeonS3ConfigFromEnv()
	if !ok {
		t.Fatal("Neon S3 env vars (AWS_ENDPOINT_URL_S3, AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY) are not set")
	}

	pngData := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89,
	}

	publicURL, err := uploadToNeonObjectStorage(t.Context(), cfg, "ads/smoke_test_pixel.png", pngData, "image/png", nil)
	if err != nil {
		t.Fatalf("live upload failed: %v", err)
	}

	resp, err := http.Get(publicURL)
	if err != nil {
		t.Fatalf("public GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on public GET, got %d", resp.StatusCode)
	}
	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read public GET body: %v", err)
	}
	if !bytes.Equal(got, pngData) {
		t.Fatalf("downloaded bytes mismatch: got %d bytes, want %d", len(got), len(pngData))
	}
	t.Logf("Live Neon Object Storage upload & public GET succeeded: %s (Content-Type=%s, Cache-Control=%s)",
		publicURL, resp.Header.Get("Content-Type"), resp.Header.Get("Cache-Control"))
}
