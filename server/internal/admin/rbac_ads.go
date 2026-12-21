package admin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

const adUploadsDir = "./data/ad_uploads"

type CMSUserDTO struct {
	ID          string          `json:"id"`
	Username    string          `json:"username"`
	Email       string          `json:"email"`
	DisplayName string          `json:"displayName"`
	Role        string          `json:"role"`
	District    string          `json:"district"`
	IsActive    bool            `json:"isActive"`
	Permissions map[string]bool `json:"permissions"`
	CreatedAt   time.Time       `json:"createdAt"`
}

type InFeedAdDTO struct {
	ID                  string    `json:"id"`
	Title               string    `json:"title"`
	Advertiser          string    `json:"advertiser"`
	ImageURL            string    `json:"imageUrl"`
	ImageWidth          int       `json:"imageWidth"`
	ImageHeight         int       `json:"imageHeight"`
	AspectPreset        string    `json:"aspectPreset"`
	InsertAfterPosition int       `json:"insertAfterPosition"`
	RepeatEvery         int       `json:"repeatEvery"`
	TargetURL           string    `json:"targetUrl"`
	CTALabel            string    `json:"ctaLabel"`
	DistrictFilter      string    `json:"districtFilter"`
	IsActive            bool      `json:"isActive"`
	Impressions         int64     `json:"impressions"`
	Clicks              int64     `json:"clicks"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

// EnsureRBACAndAdsSchema creates cms_users & app_infeed_ads tables automatically on startup.
func (h *Handler) EnsureRBACAndAdsSchema(ctx context.Context) error {
	if h.conn == nil {
		return nil
	}
	_, err := h.conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS cms_users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			username VARCHAR(80) UNIQUE NOT NULL,
			email VARCHAR(160) NOT NULL DEFAULT '',
			display_name VARCHAR(140) NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL,
			role VARCHAR(24) NOT NULL DEFAULT 'reporter' CHECK (role IN ('admin', 'reviewer', 'reporter')),
			district VARCHAR(120) NOT NULL DEFAULT 'Tamil Nadu',
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_cms_users_role ON cms_users (role, is_active);

		CREATE TABLE IF NOT EXISTS app_infeed_ads (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(200) NOT NULL,
			advertiser VARCHAR(160) NOT NULL DEFAULT 'Sponsored',
			image_url TEXT NOT NULL,
			image_width INT NOT NULL DEFAULT 1080,
			image_height INT NOT NULL DEFAULT 1920,
			aspect_preset VARCHAR(32) NOT NULL DEFAULT 'full_post',
			insert_after_position INT NOT NULL DEFAULT 2 CHECK (insert_after_position >= 1),
			repeat_every INT NOT NULL DEFAULT 0 CHECK (repeat_every >= 0),
			target_url TEXT NOT NULL DEFAULT '',
			cta_label VARCHAR(60) NOT NULL DEFAULT 'Learn More',
			district_filter VARCHAR(120) NOT NULL DEFAULT '',
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			impressions BIGINT NOT NULL DEFAULT 0,
			clicks BIGINT NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_app_infeed_ads_active ON app_infeed_ads (is_active, insert_after_position ASC);
	`)
	return err
}

