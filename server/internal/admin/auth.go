package admin

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	AdminSessionCookieName = "tn24_admin_session"
	AdminSessionDuration   = 24 * time.Hour

	RoleAdmin    = "admin"
	RoleReviewer = "reviewer"
	RoleReporter = "reporter"
)

// NormalizeRole restricts role strings to supported RBAC levels.
func NormalizeRole(role string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin:
		return RoleAdmin, true
	case RoleReviewer:
		return RoleReviewer, true
	case RoleReporter:
		return RoleReporter, true
	default:
		return "", false
	}
}

// RolePermissions returns the permission flags granted to each RBAC level.
func RolePermissions(role string) map[string]bool {
	switch role {
	case RoleAdmin:
		return map[string]bool{
			"manageUsers":    true,
			"manageRoles":    true,
			"manageAds":      true,
			"manageSettings": true,
			"manageCron":     true,
			"approveContent": true,
			"rejectContent":  true,
			"deleteContent":  true,
			"resolveReports": true,
			"submitContent":  true,
			"viewAnalytics":  true,
		}
	case RoleReviewer:
		return map[string]bool{
			"manageUsers":    false,
			"manageRoles":    false,
			"manageAds":      false,
			"manageSettings": false,
			"manageCron":     false,
			"approveContent": true,
			"rejectContent":  true,
			"deleteContent":  false,
			"resolveReports": true,
			"submitContent":  true,
			"viewAnalytics":  true,
		}
	case RoleReporter:
		return map[string]bool{
			"manageUsers":    false,
			"manageRoles":    false,
			"manageAds":      false,
			"manageSettings": false,
			"manageCron":     false,
			"approveContent": false,
			"rejectContent":  false,
			"deleteContent":  false,
			"resolveReports": false,
			"submitContent":  true,
			"viewAnalytics":  false,
		}
	default:
		return map[string]bool{}
	}
}

// GenerateAdminSession creates an HMAC-SHA256 signed session token (defaults to admin role).
func GenerateAdminSession(username, secret string) string {
	return GenerateRoleSession(username, RoleAdmin, secret)
}

// GenerateRoleSession creates an HMAC-SHA256 signed session token encoding username and RBAC role.
func GenerateRoleSession(username, role, secret string) string {
	normRole, ok := NormalizeRole(role)
	if !ok {
		normRole = RoleReporter
	}
	exp := time.Now().Add(AdminSessionDuration).Unix()
	payload := fmt.Sprintf("%s|%s:%d", username, normRole, exp)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	tokenRaw := fmt.Sprintf("%s:%s", payload, sig)
	return base64.URLEncoding.EncodeToString([]byte(tokenRaw))
}

// ValidateAdminSession verifies token signature and expiration, returning username.
func ValidateAdminSession(tokenStr, secret string) (string, bool) {
	username, _, ok := ValidateRoleSession(tokenStr, secret)
	return username, ok
}

// ValidateRoleSession verifies token signature & expiration and returns username + role.
// Supports legacy `username:exp:sig` tokens (treated as `admin`) and new `username|role:exp:sig` tokens.
func ValidateRoleSession(tokenStr, secret string) (string, string, bool) {
	if tokenStr == "" {
		return "", "", false
	}
	rawBytes, err := base64.URLEncoding.DecodeString(tokenStr)
	if err != nil {
		return "", "", false
	}
	parts := strings.Split(string(rawBytes), ":")
	if len(parts) != 3 {
		return "", "", false
	}
	userField := parts[0]
	expStr := parts[1]
	sig := parts[2]

	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", "", false
	}

	payload := fmt.Sprintf("%s:%d", userField, exp)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expectedSig := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(sig), []byte(expectedSig)) {
		return "", "", false
	}

	username := userField
	role := RoleAdmin
	if idx := strings.Index(userField, "|"); idx >= 0 {
		username = userField[:idx]
		if parsedRole, ok := NormalizeRole(userField[idx+1:]); ok {
			role = parsedRole
		}
	}
	return username, role, true
}

// CheckAdminAuth extracts and validates session from cookie or header.
func (h *Handler) CheckAdminAuth(r *http.Request) (string, bool) {
	username, _, ok := h.CheckAdminAuthWithRole(r)
	return username, ok
}

// CheckAdminAuthWithRole extracts username and RBAC role from cookie or Bearer header.
func (h *Handler) CheckAdminAuthWithRole(r *http.Request) (string, string, bool) {
	cookie, err := r.Cookie(AdminSessionCookieName)
	if err == nil && cookie.Value != "" {
		if username, role, ok := ValidateRoleSession(cookie.Value, h.cfg.JWTSecret); ok {
			return username, role, true
		}
	}
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if username, role, ok := ValidateRoleSession(token, h.cfg.JWTSecret); ok {
			return username, role, true
		}
	}
	return "", "", false
}

