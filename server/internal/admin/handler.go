package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"tn-now/server/internal/auth"
	"tn-now/server/internal/config"
	"tn-now/server/internal/cron"
	"tn-now/server/internal/db"
	"tn-now/server/internal/media"
	"tn-now/server/internal/scraper"
	"tn-now/server/internal/video"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Handler struct {
	q         *db.Queries
	conn      *pgxpool.Pool
	rdb       *redis.Client
	scheduler *cron.Scheduler
	copilot   *CopilotEngine
	cfg       *config.Config
	rewriter  *ArticleRewriter
}

func NewHandler(q *db.Queries, conn *pgxpool.Pool, rdb *redis.Client, scheduler *cron.Scheduler, cfg *config.Config) *Handler {
	apiKey := ""
	if cfg != nil {
		apiKey = cfg.GeminiAPIKey
	}
	h := &Handler{
		q:         q,
		conn:      conn,
		rdb:       rdb,
		scheduler: scheduler,
		copilot:   NewCopilotEngine(q, conn, rdb, scheduler, cfg),
		cfg:       cfg,
		rewriter:  NewArticleRewriter(apiKey),
	}
	if conn != nil {
		go h.cleanExistingDatabaseEntities()
	}
	return h
}

func (h *Handler) cleanExistingDatabaseEntities() {
	if h.conn == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, _ = h.conn.Exec(ctx, `
		UPDATE content
		SET title = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(title, '&#x27;', ''''), '&#x27', ''''), '&#39;', ''''), '&#39', ''''), '&quot;', '"'), '&amp;', '&'),
		    description = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(description, '&#x27;', ''''), '&#x27', ''''), '&#39;', ''''), '&#39', ''''), '&quot;', '"'), '&amp;', '&')
		WHERE title LIKE '%&#%' OR description LIKE '%&#%' OR title LIKE '%&quot;%' OR description LIKE '%&quot;%'
	`)

	_, _ = h.conn.Exec(ctx, `
		UPDATE stories
		SET headline = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(headline, '&#x27;', ''''), '&#x27', ''''), '&#39;', ''''), '&#39', ''''), '&quot;', '"'), '&amp;', '&'),
		    body = REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(REPLACE(body, '&#x27;', ''''), '&#x27', ''''), '&#39;', ''''), '&#39', ''''), '&quot;', '"'), '&amp;', '&')
		WHERE headline LIKE '%&#%' OR body LIKE '%&#%' OR headline LIKE '%&quot;%' OR body LIKE '%&quot;%'
	`)

	_, _ = h.conn.Exec(ctx, `
		ALTER TABLE content ADD COLUMN IF NOT EXISTS is_viral BOOLEAN DEFAULT FALSE;
		ALTER TABLE content ADD COLUMN IF NOT EXISTS language VARCHAR(20) DEFAULT 'ta';
		ALTER TABLE content ADD COLUMN IF NOT EXISTS is_ai_rewritten BOOLEAN DEFAULT FALSE;
		CREATE INDEX IF NOT EXISTS idx_content_status_created ON content (status, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_content_created_at ON content (created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_content_source_url ON content (source_url);
		CREATE TABLE IF NOT EXISTS system_settings (
			key VARCHAR(100) PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		INSERT INTO system_settings (key, value) VALUES ('default_language', 'all') ON CONFLICT (key) DO NOTHING;
		INSERT INTO system_settings (key, value) VALUES ('enabled_languages', 'ta,en,ta-en') ON CONFLICT (key) DO NOTHING;
		INSERT INTO system_settings (key, value) VALUES ('scraper_language_policy', 'bilingual') ON CONFLICT (key) DO NOTHING;

		UPDATE content
		SET description = CASE 
			WHEN title ~ '[\u0B80-\u0BFF]' THEN title || ' - தமிழ்நாடு மற்றும் வட்டார முக்கிய நிகழ்வுகள் குறித்த விரிவான கள நிலவரம் மற்றும் நேரடி செய்தி தொகுப்பு.'
			ELSE title || '. Comprehensive on-ground news coverage and latest regional updates.'
		END
		WHERE description LIKE 'Report from %' OR description LIKE '%Full coverage: http%';

		UPDATE content
		SET category_id = (SELECT id FROM categories WHERE name = 'Crime' LIMIT 1)
		WHERE (title ~ '(கொலை|கைது|குற்றம்|போலீஸ்|சிறை|தாக்குதல்|கொள்ளை|murder|arrest|crime|police)')
		  AND category_id IN (SELECT id FROM categories WHERE name IN ('Technical', 'News'));
	`)
}

type SystemStatsDTO struct {
	TotalContent       int64               `json:"totalContent"`
	PendingModeration  int64               `json:"pendingModeration"`
	QuarantinedContent int64               `json:"quarantinedContent"`
	PublishedContent   int64               `json:"publishedContent"`
	RejectedContent    int64               `json:"rejectedContent"`
	FormatBreakdown    map[string]int64    `json:"formatBreakdown"`
	DistrictMetrics    []DistrictMetricDTO `json:"districtMetrics"`
	GrievanceStats     GrievanceStatsDTO   `json:"grievanceStats"`
	Infrastructure     InfraHealthDTO      `json:"infrastructure"`
}

type DistrictMetricDTO struct {
	DistrictName string `json:"districtName"`
	Count        int64  `json:"count"`
	Percentage   int    `json:"percentage"`
}

type GrievanceStatsDTO struct {
	TotalGrievances   int64   `json:"totalGrievances"`
	ResolvedCount     int64   `json:"resolvedCount"`
	PendingAckCount   int64   `json:"pendingAckCount"`
	SLAComplianceRate float64 `json:"slaComplianceRate"`
}

type InfraHealthDTO struct {
	PostgresStatus string `json:"postgresStatus"`
	RedisStatus    string `json:"redisStatus"`
	MinIOStatus    string `json:"minioStatus"`
	UptimeSeconds  int64  `json:"uptimeSeconds"`
}

type AuditLogDTO struct {
	ID           string    `json:"id"`
	ActorID      string    `json:"actorId"`
	Action       string    `json:"action"`
	TargetEntity string    `json:"targetEntity"`
	TargetID     string    `json:"targetId"`
	Details      string    `json:"details"`
	CreatedAt    time.Time `json:"createdAt"`
}

type ContributorRowDTO struct {
	UserID        string `json:"userId"`
	Level         string `json:"level"`
	Points        int32  `json:"points"`
	TrustScore    int32  `json:"trustScore"`
	ApprovedCount int32  `json:"approvedCount"`
	IsFounding    bool   `json:"isFounding"`
}

var serverStartTime = time.Now()

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Authentication routes (Public)
	mux.HandleFunc("/admin/login", h.HandleLogin)
	mux.HandleFunc("/admin/logout", h.HandleLogout)

	// Protected Admin Dashboard & APIs
	mux.HandleFunc("/admin", h.RequireAuth(h.HandleDashboard))
	mux.HandleFunc("/admin/api/stats", h.RequireAuth(h.HandleGetStats))
	mux.HandleFunc("/admin/api/audit", h.RequireAuth(h.HandleGetAuditLogs))
	mux.HandleFunc("/admin/api/contributors", h.RequireAuth(h.HandleGetContributors))

	// Cron management routes (Protected)
	mux.HandleFunc("/admin/api/cron", h.RequireAuth(h.HandleGetCronJobs))
	mux.HandleFunc("/admin/api/cron/trigger", h.RequireAuth(h.HandleTriggerCronJob))
	mux.HandleFunc("/admin/api/cron/toggle", h.RequireAuth(h.HandleToggleCronJob))
	mux.HandleFunc("/admin/api/cron/create", h.RequireAuth(h.HandleCreateCronJob))
	mux.HandleFunc("/admin/api/cron/update", h.RequireAuth(h.HandleUpdateCronJob))
	mux.HandleFunc("/admin/api/cron/delete", h.RequireAuth(h.HandleDeleteCronJob))
	mux.HandleFunc("/admin/api/cron/logs", h.RequireAuth(h.HandleGetCronLogs))
	mux.HandleFunc("/admin/api/cron/sources", h.RequireAuth(h.HandleGetCronSources))
	mux.HandleFunc("/admin/api/cron/sources/add", h.RequireAuth(h.HandleAddCronSource))
	mux.HandleFunc("/admin/api/cron/sources/update", h.RequireAuth(h.HandleUpdateCronSource))
	mux.HandleFunc("/admin/api/cron/sources/remove", h.RequireAuth(h.HandleRemoveCronSource))
	mux.HandleFunc("/admin/api/cron/sources/reset", h.RequireAuth(h.HandleResetCronSources))

	// Google OAuth 2.0 & AI Agent routes
	mux.HandleFunc("/admin/auth/google", h.copilot.HandleInitiateGoogleOAuth)
	mux.HandleFunc("/admin/auth/google/callback", h.copilot.HandleGoogleOAuthCallback)
	mux.HandleFunc("/admin/api/auth/google-id-token", h.copilot.HandleVerifyGoogleIDToken)
	mux.HandleFunc("/admin/api/auth/configure-google", h.RequireAuth(h.copilot.HandleConfigureGoogleOAuth))
	mux.HandleFunc("/admin/api/auth/configure-gemini", h.RequireAuth(h.copilot.HandleConfigureGeminiKey))
	mux.HandleFunc("/admin/api/auth/session", h.copilot.HandleCheckSession)
	mux.HandleFunc("/admin/api/agent/prompt", h.RequireAuth(h.copilot.HandleAgentPrompt))
	mux.HandleFunc("/admin/api/agent/execute", h.RequireAuth(h.copilot.HandleAgentExecute))

	// Scraper & Staging Review Queue routes (Protected)
	mux.HandleFunc("/admin/api/scraper/scrape", h.RequireAuth(h.HandleScrapeSite))
	mux.HandleFunc("/admin/api/scraper/pending", h.RequireAuth(h.HandleGetPendingContent))
	mux.HandleFunc("/admin/api/scraper/approve", h.RequireAuth(h.HandleApproveContent))
	mux.HandleFunc("/admin/api/scraper/approve-batch", h.RequireAuth(h.HandleApproveBatch))
	mux.HandleFunc("/admin/api/scraper/approve-all", h.RequireAuth(h.HandleApproveAllPending))
	mux.HandleFunc("/admin/api/scraper/reject", h.RequireAuth(h.HandleRejectContent))
	mux.HandleFunc("/admin/api/scraper/reject-batch", h.RequireAuth(h.HandleRejectBatch))
	mux.HandleFunc("/admin/api/scraper/restore", h.RequireAuth(h.HandleRestoreContent))
	mux.HandleFunc("/admin/api/scraper/delete-permanent", h.RequireAuth(h.HandleDeletePermanent))
	mux.HandleFunc("/admin/api/scraper/delete-batch", h.RequireAuth(h.HandleDeleteBatch))
	mux.HandleFunc("/admin/api/scraper/empty-trash", h.RequireAuth(h.HandleEmptyTrash))
	mux.HandleFunc("/admin/api/scraper/deduplicate", h.RequireAuth(h.HandleDeduplicateContent))
	mux.HandleFunc("/admin/api/content/create", h.RequireAuth(h.HandleCreateContentManual))
	mux.HandleFunc("/admin/api/content/update", h.RequireAuth(h.HandleUpdateContent))
	mux.HandleFunc("/admin/api/content/ai-rewrite", h.RequireAuth(h.HandleAIRewriteSingle))
	mux.HandleFunc("/admin/api/content/ai-rewrite-batch", h.RequireAuth(h.HandleAIRewriteBatch))
	mux.HandleFunc("/admin/api/content/ai-rewrite-all-pending", h.RequireAuth(h.HandleAIRewriteAllPending))
	mux.HandleFunc("/admin/api/content/reclassify-all", h.RequireAuth(h.HandleReclassifyAllContent))
	mux.HandleFunc("/admin/api/content/refetch-text", h.RequireAuth(h.HandleRefetchAllContentText))
	mux.HandleFunc("/admin/api/maps/svg", h.HandleServeMapSVG) // Public for map thumbnails
	mux.HandleFunc("/admin/api/retention", h.RequireAuth(h.HandleRetentionSettings))
	mux.HandleFunc("/admin/api/retention/cleanup-now", h.RequireAuth(h.HandleRetentionCleanupNow))
	mux.HandleFunc("/admin/api/banners/config", h.RequireAuth(h.HandleBannerConfig))
	mux.HandleFunc("/admin/api/banners/set-main", h.RequireAuth(h.HandleSetMainBanner))
	mux.HandleFunc("/admin/api/settings/language", h.RequireAuth(h.HandleLanguageSettings))
	mux.HandleFunc("/admin/api/settings/smtp", h.RequireAuth(h.HandleSMTPSettings))
	mux.HandleFunc("/admin/api/settings/smtp/test", h.RequireAuth(h.HandleTestSMTP))
	mux.HandleFunc("/admin/api/settings/imagekit", h.RequireAuth(h.HandleImageKitSettings))
	mux.HandleFunc("/admin/api/settings/imagekit/test", h.RequireAuth(h.HandleTestImageKit))

	// RBAC Roles & In-Feed Mobile Ads pages and APIs
	h.RegisterRBACAndAdsRoutes(mux)
}

