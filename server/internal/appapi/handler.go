package appapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"tn-now/server/internal/config"
)

type Handler struct {
	conn *pgxpool.Pool
	cfg  *config.Config
}

func NewHandler(conn *pgxpool.Pool, cfg ...*config.Config) *Handler {
	var c *config.Config
	if len(cfg) > 0 {
		c = cfg[0]
	}
	return &Handler{conn: conn, cfg: c}
}

func (h *Handler) EnsureSchema(ctx context.Context) error {
	if h.conn == nil {
		return nil
	}
	_, err := h.conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS app_feedback (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id TEXT NOT NULL DEFAULT 'guest',
			rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
			topic VARCHAR(80) NOT NULL DEFAULT 'General',
			message TEXT NOT NULL,
			app_version VARCHAR(32) NOT NULL DEFAULT '1.0.0',
			language VARCHAR(16) NOT NULL DEFAULT 'ta',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_app_feedback_created ON app_feedback (created_at DESC);

		CREATE TABLE IF NOT EXISTS app_jobs (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			title VARCHAR(240) NOT NULL,
			organization VARCHAR(200) NOT NULL,
			location VARCHAR(160) NOT NULL,
			district VARCHAR(120) NOT NULL DEFAULT 'Tamil Nadu',
			salary VARCHAR(120) NOT NULL DEFAULT '',
			deadline VARCHAR(120) NOT NULL DEFAULT '',
			badge VARCHAR(40) NOT NULL DEFAULT 'JOB',
			apply_url TEXT NOT NULL DEFAULT '',
			is_active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_app_jobs_active ON app_jobs (is_active, created_at DESC);
	`)
	return err
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/app/config", h.HandleConfig)
	mux.HandleFunc("/api/app/locations", h.HandleLocations)
	mux.HandleFunc("/api/app/feed", h.HandleFeed)
	mux.HandleFunc("/api/app/videos", h.HandleVideos)
	mux.HandleFunc("/api/app/jobs", h.HandleJobs)
	mux.HandleFunc("/api/app/feedback", h.HandleFeedback)
	mux.HandleFunc("/api/app/articles/post", h.HandlePostArticle)
	mux.HandleFunc("/api/app/cms/overview", h.HandleCMSOverview)
	mux.HandleFunc("/api/app/cms/reports", h.HandleCMSReports)
	mux.HandleFunc("/api/app/cms/reports/resolve", h.HandleCMSResolveReport)
}

type LocationItem struct {
	Name      string `json:"name"`
	TamilName string `json:"tamilName"`
	TypeCode  string `json:"typeCode"`
	District  string `json:"district"`
	Pincode   string `json:"pincode"`
	Locality  string `json:"locality"`
}

var tnLocations = []LocationItem{
	{Name: "Villupuram", TamilName: "விழுப்புரம்", TypeCode: "D", District: "Villupuram", Pincode: "605602", Locality: "Collectorate / Gandhiji Road"},
	{Name: "Chennai", TamilName: "சென்னை", TypeCode: "D", District: "Chennai", Pincode: "600001", Locality: "George Town / Parrys"},
	{Name: "Chennai", TamilName: "சென்னை", TypeCode: "C", District: "Chennai", Pincode: "600017", Locality: "T. Nagar / Pondy Bazaar"},
	{Name: "Chennai", TamilName: "சென்னை", TypeCode: "C", District: "Chennai", Pincode: "600020", Locality: "Adyar / Gandhi Nagar"},
	{Name: "Chennai", TamilName: "சென்னை", TypeCode: "C", District: "Chennai", Pincode: "600040", Locality: "Anna Nagar West"},
	{Name: "Kolathur", TamilName: "கொளத்தூர்", TypeCode: "C", District: "Chennai", Pincode: "600099", Locality: "Kolathur / Retteri"},
	{Name: "Madurai", TamilName: "மதுரை", TypeCode: "D", District: "Madurai", Pincode: "625001", Locality: "Simmakkal / Meenakshi Amman"},
	{Name: "Madurai", TamilName: "மதுரை", TypeCode: "C", District: "Madurai", Pincode: "625002", Locality: "Tallakulam / Goripalayam"},
	{Name: "Madurai", TamilName: "மதுரை", TypeCode: "C", District: "Madurai", Pincode: "625020", Locality: "Anna Nagar / KK Nagar"},
	{Name: "Tiruchirappalli", TamilName: "திருச்சிராப்பள்ளி", TypeCode: "D", District: "Tiruchirappalli", Pincode: "620001", Locality: "Cantonment / Central Bus Stand"},
	{Name: "Tiruchirappalli", TamilName: "திருச்சிராப்பள்ளி", TypeCode: "C", District: "Tiruchirappalli", Pincode: "620002", Locality: "Chathiram / Teppakulam"},
	{Name: "Srirangam", TamilName: "ஸ்ரீரங்கம்", TypeCode: "C", District: "Tiruchirappalli", Pincode: "620006", Locality: "Srirangam / Ammamandapam"},
	{Name: "Manapparai", TamilName: "மணப்பாறை", TypeCode: "T", District: "Tiruchirappalli", Pincode: "621306", Locality: "Manapparai Bazaar"},
	{Name: "Dindigul", TamilName: "திண்டுக்கல்", TypeCode: "D", District: "Dindigul", Pincode: "624001", Locality: "Dindigul Fort / Bus Stand"},
	{Name: "Kodaikanal", TamilName: "கொடைக்கானல்", TypeCode: "T", District: "Dindigul", Pincode: "624101", Locality: "Kodaikanal Lake Road"},
	{Name: "Virudhunagar", TamilName: "விருதுநகர்", TypeCode: "D", District: "Virudhunagar", Pincode: "626001", Locality: "Madurai Road / Bazaar"},
	{Name: "Aruppukkottai", TamilName: "அருப்புக்கோட்டை", TypeCode: "T", District: "Virudhunagar", Pincode: "626101", Locality: "Palayampatti / Town"},
	{Name: "Sivakasi", TamilName: "சிவகாசி", TypeCode: "T", District: "Virudhunagar", Pincode: "626123", Locality: "Thiruthangal / Town"},
	{Name: "Tirunelveli", TamilName: "திருநெல்வேலி", TypeCode: "D", District: "Tirunelveli", Pincode: "627001", Locality: "Junction / Palayamkottai"},
	{Name: "Thoothukudi", TamilName: "தூத்துக்குடி", TypeCode: "D", District: "Thoothukudi", Pincode: "628001", Locality: "Harbour / V.E. Road"},
	{Name: "Nagercoil", TamilName: "நாகர்கோவில்", TypeCode: "D", District: "Kanniyakumari", Pincode: "629001", Locality: "Vadasery / Collectorate"},
	{Name: "Kanniyakumari", TamilName: "கன்னியாகுமரி", TypeCode: "T", District: "Kanniyakumari", Pincode: "629702", Locality: "Beach Road / Vivekananda Nagar"},
	{Name: "Coimbatore", TamilName: "கோயம்புத்தூர்", TypeCode: "D", District: "Coimbatore", Pincode: "641001", Locality: "Town Hall / Railway Junction"},
	{Name: "Coimbatore", TamilName: "கோயம்புத்தூர்", TypeCode: "C", District: "Coimbatore", Pincode: "641012", Locality: "Gandhipuram / Cross Cut Road"},
	{Name: "Salem", TamilName: "சேலம்", TypeCode: "D", District: "Salem", Pincode: "636001", Locality: "Five Roads / Old Bus Stand"},
	{Name: "Erode", TamilName: "ஈரோடு", TypeCode: "D", District: "Erode", Pincode: "638001", Locality: "Brough Road / Perundurai Road"},
	{Name: "Vellore", TamilName: "வேலூர்", TypeCode: "D", District: "Vellore", Pincode: "632001", Locality: "Fort / Katpadi Road"},
	{Name: "Thanjavur", TamilName: "தஞ்சாவூர்", TypeCode: "D", District: "Thanjavur", Pincode: "613001", Locality: "Big Temple / Medical College"},
	{Name: "Kallakurichi", TamilName: "கள்ளக்குறிச்சி", TypeCode: "D", District: "Kallakurichi", Pincode: "606202", Locality: "Kachirayapalayam Road"},
	{Name: "Tiruvannamalai", TamilName: "திருவண்ணாமலை", TypeCode: "D", District: "Tiruvannamalai", Pincode: "606601", Locality: "Girivalam Road / Temple"},
	{Name: "Tindivanam", TamilName: "திண்டிவனம்", TypeCode: "T", District: "Villupuram", Pincode: "604001", Locality: "Gingee Road / Bus Stand"},
	{Name: "Vikravandi", TamilName: "விக்கிரவாண்டி", TypeCode: "C", District: "Villupuram", Pincode: "605652", Locality: "NH-45 / Market"},
	{Name: "Krishnagiri", TamilName: "கிருஷ்ணகிரி", TypeCode: "D", District: "Krishnagiri", Pincode: "635001", Locality: "Hosur Road / Old Pet"},
}

type JobItem struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Organization string `json:"organization"`
	Location     string `json:"location"`
	District     string `json:"district"`
	Salary       string `json:"salary"`
	Deadline     string `json:"deadline"`
	Badge        string `json:"badge"`
	ApplyURL     string `json:"applyUrl"`
}

var defaultJobs = []JobItem{
	{
		ID:           "job-tnpsc-g4",
		Title:        "TNPSC Group 4 & VAO Recruitment 2026",
		Organization: "Tamil Nadu Public Service Commission",
		Location:     "All 38 Districts",
		District:     "Tamil Nadu",
		Salary:       "₹19,500 – ₹71,900",
		Deadline:     "30 days remaining",
		Badge:        "GOVT JOB",
		ApplyURL:     "https://www.tnpsc.gov.in",
	},
	{
		ID:           "job-tn24-reporter",
		Title:        "District Digital Reporter",
		Organization: "TN24 News Network",
		Location:     "Villupuram, Chennai, Madurai",
		District:     "Tamil Nadu",
		Salary:       "₹18,000 – ₹32,000",
		Deadline:     "Walk-in Interview",
		Badge:        "TN24",
		ApplyURL:     "https://www.tn24.in/submit",
	},
	{
		ID:           "job-hosur-ev",
		Title:        "Electric Vehicle Production Engineer",
		Organization: "Hosur Industrial Corridor",
		Location:     "Krishnagiri / Hosur",
		District:     "Krishnagiri",
		Salary:       "₹28,000 – ₹45,000",
		Deadline:     "14 days remaining",
		Badge:        "PRIVATE",
		ApplyURL:     "https://www.tn24.in",
	},
	{
		ID:           "job-cmrl-jr",
		Title:        "Junior Assistant & Data Entry Operator",
		Organization: "Chennai Metro Rail Limited",
		Location:     "Chennai",
		District:     "Chennai",
		Salary:       "₹25,000 – ₹42,000",
		Deadline:     "21 days remaining",
		Badge:        "METRO",
		ApplyURL:     "https://chennaimetrorail.org",
	},
}

func (h *Handler) HandleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	baseURL := "https://www.tn24.in"
	if envURL := strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")); envURL != "" {
		baseURL = strings.TrimRight(envURL, "/")
	}
	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"appName":    "TN24",
		"appVersion": "1.0.0",
		"minAndroid": 24,
		"baseUrl":    baseURL,
		"languages": []map[string]string{
			{"code": "ta", "native": "தமிழ்", "english": "Tamil"},
			{"code": "te", "native": "తెలుగు", "english": "Telugu"},
			{"code": "kn", "native": "ಕನ್ನಡ", "english": "Kannada"},
			{"code": "hi", "native": "हिंदी", "english": "Hindi"},
			{"code": "mr", "native": "मराठी", "english": "Marathi"},
			{"code": "ml", "native": "മലയാളം", "english": "Malayalam"},
			{"code": "gu", "native": "ગુજરાતી", "english": "Gujarati"},
			{"code": "bn", "native": "বাংলা", "english": "Bangla"},
		},
		"features": map[string]bool{
			"comments":        true,
			"likes":           true,
			"dislikes":        true,
			"bookmarks":       true,
			"reports":         true,
			"parentalControl": true,
			"reporterPost":    true,
			"videos":          true,
			"jobs":            true,
			"pincodeLookup":   true,
			"cmsPanel":        true,
		},
		"contact": map[string]string{
			"email":      "tn24now@gmail.com",
			"website":    baseURL,
			"termsUrl":   baseURL + "/terms",
			"privacyUrl": baseURL + "/privacy",
			"aboutUrl":   baseURL + "/about",
			"cmsUrl":     baseURL + "/admin",
		},
	}, "App configuration loaded")
}

func (h *Handler) HandleLocations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if q == "" {
		writeSuccess(w, http.StatusOK, tnLocations, "Locations retrieved")
		return
	}
	isNumeric := true
	for _, ch := range q {
		if ch < '0' || ch > '9' {
			isNumeric = false
			break
		}
	}

	matches := make([]LocationItem, 0)
	for _, loc := range tnLocations {
		if isNumeric {
			if strings.HasPrefix(loc.Pincode, q) || strings.Contains(loc.Pincode, q) {
				matches = append(matches, loc)
			}
			continue
		}
		if strings.Contains(strings.ToLower(loc.Name), q) ||
			strings.Contains(strings.ToLower(loc.TamilName), q) ||
			strings.Contains(strings.ToLower(loc.District), q) ||
			strings.Contains(strings.ToLower(loc.Locality), q) ||
			strings.Contains(loc.Pincode, q) {
			matches = append(matches, loc)
		}
	}
	writeSuccess(w, http.StatusOK, matches, "Filtered locations retrieved")
}

type AppFeedArticle struct {
	ID           string    `json:"id"`
	Slug         string    `json:"slug"`
	Title        string    `json:"title"`
	Summary      string    `json:"summary"`
	Category     string    `json:"category"`
	District     string    `json:"district"`
	Language     string    `json:"language"`
	ContentType  string    `json:"contentType"`
	Thumbnail    string    `json:"thumbnail"`
	SourceURL    string    `json:"sourceUrl"`
	VideoURL     string    `json:"videoUrl,omitempty"`
	IsViral      bool      `json:"isViral"`
	PublishedAt  time.Time `json:"publishedAt"`
	Likes        int64     `json:"likes"`
	Dislikes     int64     `json:"dislikes"`
	CommentCount int64     `json:"commentCount"`
	ShareCount   int64     `json:"shareCount"`
	UserReaction string    `json:"userReaction"`
	IsBookmarked bool      `json:"isBookmarked"`
}

func (h *Handler) HandleFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tab := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("tab")))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	district := strings.TrimSpace(r.URL.Query().Get("district"))
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	hours := parseInt(r.URL.Query().Get("hours"), 0)
	limit := clampInt(parseInt(r.URL.Query().Get("limit"), 30), 1, 100)
	offset := clampInt(parseInt(r.URL.Query().Get("offset"), 0), 0, 10000)

	args := []interface{}{userID}
	where := []string{"c.status = 'APPROVED'"}

	if tab == "viral" {
		where = append(where, "COALESCE(c.is_viral, FALSE) = TRUE")
	}
	if tab == "local" && district != "" {
		args = append(args, "%"+district+"%")
		where = append(where, fmt.Sprintf("d.name ILIKE $%d", len(args)))
	}
	if category != "" && !strings.EqualFold(category, "for_you") && !strings.EqualFold(category, "all") {
		args = append(args, "%"+category+"%")
		where = append(where, fmt.Sprintf("(cat.name ILIKE $%d OR cat.slug ILIKE $%d)", len(args), len(args)))
	}
	if hours > 0 && hours <= 168 {
		args = append(args, hours)
		where = append(where, fmt.Sprintf("COALESCE(c.published_at, c.created_at) >= NOW() - ($%d || ' hours')::INTERVAL", len(args)))
	}
	if q != "" {
		args = append(args, "%"+q+"%")
		idx := len(args)
		where = append(where, fmt.Sprintf("(c.title ILIKE $%d OR COALESCE(c.description, '') ILIKE $%d)", idx, idx))
	}

	args = append(args, limit, offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	query := fmt.Sprintf(`
		SELECT
			c.id::text,
			COALESCE(c.slug, ''),
			c.title,
			COALESCE(c.description, ''),
			COALESCE(cat.name, 'News'),
			COALESCE(d.name, 'Tamil Nadu'),
			COALESCE(c.language, 'ta'),
			c.content_type::text,
			COALESCE(c.thumbnail_url, ''),
			COALESCE(c.source_url, ''),
			COALESCE(c.is_viral, FALSE),
			COALESCE(c.published_at, c.created_at),
			COALESCE((SELECT COUNT(*) FROM app_reactions ar WHERE ar.content_id = c.id::text AND ar.reaction = 'like'), 0) AS likes,
			COALESCE((SELECT COUNT(*) FROM app_reactions ar WHERE ar.content_id = c.id::text AND ar.reaction = 'dislike'), 0) AS dislikes,
			COALESCE((SELECT COUNT(*) FROM app_comments ac WHERE ac.content_id = c.id::text AND ac.is_hidden = FALSE), 0) AS comment_count,
			COALESCE((SELECT share_count FROM app_content_shares acs WHERE acs.content_id = c.id::text), 0) AS share_count,
			COALESCE((SELECT reaction FROM app_reactions ar WHERE ar.content_id = c.id::text AND ar.user_id = $1), '') AS user_reaction,
			CASE WHEN $1 <> '' THEN EXISTS(SELECT 1 FROM app_bookmarks ab WHERE ab.content_id = c.id::text AND ab.user_id = $1) ELSE FALSE END AS is_bookmarked
		FROM content c
		LEFT JOIN categories cat ON cat.id = c.category_id
		LEFT JOIN districts d ON d.id = c.district_id
		WHERE %s
		ORDER BY COALESCE(c.published_at, c.created_at) DESC
		LIMIT $%d OFFSET $%d
	`, strings.Join(where, " AND "), limitIdx, offsetIdx)

	rows, err := h.conn.Query(r.Context(), query, args...)
	if err != nil {
		slog.Error("app feed query failed", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to load feed")
		return
	}
	defer rows.Close()

	items := make([]AppFeedArticle, 0)
	for rows.Next() {
		var it AppFeedArticle
		if err := rows.Scan(
			&it.ID,
			&it.Slug,
			&it.Title,
			&it.Summary,
			&it.Category,
			&it.District,
			&it.Language,
			&it.ContentType,
			&it.Thumbnail,
			&it.SourceURL,
			&it.IsViral,
			&it.PublishedAt,
			&it.Likes,
			&it.Dislikes,
			&it.CommentCount,
			&it.ShareCount,
			&it.UserReaction,
			&it.IsBookmarked,
		); err != nil {
			continue
		}
		items = append(items, it)
	}

	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"items":  items,
		"count":  len(items),
		"limit":  limit,
		"offset": offset,
	}, "App feed retrieved")
}

func (h *Handler) HandleVideos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	limit := clampInt(parseInt(r.URL.Query().Get("limit"), 20), 1, 50)
	offset := clampInt(parseInt(r.URL.Query().Get("offset"), 0), 0, 1000)

	rows, err := h.conn.Query(r.Context(), `
		SELECT
			c.id::text,
			c.title,
			COALESCE(c.description, ''),
			COALESCE(cat.name, 'Video'),
			COALESCE(d.name, 'Tamil Nadu'),
			COALESCE(vl.original_url, c.source_url, ''),
			COALESCE(vl.embed_url, ''),
			COALESCE(c.thumbnail_url, ''),
			COALESCE(c.published_at, c.created_at),
			COALESCE((SELECT COUNT(*) FROM app_reactions ar WHERE ar.content_id = c.id::text AND ar.reaction = 'like'), 0),
			COALESCE((SELECT COUNT(*) FROM app_reactions ar WHERE ar.content_id = c.id::text AND ar.reaction = 'dislike'), 0),
			COALESCE((SELECT COUNT(*) FROM app_comments ac WHERE ac.content_id = c.id::text AND ac.is_hidden = FALSE), 0),
			COALESCE((SELECT reaction FROM app_reactions ar WHERE ar.content_id = c.id::text AND ar.user_id = $1), '')
		FROM content c
		LEFT JOIN video_links vl ON vl.content_id = c.id
		LEFT JOIN categories cat ON cat.id = c.category_id
		LEFT JOIN districts d ON d.id = c.district_id
		WHERE c.status = 'APPROVED' AND c.content_type = 'VIDEO_LINK'
		ORDER BY COALESCE(c.published_at, c.created_at) DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		slog.Error("app videos query failed", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to load videos")
		return
	}
	defer rows.Close()

	type VideoDTO struct {
		ID           string    `json:"id"`
		Title        string    `json:"title"`
		Caption      string    `json:"caption"`
		Tag          string    `json:"tag"`
		District     string    `json:"district"`
		VideoURL     string    `json:"videoUrl"`
		EmbedURL     string    `json:"embedUrl"`
		Thumbnail    string    `json:"thumbnail"`
		PublishedAt  time.Time `json:"publishedAt"`
		Likes        int64     `json:"likes"`
		Dislikes     int64     `json:"dislikes"`
		CommentCount int64     `json:"commentCount"`
		UserReaction string    `json:"userReaction"`
	}
	items := make([]VideoDTO, 0)
	for rows.Next() {
		var v VideoDTO
		if err := rows.Scan(
			&v.ID, &v.Title, &v.Caption, &v.Tag, &v.District,
			&v.VideoURL, &v.EmbedURL, &v.Thumbnail, &v.PublishedAt,
			&v.Likes, &v.Dislikes, &v.CommentCount, &v.UserReaction,
		); err != nil {
			continue
		}
		items = append(items, v)
	}
	writeSuccess(w, http.StatusOK, items, "Videos retrieved")
}

func (h *Handler) HandleJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	district := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("district")))

	jobs := make([]JobItem, 0)
	if h.conn != nil {
		rows, err := h.conn.Query(r.Context(), `
			SELECT id::text, title, organization, location, district, salary, deadline, badge, apply_url
			FROM app_jobs
			WHERE is_active = TRUE
			ORDER BY created_at DESC
		`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var j JobItem
				if scanErr := rows.Scan(&j.ID, &j.Title, &j.Organization, &j.Location, &j.District, &j.Salary, &j.Deadline, &j.Badge, &j.ApplyURL); scanErr == nil {
					jobs = append(jobs, j)
				}
			}
		}
	}
	if len(jobs) == 0 {
		jobs = append(jobs, defaultJobs...)
	}

	filtered := make([]JobItem, 0, len(jobs))
	for _, j := range jobs {
		if district != "" && !strings.EqualFold(j.District, "Tamil Nadu") && !strings.Contains(strings.ToLower(j.District), district) && !strings.Contains(strings.ToLower(j.Location), district) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(j.Title), q) && !strings.Contains(strings.ToLower(j.Organization), q) {
			continue
		}
		filtered = append(filtered, j)
	}
	writeSuccess(w, http.StatusOK, filtered, "Jobs retrieved")
}