// HandleLogin renders login page on GET, handles verification against root admin or cms_users on POST.
func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if _, ok := h.CheckAdminAuth(r); ok {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(RenderLoginPage("")))
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		contentType := r.Header.Get("Content-Type")
		if strings.Contains(contentType, "application/json") {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error":   "Invalid JSON request",
				})
				return
			}
		} else {
			_ = r.ParseForm()
			req.Username = r.FormValue("username")
			req.Password = r.FormValue("password")
		}

		expectedUser := strings.TrimSpace(h.cfg.AdminUsername)
		if expectedUser == "" {
			expectedUser = "admin"
		}
		expectedPass := strings.TrimSpace(h.cfg.AdminPassword)
		if expectedPass == "" {
			expectedPass = "tn24admin"
		}

		reqUser := strings.TrimSpace(req.Username)
		reqPass := strings.TrimSpace(req.Password)

		authenticated := false
		userRole := RoleAdmin

		// 1. Check root configured admin credentials
		if reqUser == expectedUser && reqPass == expectedPass {
			authenticated = true
			userRole = RoleAdmin
		}

		// 2. Check RBAC cms_users table (admin, reviewer, reporter)
		if !authenticated && h.conn != nil && reqUser != "" && reqPass != "" {
			var hash, dbRole string
			var isActive bool
			err := h.conn.QueryRow(r.Context(), `
				SELECT password_hash, role, is_active
				FROM cms_users
				WHERE LOWER(username) = LOWER($1) OR LOWER(email) = LOWER($1)
				LIMIT 1
			`, reqUser).Scan(&hash, &dbRole, &isActive)
			if err == nil && isActive && bcrypt.CompareHashAndPassword([]byte(hash), []byte(reqPass)) == nil {
				if norm, ok := NormalizeRole(dbRole); ok {
					authenticated = true
					userRole = norm
				}
			}
		}

		if !authenticated {
			if strings.Contains(contentType, "application/json") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error":   "Invalid username or password",
				})
			} else {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(RenderLoginPage("தவறான பயனர் பெயர் அல்லது கடவுச்சொல் (Invalid username or password)")))
			}
			return
		}

		// Success: generate role-aware session
		token := GenerateRoleSession(reqUser, userRole, h.cfg.JWTSecret)
		http.SetCookie(w, &http.Cookie{
			Name:     AdminSessionCookieName,
			Value:    token,
			Path:     "/",
			Expires:  time.Now().Add(AdminSessionDuration),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			Secure:   r.TLS != nil,
		})

		if strings.Contains(contentType, "application/json") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success":     true,
				"username":    reqUser,
				"role":        userRole,
				"permissions": RolePermissions(userRole),
				"redirect":    "/admin",
			})
		} else {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
		}
		return
	}

	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// HandleLogout clears the admin session cookie and redirects to login
func (h *Handler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     AdminSessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":  true,
			"redirect": "/admin/login",
		})
		return
	}

	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// RequireAuth wraps CMS HTTP handlers to ensure valid authentication (any CMS role).
func (h *Handler) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/admin/login" || path == "/admin/logout" || path == "/admin/api/maps/svg" {
			next(w, r)
			return
		}

		username, role, ok := h.CheckAdminAuthWithRole(r)
		if !ok {
			if strings.HasPrefix(path, "/admin/api/") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error":   "Unauthorized. Please login at /admin/login",
				})
				return
			}
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}

		r.Header.Set("X-Admin-User", username)
		r.Header.Set("X-Admin-Role", role)
		next(w, r)
	}
}

// RequireRole enforces strict RBAC level checks for admin / reviewer / reporter routes.
func (h *Handler) RequireRole(allowedRoles []string, next http.HandlerFunc) http.HandlerFunc {
	allowedSet := make(map[string]bool, len(allowedRoles))
	for _, r := range allowedRoles {
		allowedSet[strings.ToLower(r)] = true
	}

	return h.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		role := strings.ToLower(r.Header.Get("X-Admin-Role"))
		if !allowedSet[role] {
			if strings.HasPrefix(r.URL.Path, "/admin/api/") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"success": false,
					"error":   fmt.Sprintf("Forbidden: role '%s' does not have permission for this action", role),
				})
				return
			}
			http.Error(w, "Forbidden: insufficient role permissions", http.StatusForbidden)
			return
		}
		next(w, r)
	})
}