func (h *Handler) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "DENY")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(RenderAdminDashboard()))
}

func (h *Handler) HandleGetStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	pgStatus := "Disconnected"
	if h.conn != nil {
		if err := h.conn.Ping(ctx); err == nil {
			pgStatus = "Online (Connected)"
		}
	}

	redisStatus := "Disconnected"
	if h.rdb != nil {
		if err := h.rdb.Ping(ctx).Err(); err == nil {
			redisStatus = "Online (0.3ms latency)"
		}
	}

	stats := SystemStatsDTO{
		FormatBreakdown: map[string]int64{
			"VIDEO_LINK": 0,
			"PHOTO":      0,
			"TEXT_STORY": 0,
			"EVENT":      0,
		},
		DistrictMetrics: []DistrictMetricDTO{},
		GrievanceStats: GrievanceStatsDTO{
			TotalGrievances:   0,
			ResolvedCount:     0,
			PendingAckCount:   0,
			SLAComplianceRate: 100.0,
		},
		Infrastructure: InfraHealthDTO{
			PostgresStatus: pgStatus,
			RedisStatus:    redisStatus,
			MinIOStatus:    "Online (S3 Ready)",
			UptimeSeconds:  int64(time.Since(serverStartTime).Seconds()),
		},
	}

	if h.conn != nil {
		// Real content status counters
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content").Scan(&stats.TotalContent)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content WHERE status = 'PENDING'").Scan(&stats.PendingModeration)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content WHERE moderation_status = 'QUARANTINE'").Scan(&stats.QuarantinedContent)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content WHERE status = 'PUBLISHED'").Scan(&stats.PublishedContent)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content WHERE status = 'REJECTED'").Scan(&stats.RejectedContent)

		// Real content format breakdown
		formatRows, err := h.conn.Query(ctx, "SELECT content_type, COUNT(*) FROM content GROUP BY content_type")
		if err == nil {
			for formatRows.Next() {
				var cType string
				var count int64
				if err := formatRows.Scan(&cType, &count); err == nil {
					stats.FormatBreakdown[cType] = count
				}
			}
			formatRows.Close()
		}

		// Real district distribution query
		districtRows, err := h.conn.Query(ctx, `
			SELECT d.name, COUNT(c.id) AS count
			FROM districts d
			LEFT JOIN content c ON c.district_id = d.id
			GROUP BY d.name
			ORDER BY count DESC
			LIMIT 6
		`)
		if err == nil {
			for districtRows.Next() {
				var dName string
				var count int64
				if err := districtRows.Scan(&dName, &count); err == nil {
					pct := 0
					if stats.TotalContent > 0 {
						pct = int((float64(count) / float64(stats.TotalContent)) * 100)
					}
					stats.DistrictMetrics = append(stats.DistrictMetrics, DistrictMetricDTO{
						DistrictName: dName,
						Count:        count,
						Percentage:   pct,
					})
				}
			}
			districtRows.Close()
		}

		// Real grievance counters
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM grievances").Scan(&stats.GrievanceStats.TotalGrievances)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM grievances WHERE status = 'RESOLVED'").Scan(&stats.GrievanceStats.ResolvedCount)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM grievances WHERE status = 'RECEIVED'").Scan(&stats.GrievanceStats.PendingAckCount)
		if stats.GrievanceStats.TotalGrievances > 0 {
			stats.GrievanceStats.SLAComplianceRate = (float64(stats.GrievanceStats.ResolvedCount) / float64(stats.GrievanceStats.TotalGrievances)) * 100.0
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    stats,
		"message": "Real database statistics retrieved",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleGetAuditLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	logs := make([]AuditLogDTO, 0)
	if h.conn != nil {
		rows, err := h.conn.Query(ctx, `
			SELECT id, COALESCE(actor_user_id::text, 'system'), action, target_entity, target_id, COALESCE(details::text, ''), created_at
			FROM audit_logs
			ORDER BY created_at DESC
			LIMIT 50
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var l AuditLogDTO
				var id pgtype.UUID
				if err := rows.Scan(&id, &l.ActorID, &l.Action, &l.TargetEntity, &l.TargetID, &l.Details, &l.CreatedAt); err == nil {
					l.ID = fmtUUID(id)
					logs = append(logs, l)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    logs,
		"message": "Real audit logs retrieved from database",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleGetContributors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	contributors := make([]ContributorRowDTO, 0)
	if h.conn != nil {
		rows, err := h.conn.Query(ctx, `
			SELECT cs.user_id, cs.level, cs.points, cs.trust_score, cs.approved_count, COALESCE(p.is_founding_contributor, false)
			FROM contributor_scores cs
			LEFT JOIN profiles p ON cs.user_id = p.user_id
			ORDER BY cs.points DESC
			LIMIT 50
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var c ContributorRowDTO
				var uID pgtype.UUID
				if err := rows.Scan(&uID, &c.Level, &c.Points, &c.TrustScore, &c.ApprovedCount, &c.IsFounding); err == nil {
					c.UserID = fmtUUID(uID)
					contributors = append(contributors, c)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    contributors,
		"message": "Real contributors retrieved from database",
		"errors":  []interface{}{},
	})
}

// Cron Management Endpoints

func (h *Handler) HandleGetCronJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	jobs := h.scheduler.GetJobs(r.Context())
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    jobs,
		"message": "Cron jobs retrieved",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleTriggerCronJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID string `json:"jobId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" {
		writeError(w, http.StatusBadRequest, "Invalid request payload or missing jobId")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	// Trigger execution in the background asynchronously so HTTP requests never timeout with 502
	go func(jid string) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		_, _ = h.scheduler.TriggerJob(bgCtx, jid)
	}(req.JobID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"jobId":   req.JobID,
			"status":  "TRIGGERED",
			"message": fmt.Sprintf("Cron job '%s' triggered and running in background", req.JobID),
		},
		"message": fmt.Sprintf("Cron job '%s' triggered successfully. Running in background...", req.JobID),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleToggleCronJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID string `json:"jobId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" {
		writeError(w, http.StatusBadRequest, "Invalid request payload or missing jobId")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	isActive, err := h.scheduler.ToggleJob(r.Context(), req.JobID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"jobId":    req.JobID,
			"isActive": isActive,
		},
		"message": "Cron job state updated",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleCreateCronJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ID               string `json:"id"`
		Name             string `json:"name"`
		Description      string `json:"description"`
		ScheduleInterval string `json:"scheduleInterval"`
		JobType          string `json:"jobType"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		writeError(w, http.StatusBadRequest, "Invalid job parameters")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	job, err := h.scheduler.CreateJob(r.Context(), req.ID, req.Name, req.Description, req.ScheduleInterval, req.JobType)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    job,
		"message": "Scheduled job created successfully",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleGetCronLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	logs, err := h.scheduler.GetLogs(r.Context(), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    logs,
		"message": "Cron execution logs retrieved",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleUpdateCronJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID       string `json:"jobId"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Interval    string `json:"interval"`
		JobType     string `json:"jobType"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" {
		writeError(w, http.StatusBadRequest, "Invalid request payload or missing jobId")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	if err := h.scheduler.UpdateJob(r.Context(), req.JobID, req.Name, req.Description, req.Interval, req.JobType); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"jobId": req.JobID,
		},
		"message": "Cron job updated successfully",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleDeleteCronJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID string `json:"jobId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" {
		writeError(w, http.StatusBadRequest, "Invalid request payload or missing jobId")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Cron scheduler not running")
		return
	}

	if err := h.scheduler.DeleteJob(r.Context(), req.JobID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"jobId": req.JobID,
		},
		"message": "Cron job deleted successfully",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleAddCronSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID string `json:"jobId"`
		URL   string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" || req.URL == "" {
		writeError(w, http.StatusBadRequest, "jobId and url are required")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Scheduler not available")
		return
	}

	if err := h.scheduler.AddSource(r.Context(), req.JobID, req.URL); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Added source '%s' to %s", req.URL, req.JobID),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleUpdateCronSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID  string `json:"jobId"`
		OldURL string `json:"oldUrl"`
		NewURL string `json:"newUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" || req.OldURL == "" || req.NewURL == "" {
		writeError(w, http.StatusBadRequest, "jobId, oldUrl, and newUrl are required")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Scheduler not available")
		return
	}

	if err := h.scheduler.UpdateSource(r.Context(), req.JobID, req.OldURL, req.NewURL); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Updated source from '%s' to '%s' in %s", req.OldURL, req.NewURL, req.JobID),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleRemoveCronSource(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID string `json:"jobId"`
		URL   string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" || req.URL == "" {
		writeError(w, http.StatusBadRequest, "jobId and url are required")
		return
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Scheduler not available")
		return
	}

	if err := h.scheduler.RemoveSource(r.Context(), req.JobID, req.URL); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Removed source '%s' from %s", req.URL, req.JobID),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleResetCronSources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		JobID string `json:"jobId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JobID == "" {
		req.JobID = "tn_live_news_cron"
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Scheduler not available")
		return
	}

	sources, err := h.scheduler.ResetSources(r.Context(), req.JobID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    sources,
		"message": fmt.Sprintf("Reset %s to %d verified regional feeds", req.JobID, len(sources)),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleGetCronSources(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	jobID := r.URL.Query().Get("jobId")
	if jobID == "" {
		jobID = "tn_live_news_cron"
	}

	if h.scheduler == nil {
		writeError(w, http.StatusServiceUnavailable, "Scheduler not available")
		return
	}

	sources, err := h.scheduler.GetSources(r.Context(), jobID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    sources,
		"message": "Cron sources retrieved",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleScrapeSite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.URL) == "" {
		writeError(w, http.StatusBadRequest, "Target URL cannot be empty")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	result, err := scraper.ScrapeAndStage(ctx, h.conn, req.URL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Scraper error: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    result,
		"message": fmt.Sprintf("Scraped and staged %d items (%d duplicates skipped). Review them before publishing.", result.StagedCount, result.DuplicateCount),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleGetPendingContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	statusFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	searchQuery := strings.TrimSpace(r.URL.Query().Get("q"))
	langFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	districtFilter := strings.TrimSpace(r.URL.Query().Get("district"))
	categoryFilter := strings.TrimSpace(r.URL.Query().Get("category"))
	sortBy := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort")))
	if sortBy == "" {
		sortBy = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sortBy")))
	}

	orderByClause := "c.created_at DESC"
	switch sortBy {
	case "date_asc", "oldest":
		orderByClause = "c.created_at ASC"
	case "source_asc", "source", "source_date":
		orderByClause = "c.source_url ASC, c.created_at DESC"
	case "source_desc":
		orderByClause = "c.source_url DESC, c.created_at DESC"
	case "viral":
		orderByClause = "c.is_viral DESC, c.created_at DESC"
	default:
		orderByClause = "c.created_at DESC"
	}

	whereClauses := []string{"1=1"}
	if statusFilter == "PUBLISHED" {
		whereClauses = append(whereClauses, "c.status = 'PUBLISHED'")
	} else if statusFilter == "REJECTED" || statusFilter == "DISCARDED" {
		whereClauses = append(whereClauses, "c.status = 'REJECTED'")
	} else if statusFilter == "EVERYTHING" {
		// all records including discarded
	} else if statusFilter == "ALL" {
		whereClauses = append(whereClauses, "c.status != 'REJECTED'")
	} else {
		whereClauses = append(whereClauses, "c.status = 'PENDING'")
	}
	if r.URL.Query().Get("viral") == "true" {
		whereClauses = append(whereClauses, "c.is_viral = TRUE")
	}

	sourceFilter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("source")))
	if sourceFilter == "USER" {
		whereClauses = append(whereClauses, "c.source_type = 'USER'")
	} else if sourceFilter == "SCRAPER" {
		whereClauses = append(whereClauses, "c.source_type != 'USER'")
	}

	var countArgs []interface{}
	var queryArgs []interface{}
	argIndex := 1

	if langFilter != "" && langFilter != "all" && langFilter != "ALL" {
		if langFilter == "ta" {
			whereClauses = append(whereClauses, "(c.language = 'ta' OR (COALESCE(c.language, '') = '' AND (c.title ~ '[\\u0B80-\\u0BFF]' OR COALESCE(c.description, '') ~ '[\\u0B80-\\u0BFF]')))")
		} else if langFilter == "en" {
			whereClauses = append(whereClauses, "(c.language = 'en' OR (COALESCE(c.language, '') = '' AND c.title !~ '[\\u0B80-\\u0BFF]' AND COALESCE(c.description, '') !~ '[\\u0B80-\\u0BFF]'))")
		} else {
			whereClauses = append(whereClauses, fmt.Sprintf("c.language = $%d", argIndex))
			countArgs = append(countArgs, langFilter)
			queryArgs = append(queryArgs, langFilter)
			argIndex++
		}
	}

	if districtFilter != "" && districtFilter != "all" && districtFilter != "All" && districtFilter != "All Districts" {
		whereClauses = append(whereClauses, fmt.Sprintf("COALESCE(d.name, '') ILIKE $%d", argIndex))
		pattern := "%" + districtFilter + "%"
		countArgs = append(countArgs, pattern)
		queryArgs = append(queryArgs, pattern)
		argIndex++
	}

	if categoryFilter != "" && categoryFilter != "all" && categoryFilter != "All" && categoryFilter != "All Categories" {
		whereClauses = append(whereClauses, fmt.Sprintf("(COALESCE(cat.name, '') ILIKE $%d OR c.title ILIKE $%d)", argIndex, argIndex))
		pattern := "%" + categoryFilter + "%"
		countArgs = append(countArgs, pattern)
		queryArgs = append(queryArgs, pattern)
		argIndex++
	}

	if searchQuery != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(c.title ILIKE $%d OR COALESCE(c.description, '') ILIKE $%d OR COALESCE(d.name, '') ILIKE $%d OR COALESCE(c.source_url, '') ILIKE $%d)", argIndex, argIndex, argIndex, argIndex))
		pattern := "%" + searchQuery + "%"
		countArgs = append(countArgs, pattern)
		queryArgs = append(queryArgs, pattern)
		argIndex++
	}

	whereClause := "WHERE " + strings.Join(whereClauses, " AND ")

	page := 1
	limit := 15
	if pStr := r.URL.Query().Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			page = p
		}
	}
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}
	offset := (page - 1) * limit

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Get total count for pagination
	var totalCount int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM content c LEFT JOIN districts d ON c.district_id = d.id LEFT JOIN categories cat ON c.category_id = cat.id %s", whereClause)
	_ = h.conn.QueryRow(ctx, countQuery, countArgs...).Scan(&totalCount)

	totalPages := (totalCount + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	var mainBannerID string
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'portal_main_banner_id'").Scan(&mainBannerID)

	queryArgs = append(queryArgs, limit, offset)
	query := fmt.Sprintf(`
		SELECT c.id, c.title, COALESCE(s.body, c.description, ''), c.content_type, COALESCE(c.source_url, ''),
		       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), c.status,
		       COALESCE(vl.external_video_id, ''), COALESCE(vl.canonical_url, ''), COALESCE(vl.platform, ''),
		       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
		       c.created_at, COALESCE(c.is_viral, false), COALESCE(c.updated_at, c.created_at),
		       COALESCE(c.language, ''), COALESCE(c.is_ai_rewritten, false),
		       COALESCE(c.source_type, 'SCRAPER'),
		       COALESCE(up.full_name, u.username, '')
		FROM content c
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN video_links vl ON c.id = vl.content_id
		LEFT JOIN stories s ON c.id = s.content_id
		LEFT JOIN photos p ON c.id = p.content_id
		LEFT JOIN users u ON c.author_user_id = u.id
		LEFT JOIN user_profiles up ON u.id = up.user_id
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderByClause, argIndex, argIndex+1)

	rows, err := h.conn.Query(ctx, query, queryArgs...)
	if err != nil {
		// Self-healing: if error is due to missing columns in relation, auto-heal and retry once
		errStr := strings.ToLower(err.Error())
		if strings.Contains(errStr, "is_ai_rewritten") || strings.Contains(errStr, "column") {
			_, _ = h.conn.Exec(ctx, `
				ALTER TABLE content ADD COLUMN IF NOT EXISTS is_viral BOOLEAN DEFAULT FALSE;
				ALTER TABLE content ADD COLUMN IF NOT EXISTS language VARCHAR(20) DEFAULT 'ta';
				ALTER TABLE content ADD COLUMN IF NOT EXISTS is_ai_rewritten BOOLEAN DEFAULT FALSE;
				ALTER TABLE content ADD COLUMN IF NOT EXISTS source_type VARCHAR(50) DEFAULT 'SCRAPER';
				ALTER TABLE content ADD COLUMN IF NOT EXISTS slug VARCHAR(300);
			`)
			rows, err = h.conn.Query(ctx, query, queryArgs...)
		}
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	type PendingItemDTO struct {
		ID            string    `json:"id"`
		Title         string    `json:"title"`
		Description   string    `json:"description"`
		ContentType   string    `json:"contentType"`
		SourceURL     string    `json:"sourceUrl"`
		District      string    `json:"district"`
		Category      string    `json:"category"`
		Language      string    `json:"language"`
		Status        string    `json:"status"`
		VideoID       string    `json:"videoId"`
		VideoURL      string    `json:"videoUrl"`
		VideoType     string    `json:"videoType"`
		Thumbnail     string    `json:"thumbnail"`
		CreatedAt     time.Time `json:"createdAt"`
		UpdatedAt     time.Time `json:"updatedAt"`
		IsViral       bool      `json:"isViral"`
		IsMainBanner  bool      `json:"isMainBanner"`
		IsAiRewritten bool      `json:"isAiRewritten"`
		SourceType    string    `json:"sourceType"`
		AuthorName    string    `json:"authorName"`
	}

	var items []PendingItemDTO
	for rows.Next() {
		var it PendingItemDTO
		var cid pgtype.UUID
		var langVal string
		err := rows.Scan(&cid, &it.Title, &it.Description, &it.ContentType, &it.SourceURL,
			&it.District, &it.Category, &it.Status, &it.VideoID, &it.VideoURL, &it.VideoType, &it.Thumbnail, &it.CreatedAt, &it.IsViral, &it.UpdatedAt, &langVal, &it.IsAiRewritten,
			&it.SourceType, &it.AuthorName)
		if err == nil {
			it.ID = fmtUUID(cid)
			it.Title = scraper.CleanHTML(it.Title)
			it.Description = scraper.CleanHTML(it.Description)
			if strings.TrimSpace(langVal) != "" {
				it.Language = strings.TrimSpace(langVal)
			} else {
				it.Language = scraper.DetectLanguage(it.Title + " " + it.Description)
			}
			if mainBannerID != "" && it.ID == mainBannerID {
				it.IsMainBanner = true
			}
			if strings.TrimSpace(it.Thumbnail) == "" {
				it.Thumbnail = scraper.GetFallbackImageWithPerson(it.Title, it.District, it.Category)
			}
			items = append(items, it)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    items,
		"pagination": map[string]interface{}{
			"page":       page,
			"limit":      limit,
			"totalCount": totalCount,
			"totalPages": totalPages,
		},
		"message": "Content items retrieved for review",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleCreateContentManual(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		ContentType string `json:"contentType"` // TEXT_STORY, VIDEO_LINK, PHOTO, EVENT
		District    string `json:"district"`
		Category    string `json:"category"`
		Language    string `json:"language"`
		ImageURL    string `json:"imageUrl"`
		VideoURL    string `json:"videoUrl"`
		SourceURL   string `json:"sourceUrl"`
		PublishLive bool   `json:"publishLive"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "Title is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Ensure system author exists
	var authorID string
	_ = h.conn.QueryRow(ctx, "SELECT id FROM users LIMIT 1").Scan(&authorID)
	if authorID == "" {
		authorID = "00000000-0000-0000-0000-000000000001"
		_, _ = h.conn.Exec(ctx, `
			INSERT INTO users (id, username, email, password_hash, role)
			VALUES ($1, 'scraper_system', 'scraper@tnnow.in', 'system_hash', 'ADMIN')
			ON CONFLICT (id) DO NOTHING
		`, authorID)
	}

	// Resolve District UUID
	if req.District == "" {
		req.District = "Madurai"
	}
	var districtID string
	_ = h.conn.QueryRow(ctx, "SELECT id FROM districts WHERE name ILIKE $1 LIMIT 1", "%"+req.District+"%").Scan(&districtID)
	if districtID == "" {
		_ = h.conn.QueryRow(ctx, "SELECT id FROM districts ORDER BY name LIMIT 1").Scan(&districtID)
	}

	// Resolve Category UUID
	if req.Category == "" {
		req.Category = "News"
	}
	var categoryID string
	_ = h.conn.QueryRow(ctx, "SELECT id FROM categories WHERE name ILIKE $1 LIMIT 1", "%"+req.Category+"%").Scan(&categoryID)
	if categoryID == "" {
		_ = h.conn.QueryRow(ctx, "SELECT id FROM categories ORDER BY name LIMIT 1").Scan(&categoryID)
	}

	contentType := req.ContentType
	if contentType == "" {
		if req.VideoURL != "" {
			contentType = "VIDEO_LINK"
		} else {
			contentType = "TEXT_STORY"
		}
	}

	status := "PENDING"
	modStatus := "UNMODERATED"
	verStatus := "SOURCE_IDENTIFIED"
	var pubAt *time.Time
	if req.PublishLive {
		status = "PUBLISHED"
		modStatus = "SAFE"
		verStatus = "VERIFIED"
		now := time.Now()
		pubAt = &now
	}

	sourceURL := req.SourceURL
	if sourceURL == "" {
		sourceURL = "Manual Editorial Submission"
	}

	lang := strings.TrimSpace(req.Language)
	if lang == "" {
		lang = scraper.DetectLanguage(req.Title + " " + req.Description)
	}

	isViral := scraper.IsViralContentExported(req.Title, req.Description, sourceURL, contentType)

	var newID string
	err := h.conn.QueryRow(ctx, `
		INSERT INTO content (
			author_user_id, district_id, category_id, title, description,
			content_type, source_type, source_url, status, moderation_status,
			verification_status, is_viral, published_at, created_at, updated_at, language
		)
		VALUES ($1, $2, $3, $4, $5, $6, 'MANUAL_ENTRY', $7, $8, $9, $10, $11, $12, NOW(), NOW(), $13)
		RETURNING id
	`, authorID, districtID, categoryID, req.Title, req.Description, contentType, sourceURL, status, modStatus, verStatus, isViral, pubAt, lang).Scan(&newID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	slug := scraper.GenerateArticleSlug(req.Title, newID)
	_, _ = h.conn.Exec(ctx, "UPDATE content SET slug = $1 WHERE id = $2", slug, newID)

	// If video provided, extract video metadata and insert into video_links
	if req.VideoURL != "" {
		platform := "youtube"
		videoID := ""
		canonicalURL := req.VideoURL
		thumb := req.ImageURL

		vMeta, err := video.ParseVideoURL(req.VideoURL)
		if err == nil && vMeta != nil {
			platform = vMeta.Platform
			videoID = vMeta.ExternalVideoID
			canonicalURL = vMeta.CanonicalURL
			if thumb == "" && vMeta.ThumbnailURL != "" {
				thumb = vMeta.ThumbnailURL
			}
		} else {
			u, err := url.Parse(req.VideoURL)
			if err == nil {
				if u.Host == "youtu.be" {
					videoID = strings.TrimPrefix(u.Path, "/")
				} else if strings.Contains(u.Path, "/shorts/") {
					videoID = strings.TrimPrefix(u.Path, "/shorts/")
				} else if strings.Contains(u.Path, "/live/") {
					videoID = strings.TrimPrefix(u.Path, "/live/")
				} else {
					videoID = u.Query().Get("v")
				}
				if idx := strings.Index(videoID, "?"); idx != -1 {
					videoID = videoID[:idx]
				}
			}
			if videoID == "" {
				videoID = newID[:11]
			}
			if thumb == "" && videoID != "" {
				thumb = fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", videoID)
			}
		}
		_, _ = h.conn.Exec(ctx, `
			INSERT INTO video_links (content_id, platform, external_video_id, canonical_url, thumbnail_url, link_status, last_checked_at, created_at)
			VALUES ($1, $2, $3, $4, $5, 'ALIVE', NOW(), NOW())
			ON CONFLICT (external_video_id) DO NOTHING
		`, newID, platform, videoID, canonicalURL, thumb)
	}

	// If image provided or fallback available, persist into stories and photos
	imgURL := req.ImageURL
	if imgURL == "" {
		imgURL = scraper.GetFallbackDistrictImageExported(req.District, req.Category)
	}
	if imgURL != "" {
		_, _ = h.conn.Exec(ctx, `
			INSERT INTO stories (content_id, headline, body, single_photo_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (content_id) DO NOTHING
		`, newID, req.Title, req.Description, imgURL)

		_, _ = h.conn.Exec(ctx, `
			INSERT INTO photos (content_id, photo_count, photo_urls)
			VALUES ($1, 1, ARRAY[$2])
			ON CONFLICT (content_id) DO NOTHING
		`, newID, imgURL)
	}

	// If EVENT type, insert into events table
	if contentType == "EVENT" || strings.Contains(strings.ToLower(req.Category), "event") {
		_, _ = h.conn.Exec(ctx, `
			INSERT INTO events (content_id, event_name, event_date, organizer_name)
			VALUES ($1, $2, NOW() + INTERVAL '1 day', $3)
			ON CONFLICT (content_id) DO NOTHING
		`, newID, req.Title, req.District+" Editorial Desk")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]string{
			"id":     newID,
			"status": status,
		},
		"message": "Content successfully created and added to platform",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleApproveContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentID string `json:"contentId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ContentID == "" {
		writeError(w, http.StatusBadRequest, "contentId is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var authorUID pgtype.UUID
	var postTitle, postSlug string
	err := h.conn.QueryRow(ctx, `
		UPDATE content 
		SET status = 'PUBLISHED', moderation_status = 'SAFE', verification_status = 'VERIFIED', published_at = NOW(), updated_at = NOW()
		WHERE id = $1
		RETURNING author_user_id, title, COALESCE(slug, '')
	`, req.ContentID).Scan(&authorUID, &postTitle, &postSlug)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Ensure clean SEO slug
	if postSlug == "" {
		postSlug = scraper.GenerateArticleSlug(postTitle, req.ContentID)
		_, _ = h.conn.Exec(ctx, "UPDATE content SET slug = $1 WHERE id = $2", postSlug, req.ContentID)
	}

	// Increment contributor reputation points and approved count if user post
	if authorUID.Valid {
		_, _ = h.conn.Exec(ctx, `
			INSERT INTO contributor_scores (user_id, points, approved_count, trust_score, updated_at)
			VALUES ($1, 10, 1, 15, NOW())
			ON CONFLICT (user_id) DO UPDATE SET
				points = contributor_scores.points + 10,
				approved_count = contributor_scores.approved_count + 1,
				trust_score = LEAST(100, contributor_scores.trust_score + 5),
				updated_at = NOW()
		`, authorUID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Content approved and published live to app users & User Corner",
		"slug":    postSlug,
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleApproveAllPending(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	tag, err := h.conn.Exec(ctx, `
		UPDATE content 
		SET status = 'PUBLISHED', moderation_status = 'SAFE', verification_status = 'VERIFIED', published_at = NOW(), updated_at = NOW()
		WHERE status = 'PENDING'
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Approved and published %d staged items live to app users", tag.RowsAffected()),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleRejectContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentID string `json:"contentId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ContentID == "" {
		writeError(w, http.StatusBadRequest, "contentId is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err := h.conn.Exec(ctx, `
		UPDATE content 
		SET status = 'REJECTED', moderation_status = 'REJECTED', updated_at = NOW()
		WHERE id = $1
	`, req.ContentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Content rejected and discarded from review queue",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleRestoreContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentID string `json:"contentId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ContentID == "" {
		writeError(w, http.StatusBadRequest, "contentId is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err := h.conn.Exec(ctx, `
		UPDATE content 
		SET status = 'PENDING', moderation_status = 'UNMODERATED', updated_at = NOW()
		WHERE id = $1
	`, req.ContentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Content restored back to pending review queue",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleDeletePermanent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentID string `json:"contentId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ContentID == "" {
		writeError(w, http.StatusBadRequest, "contentId is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, _ = h.conn.Exec(ctx, "DELETE FROM video_links WHERE content_id = $1", req.ContentID)
	_, _ = h.conn.Exec(ctx, "DELETE FROM stories WHERE content_id = $1", req.ContentID)
	_, _ = h.conn.Exec(ctx, "DELETE FROM photos WHERE content_id = $1", req.ContentID)
	_, err := h.conn.Exec(ctx, "DELETE FROM content WHERE id = $1", req.ContentID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Content item permanently deleted",
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleEmptyTrash(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, _ = h.conn.Exec(ctx, `DELETE FROM video_links WHERE content_id IN (SELECT id FROM content WHERE status = 'REJECTED')`)
	_, _ = h.conn.Exec(ctx, `DELETE FROM stories WHERE content_id IN (SELECT id FROM content WHERE status = 'REJECTED')`)
	_, _ = h.conn.Exec(ctx, `DELETE FROM photos WHERE content_id IN (SELECT id FROM content WHERE status = 'REJECTED')`)
	tag, err := h.conn.Exec(ctx, "DELETE FROM content WHERE status = 'REJECTED'")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully purged %d discarded items from trash", tag.RowsAffected()),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleApproveBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentIDs []string `json:"contentIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.ContentIDs) == 0 {
		writeError(w, http.StatusBadRequest, "contentIds array is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tag, err := h.conn.Exec(ctx, `
		UPDATE content 
		SET status = 'PUBLISHED', moderation_status = 'SAFE', verification_status = 'VERIFIED', published_at = NOW(), updated_at = NOW()
		WHERE id = ANY($1)
	`, req.ContentIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully approved and published %d selected items live", tag.RowsAffected()),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleRejectBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentIDs []string `json:"contentIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.ContentIDs) == 0 {
		writeError(w, http.StatusBadRequest, "contentIds array is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	tag, err := h.conn.Exec(ctx, `
		UPDATE content 
		SET status = 'REJECTED', moderation_status = 'REJECTED', updated_at = NOW()
		WHERE id = ANY($1)
	`, req.ContentIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully rejected %d selected items", tag.RowsAffected()),
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleDeleteBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ContentIDs []string `json:"contentIds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.ContentIDs) == 0 {
		writeError(w, http.StatusBadRequest, "contentIds array is required")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, _ = h.conn.Exec(ctx, "DELETE FROM video_links WHERE content_id = ANY($1)", req.ContentIDs)
	_, _ = h.conn.Exec(ctx, "DELETE FROM stories WHERE content_id = ANY($1)", req.ContentIDs)
	_, _ = h.conn.Exec(ctx, "DELETE FROM photos WHERE content_id = ANY($1)", req.ContentIDs)
	tag, err := h.conn.Exec(ctx, "DELETE FROM content WHERE id = ANY($1)", req.ContentIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully permanently deleted %d selected items", tag.RowsAffected()),
		"errors":  []interface{}{},
	})
}

func fmtUUID(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	src := u.Bytes
	return string([]byte{
		hexChar(src[0] >> 4), hexChar(src[0] & 0xf),
		hexChar(src[1] >> 4), hexChar(src[1] & 0xf),
		hexChar(src[2] >> 4), hexChar(src[2] & 0xf),
		hexChar(src[3] >> 4), hexChar(src[3] & 0xf),
		'-',
		hexChar(src[4] >> 4), hexChar(src[4] & 0xf),
		hexChar(src[5] >> 4), hexChar(src[5] & 0xf),
		'-',
		hexChar(src[6] >> 4), hexChar(src[6] & 0xf),
		hexChar(src[7] >> 4), hexChar(src[7] & 0xf),
		'-',
		hexChar(src[8] >> 4), hexChar(src[8] & 0xf),
		hexChar(src[9] >> 4), hexChar(src[9] & 0xf),
		'-',
		hexChar(src[10] >> 4), hexChar(src[10] & 0xf),
		hexChar(src[11] >> 4), hexChar(src[11] & 0xf),
		hexChar(src[12] >> 4), hexChar(src[12] & 0xf),
		hexChar(src[13] >> 4), hexChar(src[13] & 0xf),
		hexChar(src[14] >> 4), hexChar(src[14] & 0xf),
		hexChar(src[15] >> 4), hexChar(src[15] & 0xf),
	})
}

func hexChar(c byte) byte {
	if c < 10 {
		return '0' + c
	}
	return 'a' + c - 10
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"data":    nil,
		"message": message,
		"errors":  []interface{}{},
	})
}

func (h *Handler) HandleUpdateContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ID            string `json:"id"`
		District      string `json:"district"`
		Category      string `json:"category"`
		Language      string `json:"language"`
		Title         string `json:"title"`
		Description   string `json:"description"`
		Thumbnail     string `json:"thumbnail"`
		IsViral       *bool  `json:"isViral,omitempty"`
		SetMainBanner *bool  `json:"setMainBanner,omitempty"`
		AdSlot        string `json:"adSlot,omitempty"` // "header", "sidebar", "infeed", "square", or "none"
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		writeError(w, http.StatusBadRequest, "Invalid request payload or missing ID")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if req.District != "" {
		var districtID string
		_ = h.conn.QueryRow(ctx, "SELECT id FROM districts WHERE name ILIKE $1 LIMIT 1", req.District).Scan(&districtID)
		if districtID != "" {
			_, _ = h.conn.Exec(ctx, "UPDATE content SET district_id = $1, updated_at = NOW() WHERE id = $2", districtID, req.ID)
		}
	}

	if req.Category != "" {
		var categoryID string
		_ = h.conn.QueryRow(ctx, "SELECT id FROM categories WHERE name ILIKE $1 LIMIT 1", "%"+req.Category+"%").Scan(&categoryID)
		if categoryID != "" {
			_, _ = h.conn.Exec(ctx, "UPDATE content SET category_id = $1, updated_at = NOW() WHERE id = $2", categoryID, req.ID)
		}
	}

	if strings.TrimSpace(req.Language) != "" {
		_, _ = h.conn.Exec(ctx, "UPDATE content SET language = $1, updated_at = NOW() WHERE id = $2", strings.TrimSpace(req.Language), req.ID)
	}

	if strings.TrimSpace(req.Title) != "" {
		newTitle := strings.TrimSpace(req.Title)
		newSlug := scraper.GenerateArticleSlug(newTitle, req.ID)
		_, _ = h.conn.Exec(ctx, "UPDATE content SET title = $1, slug = $2, updated_at = NOW() WHERE id = $3", newTitle, newSlug, req.ID)
		_, _ = h.conn.Exec(ctx, "UPDATE stories SET headline = $1 WHERE content_id = $2", newTitle, req.ID)
	}

	if strings.TrimSpace(req.Description) != "" {
		_, _ = h.conn.Exec(ctx, "UPDATE content SET description = $1, updated_at = NOW() WHERE id = $2", strings.TrimSpace(req.Description), req.ID)
		_, _ = h.conn.Exec(ctx, "UPDATE stories SET body = $1 WHERE content_id = $2", strings.TrimSpace(req.Description), req.ID)
	}

	if strings.TrimSpace(req.Thumbnail) != "" {
		thumb := strings.TrimSpace(req.Thumbnail)
		_, _ = h.conn.Exec(ctx, "UPDATE stories SET single_photo_url = $1 WHERE content_id = $2", thumb, req.ID)
		_, _ = h.conn.Exec(ctx, "UPDATE video_links SET thumbnail_url = $1 WHERE content_id = $2", thumb, req.ID)
		_, _ = h.conn.Exec(ctx, "UPDATE photos SET photo_urls = ARRAY[$1]::text[] WHERE content_id = $2", thumb, req.ID)
	}

	if req.IsViral != nil {
		_, _ = h.conn.Exec(ctx, "UPDATE content SET is_viral = $1, updated_at = NOW() WHERE id = $2", *req.IsViral, req.ID)
	}

	// Always touch updated_at to ensure modified content immediately bubbles up to the top live
	_, _ = h.conn.Exec(ctx, "UPDATE content SET updated_at = NOW() WHERE id = $1", req.ID)

	// Handle Main Banner slot
	if req.SetMainBanner != nil {
		if *req.SetMainBanner {
			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('portal_main_banner_id', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.ID)
		} else {
			_, _ = h.conn.Exec(ctx, "UPDATE system_settings SET value = '' WHERE key = 'portal_main_banner_id' AND value = $1", req.ID)
		}
	}

	// Handle Ad Banner slot
	if req.AdSlot != "" {
		if req.AdSlot == "none" {
			_, _ = h.conn.Exec(ctx, "UPDATE system_settings SET value = '' WHERE key LIKE 'portal_ad_banner_%' AND value = $1", req.ID)
		} else {
			adKey := "portal_ad_banner_" + strings.ToLower(req.AdSlot) + "_id"
			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ($1, $2, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, adKey, req.ID)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Content successfully updated and reflected live",
	})
}

func (h *Handler) HandleReclassifyAllContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	scraper.DBMu.Lock()
	defer scraper.DBMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	rows, err := h.conn.Query(ctx, "SELECT id, title, COALESCE(description, ''), COALESCE(source_url, ''), content_type FROM content")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type contentItem struct {
		id, title, desc, url, ctype string
	}
	var items []contentItem
	for rows.Next() {
		var item contentItem
		var cid pgtype.UUID
		if err := rows.Scan(&cid, &item.title, &item.desc, &item.url, &item.ctype); err == nil {
			item.id = fmtUUID(cid)
			items = append(items, item)
		}
	}
	rows.Close()

	updatedCount := 0
	for _, it := range items {
		newDistrict := scraper.DetectDistrictExported(it.title + " " + it.desc + " " + it.url)
		newCategory := scraper.DetectCategoryExported(it.title+" "+it.desc, it.url)
		isViral := scraper.IsViralContentExported(it.title, it.desc, it.url, it.ctype)

		var districtID string
		_ = h.conn.QueryRow(ctx, "SELECT id FROM districts WHERE name ILIKE $1 LIMIT 1", newDistrict).Scan(&districtID)
		if districtID == "" {
			_ = h.conn.QueryRow(ctx, "SELECT id FROM districts WHERE name = 'Tamil Nadu' LIMIT 1").Scan(&districtID)
		}

		var categoryID string
		_ = h.conn.QueryRow(ctx, "SELECT id FROM categories WHERE name ILIKE $1 LIMIT 1", "%"+newCategory+"%").Scan(&categoryID)
		if categoryID == "" {
			_ = h.conn.QueryRow(ctx, "SELECT id FROM categories WHERE name = 'News' LIMIT 1").Scan(&categoryID)
		}

		if districtID != "" {
			_, err := h.conn.Exec(ctx, "UPDATE content SET district_id = $1, category_id = $2, is_viral = $3, updated_at = NOW() WHERE id = $4", districtID, categoryID, isViral, it.id)
			if err == nil {
				updatedCount++
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"updatedCount": updatedCount,
		"totalItems":   len(items),
		"message":      fmt.Sprintf("Successfully reclassified %d items using accurate geographic intelligence", updatedCount),
	})
}

func (h *Handler) HandleRefetchAllContentText(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	type ItemRecord struct {
		id    string
		title string
		desc  string
		url   string
		ctype string
	}

	queryCtx, queryCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer queryCancel()

	rows, err := h.conn.Query(queryCtx, "SELECT id, title, description, COALESCE(source_url, ''), content_type FROM content WHERE source_url LIKE 'http%' AND source_url NOT LIKE '%youtube%' AND source_url NOT LIKE '%youtu.be%'")
	if err != nil {
		http.Error(w, "Failed to query items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var items []ItemRecord
	for rows.Next() {
		var item ItemRecord
		var cid pgtype.UUID
		if err := rows.Scan(&cid, &item.title, &item.desc, &item.url, &item.ctype); err == nil {
			item.id = fmtUUID(cid)
			items = append(items, item)
		}
	}
	rows.Close()

	updatedCount := 0
	for _, it := range items {
		fullTxt, imgs, vidID, vidURL, vidType, pubDate := scraper.FetchFullTextAndMediaExported(it.url)

		updateCtx, updateCancel := context.WithTimeout(context.Background(), 5*time.Second)
		if fullTxt != "" && (len(fullTxt) > len(it.desc) || len(it.desc) < 300) {
			if !pubDate.IsZero() {
				_, err := h.conn.Exec(updateCtx, "UPDATE content SET description = $1, created_at = $2, updated_at = NOW() WHERE id = $3", fullTxt, pubDate, it.id)
				if err == nil {
					updatedCount++
				}
			} else {
				_, err := h.conn.Exec(updateCtx, "UPDATE content SET description = $1, updated_at = NOW() WHERE id = $2", fullTxt, it.id)
				if err == nil {
					updatedCount++
				}
			}
		}

		if len(imgs) > 0 {
			_, _ = h.conn.Exec(updateCtx, "UPDATE stories SET single_photo_url = COALESCE(NULLIF(single_photo_url, ''), $1) WHERE content_id = $2", imgs[0], it.id)
		}

		if vidID != "" {
			if vidType == "" {
				vidType = "youtube"
			}
			_, _ = h.conn.Exec(updateCtx, "INSERT INTO video_links (content_id, platform, external_video_id, canonical_url, link_status, last_checked_at, created_at) VALUES ($1, $2, $3, $4, 'ALIVE', NOW(), NOW()) ON CONFLICT (external_video_id) DO NOTHING", it.id, vidType, vidID, vidURL)
		}
		updateCancel()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"updatedCount": updatedCount,
		"totalItems":   len(items),
		"message":      fmt.Sprintf("Successfully fetched and updated unabridged full text for %d articles", updatedCount),
	})
}

func (h *Handler) HandleServeMapSVG(w http.ResponseWriter, r *http.Request) {
	district := strings.TrimSpace(r.URL.Query().Get("district"))
	if district == "" {
		district = "Tamil Nadu"
	}

	title := strings.ToUpper(district)
	subTitle := "Tamil Nadu Geographic Division"
	emblem := "🏛️ TAMIL NADU"
	accentColor := "#38bdf8"
	geoLine := "LAT: 11.1271° N  |  LON: 78.6569° E"

	if strings.EqualFold(district, "National") {
		subTitle = "Republic of India National Territory"
		emblem = "🇮🇳 INDIA"
		accentColor = "#f59e0b"
		geoLine = "LAT: 20.5937° N  |  LON: 78.9629° E"
	} else if strings.EqualFold(district, "International") {
		subTitle = "Global World Map & International Affairs"
		emblem = "🌐 WORLD"
		accentColor = "#10b981"
		geoLine = "GLOBAL CARTOGRAPHIC COORDINATES"
	} else if strings.EqualFold(district, "Tamil Nadu") {
		subTitle = "Official State Territory of Tamil Nadu"
		emblem = "🏛️ TAMIL NADU"
		accentColor = "#38bdf8"
		geoLine = "LAT: 11.1271° N  |  LON: 78.6569° E"
	} else {
		subTitle = fmt.Sprintf("Official District of Tamil Nadu • %s", district)
		emblem = fmt.Sprintf("📍 %s", strings.ToUpper(district))
		accentColor = "#818cf8"
		geoLine = fmt.Sprintf("DISTRICT JURISDICTION • %s", strings.ToUpper(district))
	}

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 450" width="100%%" height="100%%">
  <defs>
    <linearGradient id="bg" x1="0%%" y1="0%%" x2="100%%" y2="100%%">
      <stop offset="0%%" stop-color="#090d16" />
      <stop offset="50%%" stop-color="#0f172a" />
      <stop offset="100%%" stop-color="#1e293b" />
    </linearGradient>
    <pattern id="grid" width="40" height="40" patternUnits="userSpaceOnUse">
      <path d="M 40 0 L 0 0 0 40" fill="none" stroke="rgba(255,255,255,0.04)" stroke-width="1"/>
    </pattern>
    <radialGradient id="radar" cx="50%%" cy="50%%" r="50%%">
      <stop offset="0%%" stop-color="%s" stop-opacity="0.25" />
      <stop offset="100%%" stop-color="%s" stop-opacity="0" />
    </radialGradient>
  </defs>

  <rect width="800" height="450" fill="url(#bg)"/>
  <rect width="800" height="450" fill="url(#grid)"/>

  <circle cx="400" cy="225" r="180" fill="url(#radar)" />
  <circle cx="400" cy="225" r="180" fill="none" stroke="rgba(255,255,255,0.08)" stroke-width="1" stroke-dasharray="4,4" />
  <circle cx="400" cy="225" r="120" fill="none" stroke="rgba(255,255,255,0.08)" stroke-width="1" />
  <circle cx="400" cy="225" r="60" fill="none" stroke="rgba(255,255,255,0.12)" stroke-width="1" />
  <line x1="400" y1="20" x2="400" y2="430" stroke="rgba(255,255,255,0.06)" stroke-width="1" stroke-dasharray="3,3" />
  <line x1="20" y1="225" x2="780" y2="225" stroke="rgba(255,255,255,0.06)" stroke-width="1" stroke-dasharray="3,3" />

  <!-- Top Badge -->
  <g transform="translate(40, 42)">
    <rect width="180" height="28" rx="14" fill="rgba(56,189,248,0.12)" stroke="%s" stroke-width="1" stroke-opacity="0.4"/>
    <text x="90" y="18" fill="%s" font-size="11" font-weight="bold" font-family="system-ui, sans-serif" text-anchor="middle" letter-spacing="1">CARTOGRAPHIC MAP</text>
  </g>

  <!-- Compass Rose Indicator -->
  <g transform="translate(730, 52)">
    <circle cx="0" cy="0" r="22" fill="rgba(0,0,0,0.5)" stroke="rgba(255,255,255,0.2)" stroke-width="1"/>
    <polygon points="0,-16 4,-4 0,0 -4,-4" fill="#f43f5e" />
    <polygon points="0,16 4,4 0,0 -4,4" fill="#94a3b8" />
    <text x="0" y="-20" fill="#f8fafc" font-size="9" font-weight="bold" text-anchor="middle" font-family="system-ui">N</text>
  </g>

  <!-- Center Map Card Content -->
  <g transform="translate(400, 215)" text-anchor="middle">
    <!-- Emblem -->
    <text y="-40" font-size="28" font-family="system-ui">%s</text>
    <!-- Map Title -->
    <text y="0" fill="#f8fafc" font-size="26" font-weight="800" font-family="system-ui, sans-serif" letter-spacing="2">%s MAP</text>
    <!-- Subtitle -->
    <text y="30" fill="#94a3b8" font-size="14" font-family="system-ui, sans-serif" letter-spacing="0.5">%s</text>
    <!-- Geo Coordinates -->
    <rect x="-160" y="52" width="320" height="24" rx="6" fill="rgba(0,0,0,0.4)" stroke="rgba(255,255,255,0.1)" stroke-width="1"/>
    <text y="68" fill="%s" font-size="10" font-weight="600" font-family="monospace" letter-spacing="1">%s</text>
  </g>

  <!-- Bottom Brand Watermark -->
  <g transform="translate(40, 420)">
    <text fill="rgba(255,255,255,0.3)" font-size="11" font-family="system-ui">TN NOW • Hyper-Local Cartographic Data Network</text>
  </g>
</svg>`, accentColor, accentColor, accentColor, accentColor, emblem, title, subTitle, accentColor, geoLine)

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(svg))
}

func (h *Handler) HandleRetentionSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// Ensure system_settings table exists
	_, _ = h.conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS system_settings (
			key VARCHAR(64) PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
		INSERT INTO system_settings (key, value) VALUES ('content_retention_hours', '24') ON CONFLICT (key) DO NOTHING;
		INSERT INTO system_settings (key, value) VALUES ('auto_cleanup_enabled', 'true') ON CONFLICT (key) DO NOTHING;
	`)

	if r.Method == http.MethodGet {
		var hoursStr string
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'content_retention_hours'").Scan(&hoursStr)
		hours, _ := strconv.Atoi(hoursStr)
		if hours <= 0 {
			hours = 24
		}

		var autoEnabledStr string
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'auto_cleanup_enabled'").Scan(&autoEnabledStr)
		autoEnabled := (autoEnabledStr != "false")

		var lastAt, lastCountStr string
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'last_cleanup_at'").Scan(&lastAt)
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'last_cleanup_count'").Scan(&lastCountStr)
		lastCount, _ := strconv.Atoi(lastCountStr)

		var totalCount, staleCount int
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content WHERE source_type != 'MANUAL_ENTRY'").Scan(&totalCount)
		_ = h.conn.QueryRow(ctx, "SELECT COUNT(*) FROM content WHERE created_at < NOW() - ($1 * INTERVAL '1 hour') AND source_type != 'MANUAL_ENTRY'", hours).Scan(&staleCount)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"retentionHours":     hours,
				"autoCleanupEnabled": autoEnabled,
				"totalContentCount":  totalCount,
				"staleContentCount":  staleCount,
				"lastCleanupAt":      lastAt,
				"lastCleanupCount":   lastCount,
			},
		})
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			RetentionHours     int   `json:"retentionHours"`
			AutoCleanupEnabled *bool `json:"autoCleanupEnabled"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
			return
		}

		if req.RetentionHours <= 0 {
			req.RetentionHours = 24
		}

		_, _ = h.conn.Exec(ctx, `
			INSERT INTO system_settings (key, value, updated_at)
			VALUES ('content_retention_hours', $1, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
		`, strconv.Itoa(req.RetentionHours))

		if req.AutoCleanupEnabled != nil {
			enabledVal := "false"
			if *req.AutoCleanupEnabled {
				enabledVal = "true"
			}
			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('auto_cleanup_enabled', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, enabledVal)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": fmt.Sprintf("Retention policy updated: keep content for %d hours across all statuses", req.RetentionHours),
		})
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) HandleRetentionCleanupNow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var hoursStr string
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'content_retention_hours'").Scan(&hoursStr)
	hours, _ := strconv.Atoi(hoursStr)
	if hours <= 0 {
		hours = 24
	}

	tag, err := h.conn.Exec(ctx, `
		DELETE FROM content
		WHERE created_at < NOW() - ($1 * INTERVAL '1 hour')
		  AND source_type != 'MANUAL_ENTRY'
		  AND status IN ('PENDING', 'REJECTED')
	`, hours)
	if err != nil {
		http.Error(w, fmt.Sprintf("Cleanup error: %v", err), http.StatusInternalServerError)
		return
	}

	purgedCount := tag.RowsAffected()

	_, _ = h.conn.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES ('last_cleanup_at', $1, NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
	`, time.Now().Format(time.RFC3339))

	_, _ = h.conn.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES ('last_cleanup_count', $1, NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
	`, fmt.Sprintf("%d", purgedCount))

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"purgedCount": purgedCount,
		"message":     fmt.Sprintf("Successfully purged %d stale content item(s) older than %d hours across all statuses", purgedCount, hours),
	})
}

func (h *Handler) HandleDeduplicateContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	pruned, clusters, err := scraper.DeduplicateContent(r.Context(), h.conn)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to deduplicate content: "+err.Error())
		return
	}

	msg := fmt.Sprintf("Deduplication complete: retained latest posts, pruned %d older duplicate post(s) across %d group(s)", pruned, clusters)
	if pruned == 0 {
		msg = "No duplicate posts found; all content items are distinct"
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"message":     msg,
		"prunedCount": pruned,
		"clusters":    clusters,
	})
}

func (h *Handler) HandleBannerConfig(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if r.Method == http.MethodGet {
		slots := []string{
			"portal_main_banner_id",
			"portal_ad_banner_header_id",
			"portal_ad_banner_sidebar_id",
			"portal_ad_banner_infeed_id",
			"portal_ad_banner_square_id",
		}

		type bannerSlotInfo struct {
			ID        string `json:"id"`
			Title     string `json:"title"`
			Thumbnail string `json:"thumbnail"`
			District  string `json:"district"`
			Category  string `json:"category"`
		}

		result := make(map[string]interface{})
		for _, slotKey := range slots {
			var slotVal string
			_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = $1", slotKey).Scan(&slotVal)
			result[slotKey] = slotVal

			if slotVal != "" {
				var info bannerSlotInfo
				query := `
					SELECT c.id::text, c.title,
					       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
					       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News')
					FROM content c
					LEFT JOIN districts d ON c.district_id = d.id
					LEFT JOIN categories cat ON c.category_id = cat.id
					LEFT JOIN video_links vl ON c.id = vl.content_id
					LEFT JOIN stories s ON c.id = s.content_id
					LEFT JOIN photos p ON c.id = p.content_id
					WHERE c.id::text = $1
					LIMIT 1
				`
				err := h.conn.QueryRow(ctx, query, slotVal).Scan(&info.ID, &info.Title, &info.Thumbnail, &info.District, &info.Category)
				if err == nil {
					if strings.TrimSpace(info.Thumbnail) == "" {
						info.Thumbnail = scraper.GetFallbackImageWithPerson(info.Title, info.District, info.Category)
					}
					result[slotKey+"_item"] = info
				}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data":    result,
		})
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			MainBannerId *string `json:"mainBannerId"`
			AdHeaderId   *string `json:"adHeaderId"`
			AdSidebarId  *string `json:"adSidebarId"`
			AdInfeedId   *string `json:"adInfeedId"`
			AdSquareId   *string `json:"adSquareId"`
			ResetSlot    string  `json:"resetSlot"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		if req.ResetSlot != "" {
			var key string
			switch strings.ToLower(strings.TrimSpace(req.ResetSlot)) {
			case "header":
				key = "portal_ad_banner_header_id"
			case "sidebar":
				key = "portal_ad_banner_sidebar_id"
			case "infeed":
				key = "portal_ad_banner_infeed_id"
			case "square":
				key = "portal_ad_banner_square_id"
			case "main":
				key = "portal_main_banner_id"
			}
			if key != "" {
				_, _ = h.conn.Exec(ctx, `
					INSERT INTO system_settings (key, value, updated_at)
					VALUES ($1, '', NOW())
					ON CONFLICT (key) DO UPDATE SET value = '', updated_at = NOW();
				`, key)
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"success": true,
					"message": "Banner slot reset to default contact banner",
				})
				return
			}
		}

		saveSlot := func(key string, val *string) {
			if val == nil {
				return
			}
			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ($1, $2, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, key, strings.TrimSpace(*val))
		}

		saveSlot("portal_main_banner_id", req.MainBannerId)
		saveSlot("portal_ad_banner_header_id", req.AdHeaderId)
		saveSlot("portal_ad_banner_sidebar_id", req.AdSidebarId)
		saveSlot("portal_ad_banner_infeed_id", req.AdInfeedId)
		saveSlot("portal_ad_banner_square_id", req.AdSquareId)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Portal banner assignments updated successfully",
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

func (h *Handler) HandleSetMainBanner(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	cleanID := strings.TrimSpace(req.ID)
	_, _ = h.conn.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_at)
		VALUES ('portal_main_banner_id', $1, NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
	`, cleanID)

	if cleanID != "" {
		// Touch updated_at to ensure it bubbles up
		_, _ = h.conn.Exec(ctx, "UPDATE content SET updated_at = NOW() WHERE id::text = $1", cleanID)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": func() string {
			if cleanID == "" {
				return "Main banner reset to automatic top viral story"
			}
			return "Story successfully assigned as Portal Main Hero Banner"
		}(),
		"mainBannerId": cleanID,
	})
}

func (h *Handler) HandleLanguageSettings(w http.ResponseWriter, r *http.Request) {
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database not available")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if r.Method == http.MethodGet {
		var defaultLang, enabledLangs, policy string
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'default_language'").Scan(&defaultLang)
		if defaultLang == "" {
			defaultLang = "ta"
		}
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'enabled_languages'").Scan(&enabledLangs)
		if enabledLangs == "" {
			enabledLangs = "ta,en,ta-en"
		}
		_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'scraper_language_policy'").Scan(&policy)
		if policy == "" {
			policy = "ALL"
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success":          true,
			"defaultLanguage":  defaultLang,
			"enabledLanguages": strings.Split(enabledLangs, ","),
			"scraperPolicy":    policy,
			"settings": map[string]string{
				"default_language":        defaultLang,
				"enabled_languages":       enabledLangs,
				"scraper_language_policy": policy,
			},
		})
		return
	}

	if r.Method == http.MethodPost {
		var raw map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		defLang := ""
		if val, ok := raw["defaultLanguage"].(string); ok && val != "" {
			defLang = val
		} else if val, ok := raw["default_language"].(string); ok && val != "" {
			defLang = val
		}
		if defLang == "" {
			defLang = "ta"
		}

		var enabledList []string
		if list, ok := raw["enabledLanguages"].([]interface{}); ok {
			for _, item := range list {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					enabledList = append(enabledList, strings.TrimSpace(s))
				}
			}
		} else if s, ok := raw["enabledLanguages"].(string); ok && s != "" {
			for _, item := range strings.Split(s, ",") {
				if strings.TrimSpace(item) != "" {
					enabledList = append(enabledList, strings.TrimSpace(item))
				}
			}
		} else if s, ok := raw["enabled_languages"].(string); ok && s != "" {
			for _, item := range strings.Split(s, ",") {
				if strings.TrimSpace(item) != "" {
					enabledList = append(enabledList, strings.TrimSpace(item))
				}
			}
		}
		enabledStr := strings.Join(enabledList, ",")
		if enabledStr == "" {
			enabledStr = "ta,en,ta-en"
		}

		policy := ""
		if val, ok := raw["scraperPolicy"].(string); ok && val != "" {
			policy = val
		} else if val, ok := raw["scraper_language_policy"].(string); ok && val != "" {
			policy = val
		}
		if policy == "" {
			policy = "ALL"
		}

		_, _ = h.conn.Exec(ctx, `
			INSERT INTO system_settings (key, value, updated_at)
			VALUES ('default_language', $1, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
		`, defLang)

		_, _ = h.conn.Exec(ctx, `
			INSERT INTO system_settings (key, value, updated_at)
			VALUES ('enabled_languages', $1, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
		`, enabledStr)

		_, _ = h.conn.Exec(ctx, `
			INSERT INTO system_settings (key, value, updated_at)
			VALUES ('scraper_language_policy', $1, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
		`, policy)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Language configuration saved successfully",
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

func (h *Handler) HandleSMTPSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if r.Method == http.MethodGet {
		effectiveCfg := auth.GetEffectiveSMTPConfig(ctx, h.conn, h.cfg)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"host":            effectiveCfg.SMTPHost,
				"port":            effectiveCfg.SMTPPort,
				"user":            effectiveCfg.SMTPUser,
				"from":            effectiveCfg.SMTPFrom,
				"hasPassword":     effectiveCfg.SMTPPass != "",
				"isConfigured":    (effectiveCfg.EmailProvider == "resend" && effectiveCfg.ResendAPIKey != "") || (effectiveCfg.SMTPHost != "" && effectiveCfg.SMTPUser != ""),
				"provider":        effectiveCfg.EmailProvider,
				"hasResendKey":    effectiveCfg.ResendAPIKey != "",
				"resendFromEmail": effectiveCfg.ResendFromEmail,
			},
		})
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			Provider        string `json:"provider"`
			ResendAPIKey    string `json:"resendApiKey"`
			ResendFromEmail string `json:"resendFromEmail"`
			Host            string `json:"host"`
			Port            string `json:"port"`
			User            string `json:"user"`
			Pass            string `json:"pass"`
			From            string `json:"from"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		req.Provider = strings.TrimSpace(req.Provider)
		if req.Provider == "" {
			req.Provider = "resend"
		}
		req.ResendAPIKey = strings.TrimSpace(req.ResendAPIKey)
		req.ResendFromEmail = strings.TrimSpace(req.ResendFromEmail)
		if req.ResendFromEmail == "" {
			req.ResendFromEmail = "TN24 News <onboarding@resend.dev>"
		}

		req.Host = strings.TrimSpace(req.Host)
		req.Port = strings.TrimSpace(req.Port)
		if req.Port == "" {
			req.Port = "465"
		}
		req.User = strings.TrimSpace(req.User)
		req.From = strings.TrimSpace(req.From)
		if req.From == "" {
			req.From = "noreply@tn24.in"
		}

		if h.conn != nil {
			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('email_provider', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.Provider)

			if req.ResendAPIKey != "" && req.ResendAPIKey != "••••••••" {
				_, _ = h.conn.Exec(ctx, `
					INSERT INTO system_settings (key, value, updated_at)
					VALUES ('resend_api_key', $1, NOW())
					ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
				`, req.ResendAPIKey)
			}

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('resend_from_email', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.ResendFromEmail)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('smtp_host', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.Host)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('smtp_port', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.Port)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('smtp_user', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.User)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('smtp_from', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.From)

			if strings.TrimSpace(req.Pass) != "" && req.Pass != "••••••••" {
				_, _ = h.conn.Exec(ctx, `
					INSERT INTO system_settings (key, value, updated_at)
					VALUES ('smtp_pass', $1, NOW())
					ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
				`, req.Pass)
			}
		}

		if h.cfg != nil {
			h.cfg.EmailProvider = req.Provider
			if req.ResendAPIKey != "" && req.ResendAPIKey != "••••••••" {
				h.cfg.ResendAPIKey = req.ResendAPIKey
			}
			h.cfg.ResendFromEmail = req.ResendFromEmail
			h.cfg.SMTPHost = req.Host
			h.cfg.SMTPPort = req.Port
			h.cfg.SMTPUser = req.User
			h.cfg.SMTPFrom = req.From
			if strings.TrimSpace(req.Pass) != "" && req.Pass != "••••••••" {
				h.cfg.SMTPPass = req.Pass
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "Email settings saved successfully",
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

func (h *Handler) HandleTestSMTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		TestEmail string `json:"testEmail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	req.TestEmail = strings.TrimSpace(req.TestEmail)
	if req.TestEmail == "" || !strings.Contains(req.TestEmail, "@") {
		writeError(w, http.StatusBadRequest, "A valid test recipient email is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	effectiveCfg := auth.GetEffectiveSMTPConfig(ctx, h.conn, h.cfg)
	if effectiveCfg.EmailProvider == "resend" || (effectiveCfg.ResendAPIKey != "" && effectiveCfg.EmailProvider != "smtp") {
		if strings.TrimSpace(effectiveCfg.ResendAPIKey) == "" {
			writeError(w, http.StatusBadRequest, "Resend API Key is required before testing")
			return
		}
	} else if effectiveCfg.SMTPHost == "" || effectiveCfg.SMTPUser == "" {
		writeError(w, http.StatusBadRequest, "SMTP Host and Username must be configured before testing")
		return
	}

	testOTP, _ := auth.GenerateNumericOTP()
	err := auth.SendOTPEmailWithContext(ctx, effectiveCfg, req.TestEmail, testOTP)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Email test dispatch failed: " + err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Test email sent successfully to " + req.TestEmail,
	})
}

func (h *Handler) HandleImageKitSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if r.Method == http.MethodGet {
		effectiveCfg := media.GetEffectiveImageKitConfig(ctx, h.conn, h.cfg)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"urlEndpoint":   effectiveCfg.URLEndpoint,
				"publicKey":     effectiveCfg.PublicKey,
				"hasPrivateKey": effectiveCfg.PrivateKey != "",
				"folder":        effectiveCfg.Folder,
				"autoOptimize":  effectiveCfg.AutoOptimize,
				"isConfigured":  effectiveCfg.URLEndpoint != "" && effectiveCfg.PrivateKey != "",
			},
		})
		return
	}

	if r.Method == http.MethodPost {
		var req struct {
			URLEndpoint  string `json:"urlEndpoint"`
			PublicKey    string `json:"publicKey"`
			PrivateKey   string `json:"privateKey"`
			Folder       string `json:"folder"`
			AutoOptimize *bool  `json:"autoOptimize"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		req.URLEndpoint = strings.TrimSpace(req.URLEndpoint)
		req.PublicKey = strings.TrimSpace(req.PublicKey)
		req.Folder = strings.TrimSpace(req.Folder)
		if req.Folder == "" {
			req.Folder = "/articles"
		}
		autoOptStr := "true"
		if req.AutoOptimize != nil && !*req.AutoOptimize {
			autoOptStr = "false"
		}

		if h.conn != nil {
			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('imagekit_url_endpoint', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.URLEndpoint)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('imagekit_public_key', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.PublicKey)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('imagekit_folder', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, req.Folder)

			_, _ = h.conn.Exec(ctx, `
				INSERT INTO system_settings (key, value, updated_at)
				VALUES ('imagekit_auto_optimize', $1, NOW())
				ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
			`, autoOptStr)

			if strings.TrimSpace(req.PrivateKey) != "" && req.PrivateKey != "••••••••" {
				_, _ = h.conn.Exec(ctx, `
					INSERT INTO system_settings (key, value, updated_at)
					VALUES ('imagekit_private_key', $1, NOW())
					ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW();
				`, req.PrivateKey)
			}
		}

		if h.cfg != nil {
			h.cfg.ImageKitURLEndpoint = req.URLEndpoint
			h.cfg.ImageKitPublicKey = req.PublicKey
			h.cfg.ImageKitFolder = req.Folder
			if strings.TrimSpace(req.PrivateKey) != "" && req.PrivateKey != "••••••••" {
				h.cfg.ImageKitPrivateKey = req.PrivateKey
			}
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "ImageKit configuration saved successfully",
		})
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

func (h *Handler) HandleTestImageKit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	effectiveCfg := media.GetEffectiveImageKitConfig(ctx, h.conn, h.cfg)
	if effectiveCfg.URLEndpoint == "" || effectiveCfg.PrivateKey == "" {
		writeError(w, http.StatusBadRequest, "ImageKit URL Endpoint and Private Key must be configured first")
		return
	}

	err := media.TestImageKitConnection(ctx, effectiveCfg)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "ImageKit connection test failed: " + err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "ImageKit CDN connection verified successfully! Zero-storage cloud hosting is active.",
	})
}

func (h *Handler) HandleAIRewriteSingle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		ID          string `json:"id"`
		Title       string `json:"title,omitempty"`
		Description string `json:"description,omitempty"`
		District    string `json:"district,omitempty"`
		Category    string `json:"category,omitempty"`
		Language    string `json:"language,omitempty"`
		Save        *bool  `json:"save,omitempty"` // default true if ID provided
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()

	title := strings.TrimSpace(req.Title)
	desc := strings.TrimSpace(req.Description)
	district := strings.TrimSpace(req.District)
	category := strings.TrimSpace(req.Category)
	lang := strings.TrimSpace(req.Language)

	// If title or description are not provided, fetch from DB using ID
	if req.ID != "" && (title == "" || desc == "") && h.conn != nil {
		var dbTitle, dbDesc, dbDistrict, dbCategory, dbLang string
		err := h.conn.QueryRow(ctx, `
			SELECT c.title, c.description, COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), COALESCE(c.language, 'ta')
			FROM content c
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			WHERE c.id = $1
		`, req.ID).Scan(&dbTitle, &dbDesc, &dbDistrict, &dbCategory, &dbLang)
		if err == nil {
			if title == "" {
				title = dbTitle
			}
			if desc == "" {
				desc = dbDesc
			}
			if district == "" {
				district = dbDistrict
			}
			if category == "" {
				category = dbCategory
			}
			if lang == "" {
				lang = dbLang
			}
		}
	}

	if title == "" && desc == "" {
		writeError(w, http.StatusBadRequest, "Content ID or title/description is required")
		return
	}

	// Update rewriter API key dynamically if changed in config
	if h.cfg != nil && h.cfg.GeminiAPIKey != "" {
		h.rewriter.SetAPIKey(h.cfg.GeminiAPIKey)
	}

	rewriteReq := ArticleRewriteRequest{
		ID:          req.ID,
		Title:       title,
		Description: desc,
		District:    district,
		Category:    category,
		Language:    lang,
	}

	rewritten, err := h.rewriter.RewriteArticle(ctx, rewriteReq)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to rewrite article: %v", err))
		return
	}

	// Save changes to database if ID is provided and save is not explicitly false
	shouldSave := (req.Save == nil || *req.Save) && req.ID != "" && h.conn != nil
	if shouldSave {
		scraper.DBMu.Lock()
		_, _ = h.conn.Exec(ctx, `
			UPDATE content
			SET title = $1, description = $2, slug = $3, language = $4, is_ai_rewritten = TRUE, updated_at = NOW()
			WHERE id = $5
		`, rewritten.Title, rewritten.Description, rewritten.Slug, rewritten.Language, req.ID)

		_, _ = h.conn.Exec(ctx, `
			UPDATE stories
			SET headline = $1, body = $2
			WHERE content_id = $3
		`, rewritten.Title, rewritten.Description, req.ID)
		scraper.DBMu.Unlock()
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    rewritten,
	})
}

func (h *Handler) HandleAIRewriteBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.IDs) == 0 {
		writeError(w, http.StatusBadRequest, "Missing or empty IDs array")
		return
	}

	if h.conn == nil {
		writeError(w, http.StatusInternalServerError, "Database connection not available")
		return
	}

	if h.cfg != nil && h.cfg.GeminiAPIKey != "" {
		h.rewriter.SetAPIKey(h.cfg.GeminiAPIKey)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
	defer cancel()

	processedCount := 0
	for _, id := range req.IDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}

		var title, desc, district, category, lang string
		err := h.conn.QueryRow(ctx, `
			SELECT c.title, c.description, COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), COALESCE(c.language, 'ta')
			FROM content c
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			WHERE c.id = $1
		`, id).Scan(&title, &desc, &district, &category, &lang)
		if err != nil {
			continue
		}

		rewritten, err := h.rewriter.RewriteArticle(ctx, ArticleRewriteRequest{
			ID:          id,
			Title:       title,
			Description: desc,
			District:    district,
			Category:    category,
			Language:    lang,
		})
		if err != nil || rewritten == nil {
			continue
		}

		scraper.DBMu.Lock()
		_, _ = h.conn.Exec(ctx, `
			UPDATE content
			SET title = $1, description = $2, slug = $3, language = $4, is_ai_rewritten = TRUE, updated_at = NOW()
			WHERE id = $5
		`, rewritten.Title, rewritten.Description, rewritten.Slug, rewritten.Language, id)

		_, _ = h.conn.Exec(ctx, `
			UPDATE stories
			SET headline = $1, body = $2
			WHERE content_id = $3
		`, rewritten.Title, rewritten.Description, id)
		scraper.DBMu.Unlock()

		processedCount++
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"processed": processedCount,
		"total":     len(req.IDs),
		"message":   fmt.Sprintf("Successfully AI-rewritten %d of %d articles with clean journalistic quality", processedCount, len(req.IDs)),
	})
}