// RegisterRBACAndAdsRoutes wires pages, RBAC APIs, and In-Feed Ad APIs.
func (h *Handler) RegisterRBACAndAdsRoutes(mux *http.ServeMux) {
	// Dedicated CMS HTML Pages
	mux.HandleFunc("/admin/roles", h.RequireRole([]string{RoleAdmin}, h.HandleRolesPage))
	mux.HandleFunc("/admin/ads", h.RequireRole([]string{RoleAdmin, RoleReviewer}, h.HandleInFeedAdsPage))

	// Session / Current Role info
	mux.HandleFunc("/admin/api/me", h.RequireAuth(h.HandleGetCurrentUser))

	// RBAC User Management APIs (Admin only)
	mux.HandleFunc("/admin/api/users", h.RequireRole([]string{RoleAdmin}, h.HandleCMSUsers))
	mux.HandleFunc("/admin/api/users/update", h.RequireRole([]string{RoleAdmin}, h.HandleUpdateCMSUser))
	mux.HandleFunc("/admin/api/users/delete", h.RequireRole([]string{RoleAdmin}, h.HandleDeleteCMSUser))

	// In-Feed Mobile Ads APIs
	mux.HandleFunc("/admin/api/ads", h.RequireRole([]string{RoleAdmin, RoleReviewer}, h.HandleAdminAds))
	mux.HandleFunc("/admin/api/ads/update", h.RequireRole([]string{RoleAdmin}, h.HandleUpdateInFeedAd))
	mux.HandleFunc("/admin/api/ads/delete", h.RequireRole([]string{RoleAdmin}, h.HandleDeleteInFeedAd))
	mux.HandleFunc("/admin/api/ads/upload", h.RequireRole([]string{RoleAdmin}, h.HandleUploadAdImage))

	// Public uploaded ad image serving & Mobile App Ads feed
	mux.HandleFunc("/uploads/ads/", h.HandleServeUploadedAdImage)
	mux.HandleFunc("/api/app/ads", h.HandlePublicInFeedAds)
	mux.HandleFunc("/api/app/ads/track", h.HandleTrackInFeedAd)
}

func (h *Handler) HandleRolesPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	_, _ = w.Write([]byte(RenderRolesManagementPage(r.Header.Get("X-Admin-User"), r.Header.Get("X-Admin-Role"))))
}

func (h *Handler) HandleInFeedAdsPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	_, _ = w.Write([]byte(RenderInFeedAdsPage(r.Header.Get("X-Admin-User"), r.Header.Get("X-Admin-Role"))))
}

func (h *Handler) HandleGetCurrentUser(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("X-Admin-User")
	role := r.Header.Get("X-Admin-Role")
	if role == "" {
		role = RoleAdmin
	}
	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"username":    username,
		"role":        role,
		"permissions": RolePermissions(role),
	}, "Session profile loaded")
}

// ── RBAC User Management ──

