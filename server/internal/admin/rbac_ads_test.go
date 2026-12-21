package admin

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