func (h *Handler) HandleFeedback(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			UserID     string `json:"userId"`
			Rating     int    `json:"rating"`
			Topic      string `json:"topic"`
			Message    string `json:"message"`
			AppVersion string `json:"appVersion"`
			Language   string `json:"language"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
		req.Message = strings.TrimSpace(req.Message)
		if req.Rating < 1 || req.Rating > 5 {
			writeError(w, http.StatusUnprocessableEntity, "rating must be between 1 and 5")
			return
		}
		if req.Message == "" {
			writeError(w, http.StatusUnprocessableEntity, "message is required")
			return
		}
		if req.UserID == "" {
			req.UserID = "guest"
		}
		if req.Topic == "" {
			req.Topic = "General"
		}
		if req.AppVersion == "" {
			req.AppVersion = "1.0.0"
		}
		if req.Language == "" {
			req.Language = "ta"
		}
		if h.conn == nil {
			writeError(w, http.StatusServiceUnavailable, "Database unavailable")
			return
		}
		var id pgtype.UUID
		err := h.conn.QueryRow(r.Context(), `
			INSERT INTO app_feedback (user_id, rating, topic, message, app_version, language)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`, req.UserID, req.Rating, req.Topic, req.Message, req.AppVersion, req.Language).Scan(&id)
		if err != nil {
			slog.Error("Failed to save feedback", slog.String("error", err.Error()))
			writeError(w, http.StatusInternalServerError, "Failed to save feedback")
			return
		}
		writeSuccess(w, http.StatusCreated, map[string]interface{}{
			"id":     uuidToString(id),
			"rating": req.Rating,
			"topic":  req.Topic,
		}, "Feedback submitted successfully")

	case http.MethodGet:
		if h.conn == nil {
			writeSuccess(w, http.StatusOK, []interface{}{}, "Feedback retrieved")
			return
		}
		rows, err := h.conn.Query(r.Context(), `
			SELECT id::text, user_id, rating, topic, message, app_version, language, created_at
			FROM app_feedback
			ORDER BY created_at DESC
			LIMIT 50
		`)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to load feedback")
			return
		}
		defer rows.Close()
		type fbItem struct {
			ID         string    `json:"id"`
			UserID     string    `json:"userId"`
			Rating     int       `json:"rating"`
			Topic      string    `json:"topic"`
			Message    string    `json:"message"`
			AppVersion string    `json:"appVersion"`
			Language   string    `json:"language"`
			CreatedAt  time.Time `json:"createdAt"`
		}
		items := make([]fbItem, 0)
		for rows.Next() {
			var it fbItem
			if scanErr := rows.Scan(&it.ID, &it.UserID, &it.Rating, &it.Topic, &it.Message, &it.AppVersion, &it.Language, &it.CreatedAt); scanErr == nil {
				items = append(items, it)
			}
		}
		writeSuccess(w, http.StatusOK, items, "Feedback retrieved")

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) HandlePostArticle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req struct {
		Title        string `json:"title"`
		Summary      string `json:"summary"`
		Category     string `json:"category"`
		District     string `json:"district"`
		Language     string `json:"language"`
		AuthorUserID string `json:"authorUserId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Summary = strings.TrimSpace(req.Summary)
	if req.Title == "" || req.Summary == "" {
		writeError(w, http.StatusUnprocessableEntity, "title and summary are required")
		return
	}
	if req.Language == "" {
		req.Language = "ta"
	}
	if req.Category == "" {
		req.Category = "News"
	}
	if req.District == "" {
		req.District = "Tamil Nadu"
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	ctx := r.Context()
	var catID, distID pgtype.UUID
	_ = h.conn.QueryRow(ctx, `SELECT id FROM categories WHERE slug ILIKE $1 OR name ILIKE $1 LIMIT 1`, req.Category).Scan(&catID)
	if !catID.Valid {
		_ = h.conn.QueryRow(ctx, `SELECT id FROM categories LIMIT 1`).Scan(&catID)
	}
	_ = h.conn.QueryRow(ctx, `SELECT id FROM districts WHERE name ILIKE $1 LIMIT 1`, req.District).Scan(&distID)
	if !distID.Valid {
		_ = h.conn.QueryRow(ctx, `SELECT id FROM districts LIMIT 1`).Scan(&distID)
	}

	var authorID pgtype.UUID
	if req.AuthorUserID != "" {
		_ = authorID.Scan(req.AuthorUserID)
	}

	var newID pgtype.UUID
	err := h.conn.QueryRow(ctx, `
		INSERT INTO content (title, description, content_type, category_id, district_id, author_user_id, status, language, source_type)
		VALUES ($1, $2, 'STORY', $3, $4, $5, 'PENDING', $6, 'CITIZEN_REPORTER')
		RETURNING id
	`, req.Title, req.Summary, catID, distID, authorID, req.Language).Scan(&newID)
	if err != nil {
		slog.Error("Failed to create reporter article", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to submit article for review")
		return
	}

	writeSuccess(w, http.StatusCreated, map[string]interface{}{
		"id":     uuidToString(newID),
		"status": "PENDING",
		"title":  req.Title,
	}, "Article submitted for CMS approval")
}

func (h *Handler) HandleCMSOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	ctx := r.Context()
	var approved, pending, openReports, openFlags, totalLikes, totalDislikes, totalComments, feedbackCount int64
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM content WHERE status = 'APPROVED'`).Scan(&approved)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM content WHERE status = 'PENDING'`).Scan(&pending)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_content_reports WHERE status = 'OPEN'`).Scan(&openReports)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_comment_flags WHERE status = 'OPEN'`).Scan(&openFlags)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_reactions WHERE reaction = 'like'`).Scan(&totalLikes)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_reactions WHERE reaction = 'dislike'`).Scan(&totalDislikes)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_comments WHERE is_hidden = FALSE`).Scan(&totalComments)
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_feedback`).Scan(&feedbackCount)

	writeSuccess(w, http.StatusOK, map[string]int64{
		"approvedArticles": approved,
		"pendingApprovals": pending,
		"openReports":      openReports,
		"flaggedComments":  openFlags,
		"totalLikes":       totalLikes,
		"totalDislikes":    totalDislikes,
		"totalComments":    totalComments,
		"feedbackCount":    feedbackCount,
	}, "CMS overview loaded")
}