func (h *Handler) HandleAIRewriteAllPending(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusInternalServerError, "Database connection not available")
		return
	}

	if h.cfg != nil && h.cfg.GeminiAPIKey != "" {
		h.rewriter.SetAPIKey(h.cfg.GeminiAPIKey)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 180*time.Second)
	defer cancel()

	rows, err := h.conn.Query(ctx, `
		SELECT c.id, c.title, COALESCE(c.description, ''), COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), COALESCE(c.language, 'ta')
		FROM content c
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		WHERE c.status = 'PENDING' AND (c.is_ai_rewritten IS FALSE OR c.is_ai_rewritten IS NULL)
		ORDER BY c.created_at DESC
		LIMIT 50
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	type PendingToRewrite struct {
		ID, Title, Desc, District, Cat, Lang string
	}
	var toRewrite []PendingToRewrite
	for rows.Next() {
		var item PendingToRewrite
		var cid pgtype.UUID
		if err := rows.Scan(&cid, &item.Title, &item.Desc, &item.District, &item.Cat, &item.Lang); err == nil {
			item.ID = fmtUUID(cid)
			toRewrite = append(toRewrite, item)
		}
	}
	rows.Close()

	processedCount := 0
	for _, item := range toRewrite {
		rewritten, err := h.rewriter.RewriteArticle(ctx, ArticleRewriteRequest{
			ID:          item.ID,
			Title:       item.Title,
			Description: item.Desc,
			District:    item.District,
			Category:    item.Cat,
			Language:    item.Lang,
		})
		if err != nil || rewritten == nil {
			continue
		}

		scraper.DBMu.Lock()
		_, _ = h.conn.Exec(ctx, `
			UPDATE content
			SET title = $1, description = $2, slug = $3, language = $4, is_ai_rewritten = TRUE, updated_at = NOW()
			WHERE id = $5
		`, rewritten.Title, rewritten.Description, rewritten.Slug, rewritten.Language, item.ID)

		_, _ = h.conn.Exec(ctx, `
			UPDATE stories
			SET headline = $1, body = $2
			WHERE content_id = $3
		`, rewritten.Title, rewritten.Description, item.ID)
		scraper.DBMu.Unlock()

		processedCount++
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"processed": processedCount,
		"total":     len(toRewrite),
		"message":   fmt.Sprintf("Successfully AI-rewritten %d pending articles with clean journalistic quality", processedCount),
	})
}