func (h *Handler) HandleCMSUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if h.conn == nil {
			writeSuccess(w, http.StatusOK, []CMSUserDTO{}, "Users loaded")
			return
		}
		rows, err := h.conn.Query(r.Context(), `
			SELECT id::text, username, email, display_name, role, district, is_active, created_at
			FROM cms_users
			ORDER BY
				CASE role WHEN 'admin' THEN 1 WHEN 'reviewer' THEN 2 ELSE 3 END,
				created_at DESC
		`)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to load CMS users")
			return
		}
		defer rows.Close()

		users := make([]CMSUserDTO, 0)
		for rows.Next() {
			var u CMSUserDTO
			if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role, &u.District, &u.IsActive, &u.CreatedAt); err == nil {
				u.Permissions = RolePermissions(u.Role)
				users = append(users, u)
			}
		}
		writeSuccess(w, http.StatusOK, users, "CMS users retrieved")

	case http.MethodPost:
		var req struct {
			Username    string `json:"username"`
			Email       string `json:"email"`
			DisplayName string `json:"displayName"`
			Password    string `json:"password"`
			Role        string `json:"role"`
			District    string `json:"district"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
		req.Username = strings.TrimSpace(req.Username)
		req.Password = strings.TrimSpace(req.Password)
		normRole, ok := NormalizeRole(req.Role)
		if req.Username == "" || len(req.Password) < 6 || !ok {
			writeError(w, http.StatusUnprocessableEntity, "username, password (min 6 chars), and valid role (admin|reviewer|reporter) are required")
			return
		}
		if strings.TrimSpace(req.DisplayName) == "" {
			req.DisplayName = req.Username
		}
		if strings.TrimSpace(req.District) == "" {
			req.District = "Tamil Nadu"
		}
		if h.conn == nil {
			writeError(w, http.StatusServiceUnavailable, "Database unavailable")
			return
		}

		hashBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to hash password")
			return
		}

		var u CMSUserDTO
		err = h.conn.QueryRow(r.Context(), `
			INSERT INTO cms_users (username, email, display_name, password_hash, role, district, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, TRUE)
			RETURNING id::text, username, email, display_name, role, district, is_active, created_at
		`, req.Username, strings.TrimSpace(req.Email), strings.TrimSpace(req.DisplayName), string(hashBytes), normRole, strings.TrimSpace(req.District)).Scan(
			&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role, &u.District, &u.IsActive, &u.CreatedAt,
		)
		if err != nil {
			slog.Error("Failed to create CMS user", slog.String("error", err.Error()))
			writeError(w, http.StatusConflict, "Could not create user (username may already exist)")
			return
		}
		u.Permissions = RolePermissions(u.Role)
		writeSuccess(w, http.StatusCreated, u, "CMS user created")

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) HandleUpdateCMSUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req struct {
		ID       string `json:"id"`
		Role     string `json:"role"`
		District string `json:"district"`
		IsActive *bool  `json:"isActive"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.ID) == "" {
		writeError(w, http.StatusUnprocessableEntity, "id is required")
		return
	}
	normRole, ok := NormalizeRole(req.Role)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "valid role (admin|reviewer|reporter) is required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	activeVal := true
	if req.IsActive != nil {
		activeVal = *req.IsActive
	}
	if strings.TrimSpace(req.District) == "" {
		req.District = "Tamil Nadu"
	}

	ctx := r.Context()
	if strings.TrimSpace(req.Password) != "" {
		if len(strings.TrimSpace(req.Password)) < 6 {
			writeError(w, http.StatusUnprocessableEntity, "password must be at least 6 characters")
			return
		}
		hashBytes, err := bcrypt.GenerateFromPassword([]byte(strings.TrimSpace(req.Password)), bcrypt.DefaultCost)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to hash password")
			return
		}
		_, err = h.conn.Exec(ctx, `
			UPDATE cms_users
			SET role = $2, district = $3, is_active = $4, password_hash = $5, updated_at = NOW()
			WHERE id::text = $1
		`, req.ID, normRole, req.District, activeVal, string(hashBytes))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update user")
			return
		}
	} else {
		_, err := h.conn.Exec(ctx, `
			UPDATE cms_users
			SET role = $2, district = $3, is_active = $4, updated_at = NOW()
			WHERE id::text = $1
		`, req.ID, normRole, req.District, activeVal)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update user")
			return
		}
	}

	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"id":          req.ID,
		"role":        normRole,
		"isActive":    activeVal,
		"permissions": RolePermissions(normRole),
	}, "User role and status updated")
}