func (h *Handler) HandleCMSReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	ctx := r.Context()

	type StoryReport struct {
		ID         string    `json:"id"`
		ContentID  string    `json:"contentId"`
		ReporterID string    `json:"reporterId"`
		Reason     string    `json:"reason"`
		Details    string    `json:"details"`
		Status     string    `json:"status"`
		CreatedAt  time.Time `json:"createdAt"`
	}
	storyReports := make([]StoryReport, 0)
	rows, err := h.conn.Query(ctx, `
		SELECT id::text, content_id, reporter_id, reason, details, status, created_at
		FROM app_content_reports
		ORDER BY created_at DESC LIMIT 50
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var it StoryReport
			if scanErr := rows.Scan(&it.ID, &it.ContentID, &it.ReporterID, &it.Reason, &it.Details, &it.Status, &it.CreatedAt); scanErr == nil {
				storyReports = append(storyReports, it)
			}
		}
	}

	type CommentFlag struct {
		ID          string    `json:"id"`
		CommentID   string    `json:"commentId"`
		CommentBody string    `json:"commentBody"`
		ReporterID  string    `json:"reporterId"`
		Reason      string    `json:"reason"`
		Status      string    `json:"status"`
		CreatedAt   time.Time `json:"createdAt"`
	}
	commentFlags := make([]CommentFlag, 0)
	fRows, err := h.conn.Query(ctx, `
		SELECT f.id::text, f.comment_id::text, COALESCE(c.body, ''), f.reporter_id, f.reason, f.status, f.created_at
		FROM app_comment_flags f
		LEFT JOIN app_comments c ON c.id = f.comment_id
		ORDER BY f.created_at DESC LIMIT 50
	`)
	if err == nil {
		defer fRows.Close()
		for fRows.Next() {
			var it CommentFlag
			if scanErr := fRows.Scan(&it.ID, &it.CommentID, &it.CommentBody, &it.ReporterID, &it.Reason, &it.Status, &it.CreatedAt); scanErr == nil {
				commentFlags = append(commentFlags, it)
			}
		}
	}

	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"storyReports": storyReports,
		"commentFlags": commentFlags,
	}, "CMS reports loaded")
}

func (h *Handler) HandleCMSResolveReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req struct {
		Type        string `json:"type"`   // 'story' | 'comment'
		ID          string `json:"id"`     // report or flag UUID
		Action      string `json:"action"` // 'resolve' | 'dismiss' | 'hide_comment'
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if req.ID == "" || (req.Type != "story" && req.Type != "comment") {
		writeError(w, http.StatusUnprocessableEntity, "valid type ('story'|'comment') and id are required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}
	ctx := r.Context()
	newStatus := "RESOLVED"
	if strings.EqualFold(req.Action, "dismiss") {
		newStatus = "DISMISSED"
	}

	if req.Type == "story" {
		_, err := h.conn.Exec(ctx, `UPDATE app_content_reports SET status = $2 WHERE id::text = $1`, req.ID, newStatus)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to resolve report")
			return
		}
	} else {
		_, err := h.conn.Exec(ctx, `UPDATE app_comment_flags SET status = $2 WHERE id::text = $1`, req.ID, newStatus)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to resolve comment flag")
			return
		}
		if strings.EqualFold(req.Action, "hide_comment") {
			_, _ = h.conn.Exec(ctx, `
				UPDATE app_comments SET is_hidden = TRUE
				WHERE id = (SELECT comment_id FROM app_comment_flags WHERE id::text = $1)
			`, req.ID)
		}
	}

	writeSuccess(w, http.StatusOK, map[string]string{
		"type":   req.Type,
		"id":     req.ID,
		"status": newStatus,
	}, "Moderation report updated")
}

func parseInt(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}

func clampInt(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func uuidToString(uuid pgtype.UUID) string {
	if !uuid.Valid {
		return ""
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", uuid.Bytes[0:4], uuid.Bytes[4:6], uuid.Bytes[6:8], uuid.Bytes[8:10], uuid.Bytes[10:])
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