func (h *Handler) HandleDeleteCMSUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		var req struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		id = strings.TrimSpace(req.ID)
	}
	if id == "" {
		writeError(w, http.StatusUnprocessableEntity, "id is required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	if _, err := h.conn.Exec(r.Context(), `DELETE FROM cms_users WHERE id::text = $1`, id); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]string{"id": id}, "CMS user deleted")
}

// ── In-Feed Mobile Ads Management ──

func (h *Handler) HandleAdminAds(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ads, err := h.listInFeedAds(r.Context(), false, "")
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to load in-feed ads")
			return
		}
		writeSuccess(w, http.StatusOK, ads, "In-feed ads retrieved")

	case http.MethodPost:
		if r.Header.Get("X-Admin-Role") != RoleAdmin {
			writeError(w, http.StatusForbidden, "Forbidden: only admin can create in-feed ads")
			return
		}
		var req struct {
			Title               string `json:"title"`
			Advertiser          string `json:"advertiser"`
			ImageURL            string `json:"imageUrl"`
			ImageWidth          int    `json:"imageWidth"`
			ImageHeight         int    `json:"imageHeight"`
			AspectPreset        string `json:"aspectPreset"`
			InsertAfterPosition int    `json:"insertAfterPosition"`
			RepeatEvery         int    `json:"repeatEvery"`
			TargetURL           string `json:"targetUrl"`
			CTALabel            string `json:"ctaLabel"`
			DistrictFilter      string `json:"districtFilter"`
			IsActive            *bool  `json:"isActive"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
		req.Title = strings.TrimSpace(req.Title)
		req.ImageURL = strings.TrimSpace(req.ImageURL)
		if req.Title == "" || req.ImageURL == "" {
			writeError(w, http.StatusUnprocessableEntity, "title and imageUrl are required")
			return
		}
		if req.InsertAfterPosition < 1 {
			writeError(w, http.StatusUnprocessableEntity, "insertAfterPosition must be >= 1 (e.g. 2 shows after 2 post swipes)")
			return
		}
		if req.RepeatEvery < 0 {
			req.RepeatEvery = 0
		}
		if req.ImageWidth <= 0 {
			req.ImageWidth = 1080
		}
		if req.ImageHeight <= 0 {
			req.ImageHeight = 1920
		}
		if strings.TrimSpace(req.AspectPreset) == "" {
			req.AspectPreset = "full_post"
		}
		if strings.TrimSpace(req.Advertiser) == "" {
			req.Advertiser = "Sponsored"
		}
		if strings.TrimSpace(req.CTALabel) == "" {
			req.CTALabel = "Learn More"
		}
		active := true
		if req.IsActive != nil {
			active = *req.IsActive
		}
		if h.conn == nil {
			writeError(w, http.StatusServiceUnavailable, "Database unavailable")
			return
		}

		var ad InFeedAdDTO
		err := h.conn.QueryRow(r.Context(), `
			INSERT INTO app_infeed_ads (
				title, advertiser, image_url, image_width, image_height, aspect_preset,
				insert_after_position, repeat_every, target_url, cta_label, district_filter, is_active
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			RETURNING id::text, title, advertiser, image_url, image_width, image_height, aspect_preset,
				insert_after_position, repeat_every, target_url, cta_label, district_filter, is_active,
				impressions, clicks, created_at, updated_at
		`, req.Title, req.Advertiser, req.ImageURL, req.ImageWidth, req.ImageHeight, req.AspectPreset,
			req.InsertAfterPosition, req.RepeatEvery, strings.TrimSpace(req.TargetURL), req.CTALabel,
			strings.TrimSpace(req.DistrictFilter), active,
		).Scan(
			&ad.ID, &ad.Title, &ad.Advertiser, &ad.ImageURL, &ad.ImageWidth, &ad.ImageHeight, &ad.AspectPreset,
			&ad.InsertAfterPosition, &ad.RepeatEvery, &ad.TargetURL, &ad.CTALabel, &ad.DistrictFilter, &ad.IsActive,
			&ad.Impressions, &ad.Clicks, &ad.CreatedAt, &ad.UpdatedAt,
		)
		if err != nil {
			slog.Error("Failed to create in-feed ad", slog.String("error", err.Error()))
			writeError(w, http.StatusInternalServerError, "Failed to create in-feed ad")
			return
		}
		writeSuccess(w, http.StatusCreated, ad, "In-feed ad created")

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) HandleUpdateInFeedAd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req struct {
		ID                  string `json:"id"`
		Title               string `json:"title"`
		Advertiser          string `json:"advertiser"`
		ImageURL            string `json:"imageUrl"`
		ImageWidth          int    `json:"imageWidth"`
		ImageHeight         int    `json:"imageHeight"`
		AspectPreset        string `json:"aspectPreset"`
		InsertAfterPosition int    `json:"insertAfterPosition"`
		RepeatEvery         int    `json:"repeatEvery"`
		TargetURL           string `json:"targetUrl"`
		CTALabel            string `json:"ctaLabel"`
		DistrictFilter      string `json:"districtFilter"`
		IsActive            *bool  `json:"isActive"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.ID) == "" {
		writeError(w, http.StatusUnprocessableEntity, "id is required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	// Quick toggle mode when only id + isActive are passed
	if req.Title == "" && req.ImageURL == "" && req.IsActive != nil {
		if _, err := h.conn.Exec(r.Context(), `
			UPDATE app_infeed_ads SET is_active = $2, updated_at = NOW() WHERE id::text = $1
		`, req.ID, *req.IsActive); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to update ad status")
			return
		}
		writeSuccess(w, http.StatusOK, map[string]interface{}{"id": req.ID, "isActive": *req.IsActive}, "Ad status updated")
		return
	}

	if req.InsertAfterPosition < 1 {
		req.InsertAfterPosition = 2
	}
	if req.ImageWidth <= 0 {
		req.ImageWidth = 1080
	}
	if req.ImageHeight <= 0 {
		req.ImageHeight = 1920
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	_, err := h.conn.Exec(r.Context(), `
		UPDATE app_infeed_ads
		SET title=$2, advertiser=$3, image_url=$4, image_width=$5, image_height=$6,
			aspect_preset=$7, insert_after_position=$8, repeat_every=$9, target_url=$10,
			cta_label=$11, district_filter=$12, is_active=$13, updated_at=NOW()
		WHERE id::text = $1
	`, req.ID, req.Title, req.Advertiser, req.ImageURL, req.ImageWidth, req.ImageHeight,
		req.AspectPreset, req.InsertAfterPosition, req.RepeatEvery, req.TargetURL,
		req.CTALabel, req.DistrictFilter, active,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update ad")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]string{"id": req.ID}, "In-feed ad updated")
}

func (h *Handler) HandleDeleteInFeedAd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		var req struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		id = strings.TrimSpace(req.ID)
	}
	if id == "" {
		writeError(w, http.StatusUnprocessableEntity, "id is required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	if _, err := h.conn.Exec(r.Context(), `DELETE FROM app_infeed_ads WHERE id::text = $1`, id); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to delete ad")
		return
	}
	writeSuccess(w, http.StatusOK, map[string]string{"id": id}, "In-feed ad deleted")
}

func (h *Handler) HandleUploadAdImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid multipart upload or file > 8MB")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		file, header, err = r.FormFile("file")
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "Missing image file")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, 6<<20))
	if err != nil || len(data) == 0 {
		writeError(w, http.StatusBadRequest, "Failed to read uploaded image")
		return
	}

	mimeType := http.DetectContentType(data)
	if !strings.HasPrefix(mimeType, "image/") {
		writeError(w, http.StatusUnprocessableEntity, "Uploaded file must be an image (PNG, JPG, WebP, GIF)")
		return
	}

	ext := ".jpg"
	switch mimeType {
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	case "image/gif":
		ext = ".gif"
	}
	filename := fmt.Sprintf("ad_%d_%s%s", time.Now().UnixNano(), sanitizeFilename(header.Filename), ext)

	if s3Cfg, ok := loadNeonS3ConfigFromEnv(); ok {
		objectKey := "ads/" + filename
		publicURL, s3Err := uploadToNeonObjectStorage(r.Context(), s3Cfg, objectKey, data, mimeType, nil)
		if s3Err == nil {
			writeSuccess(w, http.StatusOK, map[string]interface{}{
				"imageUrl": publicURL,
				"storage":  "neon_object_storage",
				"bucket":   s3Cfg.Bucket,
				"key":      objectKey,
				"mimeType": mimeType,
				"size":     len(data),
			}, "Ad image uploaded to Neon Object Storage")
			return
		}
		slog.Warn("Neon Object Storage upload failed; falling back to local storage",
			slog.String("bucket", s3Cfg.Bucket),
			slog.String("key", objectKey),
			slog.String("error", s3Err.Error()),
		)
	}

	if mkErr := os.MkdirAll(adUploadsDir, 0o755); mkErr == nil {
		outPath := filepath.Join(adUploadsDir, filename)
		if wErr := os.WriteFile(outPath, data, 0o644); wErr == nil {
			writeSuccess(w, http.StatusOK, map[string]interface{}{
				"imageUrl": "/uploads/ads/" + filename,
				"storage":  "local",
				"mimeType": mimeType,
				"size":     len(data),
			}, "Ad image uploaded")
			return
		}
	}

	// Fallback data URI when ephemeral filesystem isn't writable
	encoded := base64.StdEncoding.EncodeToString(data)
	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"imageUrl": fmt.Sprintf("data:%s;base64,%s", mimeType, encoded),
		"storage":  "inline",
		"mimeType": mimeType,
		"size":     len(data),
	}, "Ad image encoded")
}

func (h *Handler) HandleServeUploadedAdImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := filepath.Base(strings.TrimPrefix(r.URL.Path, "/uploads/ads/"))
	if name == "" || name == "." || name == ".." {
		http.NotFound(w, r)
		return
	}
	fullPath := filepath.Join(adUploadsDir, name)
	http.ServeFile(w, r, fullPath)
}

func (h *Handler) HandlePublicInFeedAds(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	district := strings.TrimSpace(r.URL.Query().Get("district"))
	if h.conn == nil {
		writeSuccess(w, http.StatusOK, []InFeedAdDTO{}, "In-feed ads loaded")
		return
	}
	ads, err := h.listInFeedAds(r.Context(), true, district)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load active ads")
		return
	}
	writeSuccess(w, http.StatusOK, ads, "Active in-feed ads retrieved")
}

func (h *Handler) HandleTrackInFeedAd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req struct {
		AdID  string `json:"adId"`
		Event string `json:"event"` // 'impression' | 'click'
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if strings.TrimSpace(req.AdID) == "" || (req.Event != "impression" && req.Event != "click") {
		writeError(w, http.StatusUnprocessableEntity, "adId and event ('impression'|'click') are required")
		return
	}
	if h.conn != nil {
		var u pgtype.UUID
		if u.Scan(req.AdID) == nil && u.Valid {
			if req.Event == "click" {
				_, _ = h.conn.Exec(r.Context(), `UPDATE app_infeed_ads SET clicks = clicks + 1 WHERE id = $1`, u)
			} else {
				_, _ = h.conn.Exec(r.Context(), `UPDATE app_infeed_ads SET impressions = impressions + 1 WHERE id = $1`, u)
			}
		}
	}
	writeSuccess(w, http.StatusOK, map[string]string{
		"adId":  req.AdID,
		"event": req.Event,
	}, "Ad event recorded")
}

func (h *Handler) listInFeedAds(ctx context.Context, activeOnly bool, district string) ([]InFeedAdDTO, error) {
	if h.conn == nil {
		return []InFeedAdDTO{}, nil
	}
	where := "WHERE 1=1"
	args := []interface{}{}
	if activeOnly {
		where += " AND is_active = TRUE"
	}
	if district != "" {
		args = append(args, "%"+district+"%")
		where += fmt.Sprintf(" AND (district_filter = '' OR district_filter ILIKE $%d)", len(args))
	}
	query := fmt.Sprintf(`
		SELECT id::text, title, advertiser, image_url, image_width, image_height, aspect_preset,
			insert_after_position, repeat_every, target_url, cta_label, district_filter, is_active,
			impressions, clicks, created_at, updated_at
		FROM app_infeed_ads
		%s
		ORDER BY insert_after_position ASC, created_at DESC
	`, where)

	rows, err := h.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ads := make([]InFeedAdDTO, 0)
	for rows.Next() {
		var ad InFeedAdDTO
		if scanErr := rows.Scan(
			&ad.ID, &ad.Title, &ad.Advertiser, &ad.ImageURL, &ad.ImageWidth, &ad.ImageHeight, &ad.AspectPreset,
			&ad.InsertAfterPosition, &ad.RepeatEvery, &ad.TargetURL, &ad.CTALabel, &ad.DistrictFilter, &ad.IsActive,
			&ad.Impressions, &ad.Clicks, &ad.CreatedAt, &ad.UpdatedAt,
		); scanErr == nil {
			ads = append(ads, ad)
		}
	}
	return ads, nil
}

func writeSuccess(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    data,
		"message": message,
		"errors":  []interface{}{},
	})
}

func sanitizeFilename(name string) string {
	base := filepath.Base(name)
	if dot := strings.LastIndex(base, "."); dot > 0 {
		base = base[:dot]
	}
	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if len(out) > 28 {
		out = out[:28]
	}
	if out == "" {
		return "creative"
	}
	return out
}
