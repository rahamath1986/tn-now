package portal

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"tn-now/server/internal/config"
	"tn-now/server/internal/db"
	"tn-now/server/internal/scraper"
)

type PortalHandler struct {
	q    *db.Queries
	conn *pgxpool.Pool
	cfg  *config.Config
}

func NewPortalHandler(q *db.Queries, conn *pgxpool.Pool, cfg ...*config.Config) *PortalHandler {
	var c *config.Config
	if len(cfg) > 0 {
		c = cfg[0]
	}
	return &PortalHandler{q: q, conn: conn, cfg: c}
}

type ArticleItem struct {
	ID             string    `json:"id"`
	Slug           string    `json:"slug"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	ContentType    string    `json:"contentType"`
	SourceURL      string    `json:"sourceUrl"`
	District       string    `json:"district"`
	Category       string    `json:"category"`
	Language       string    `json:"language"`
	Status         string    `json:"status"`
	VideoID        string    `json:"videoId"`
	VideoURL       string    `json:"videoUrl"`
	VideoType      string    `json:"videoType"`
	Thumbnail      string    `json:"thumbnail"`
	CreatedAt      time.Time `json:"createdAt"`
	IsViral        bool      `json:"isViral"`
	Author         string    `json:"author"`
	SourceType     string    `json:"sourceType,omitempty"`
	AuthorUsername string    `json:"authorUsername,omitempty"`
}

// articleURL returns the full canonical URL for an article, preferring clean SEO /news/<slug> URLs.
func articleURL(base, slug, id string) string {
	if slug != "" {
		return fmt.Sprintf("%s/news/%s", base, slug)
	}
	if id != "" {
		shortID := id
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		return fmt.Sprintf("%s/news/news-%s", base, shortID)
	}
	return fmt.Sprintf("%s/", base)
}

// articlePath returns the path component for an article (/news/<slug> or fallback /news/news-<short-id>).
func articlePath(slug, id string) string {
	if slug != "" {
		return fmt.Sprintf("/news/%s", slug)
	}
	if id != "" {
		shortID := id
		if len(shortID) > 8 {
			shortID = shortID[:8]
		}
		return fmt.Sprintf("/news/news-%s", shortID)
	}
	return "/"
}

type AdBannerSlot struct {
	Type     string       `json:"type"` // "brand" or "article"
	Article  *ArticleItem `json:"article,omitempty"`
	AssetURL string       `json:"assetUrl,omitempty"`
}

type EventItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	District    string `json:"district"`
	Venue       string `json:"venue"`
	Badge       string `json:"badge"`
	BadgeColor  string `json:"badgeColor"`
	DateDisplay string `json:"dateDisplay"`
	Countdown   string `json:"countdown"`
	Status      string `json:"status"`
	Description string `json:"description"`
}

type PortalFeedResponse struct {
	Hero           *ArticleItem             `json:"hero"`
	HeroTeasers    []ArticleItem            `json:"heroTeasers"`
	LeftFeed       []ArticleItem            `json:"leftFeed"`
	PressReleases  []ArticleItem            `json:"pressReleases"`
	CenterArticles []ArticleItem            `json:"centerArticles"`
	MostRead       []ArticleItem            `json:"mostRead"`
	Districts      []string                 `json:"districts"`
	Categories     []string                 `json:"categories"`
	TotalCount     int                      `json:"totalCount"`
	ViralCount     int                      `json:"viralCount"`
	Banners        map[string]*AdBannerSlot `json:"banners,omitempty"`
	Events         []EventItem              `json:"events,omitempty"`
}

func (h *PortalHandler) RegisterRoutes(mux *http.ServeMux) {
	// "/" is the canonical homepage — served directly from main.go.
	// "/portal" is kept as a legacy alias with a permanent redirect to preserve any
	// old bookmarks, social shares, and search-indexed URLs.
	mux.HandleFunc("/portal", func(w http.ResponseWriter, r *http.Request) {
		postID := strings.TrimSpace(r.URL.Query().Get("post"))
		district := strings.TrimSpace(r.URL.Query().Get("district"))
		category := strings.TrimSpace(r.URL.Query().Get("category"))
		if category == "" {
			category = strings.TrimSpace(r.URL.Query().Get("cat"))
		}

		if postID != "" {
			if h.conn != nil {
				var targetSlug, title string
				err := h.conn.QueryRow(r.Context(), "SELECT COALESCE(slug, ''), title FROM content WHERE id::text = $1 LIMIT 1", postID).Scan(&targetSlug, &title)
				if err == nil {
					if targetSlug == "" && title != "" {
						targetSlug = scraper.GenerateArticleSlug(title, postID)
						_, _ = h.conn.Exec(r.Context(), "UPDATE content SET slug = $1 WHERE id::text = $2", targetSlug, postID)
					}
					if targetSlug != "" {
						http.Redirect(w, r, "/news/"+targetSlug, http.StatusMovedPermanently)
						return
					}
				}
			}
			http.Redirect(w, r, "/", http.StatusMovedPermanently)
			return
		}
		if district != "" && district != "All Districts" && district != "ALL" && district != "TN-ALL / REGIONAL" {
			if slug := districtToSlug(district); slug != "" {
				if _, _, ok := resolveDistrictSlug(slug); ok {
					http.Redirect(w, r, "/district/"+slug, http.StatusMovedPermanently)
					return
				}
			}
		}
		if category != "" && category != "All" && category != "ALL" {
			if strings.EqualFold(category, "User Corner") || strings.EqualFold(category, "user-corner") {
				http.Redirect(w, r, "/user-corner", http.StatusMovedPermanently)
				return
			}
			if slug := categoryToSlug(category); slug != "" {
				if _, _, ok := resolveCategorySlug(slug); ok {
					http.Redirect(w, r, "/category/"+slug, http.StatusMovedPermanently)
					return
				}
			}
		}

		// Preserve remaining query params (search, viral, etc.) on redirect
		target := "/"
		if r.URL.RawQuery != "" {
			target = "/?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
	})

	// SEO Clean Landing & Article Pages
	mux.HandleFunc("/news/", h.HandleNewsArticlePage)
	mux.HandleFunc("/district/", h.HandleDistrictPage)
	mux.HandleFunc("/category/", h.HandleCategoryPage)

	mux.HandleFunc("/api/portal/feed", h.HandlePortalFeed)
	mux.HandleFunc("/api/portal/post", h.HandleGetSinglePost)
	mux.HandleFunc("/assets/brand/", h.HandleBrandAssets)
	mux.HandleFunc("/portal/assets/brand/", h.HandleBrandAssets) // legacy asset path alias
	mux.HandleFunc("/portal/assets/", h.HandleBrandAssets)       // legacy asset path alias
	mux.HandleFunc("/assets/", h.HandleBrandAssets)
	mux.HandleFunc("/admin/assets/", h.HandleBrandAssets)

	// Favicon & Application Icon Endpoints
	mux.HandleFunc("/favicon.ico", h.HandleFavicon)
	mux.HandleFunc("/favicon.svg", h.HandleFavicon)
	mux.HandleFunc("/apple-touch-icon.png", h.HandleFavicon)
	mux.HandleFunc("/apple-touch-icon-precomposed.png", h.HandleFavicon)

	// SEO Crawler & Indexing Endpoints
	mux.HandleFunc("/robots.txt", h.HandleRobotsTxt)
	mux.HandleFunc("/sitemap-index.xml", h.HandleSitemapIndexXML)
	mux.HandleFunc("/sitemapindex.xml", h.HandleSitemapIndexXML)
	mux.HandleFunc("/sitemap.xml", h.HandleSitemapXML)
	mux.HandleFunc("/sitemap-news.xml", h.HandleNewsSitemapXML)
	mux.HandleFunc("/sitemap-video.xml", h.HandleVideoSitemapXML)
	mux.HandleFunc("/video-sitemap.xml", h.HandleVideoSitemapXML)
	mux.HandleFunc("/rss.xml", h.HandleRSSFeed)
	mux.HandleFunc("/feed.xml", h.HandleRSSFeed)
	mux.HandleFunc("/feed", h.HandleRSSFeed)

	// AdSense & Google Publisher Center required static pages
	mux.HandleFunc("/privacy", h.HandlePrivacyPolicy)
	mux.HandleFunc("/terms", h.HandleTermsOfService)
	mux.HandleFunc("/terms-of-service", h.HandleTermsOfService)
	mux.HandleFunc("/about", h.HandleAboutUs)
	mux.HandleFunc("/contact", h.HandleContactUs)
	mux.HandleFunc("/editorial", h.HandleEditorialPolicy)

	// ads.txt — required by Google AdSense to authorize ad sellers
	mux.HandleFunc("/ads.txt", h.HandleAdsTxt)

	// User Corner & Citizen Journalism routes
	h.RegisterUserCornerRoutes(mux)
}

func (h *PortalHandler) HandlePortalPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=120, stale-while-revalidate=300")

	postID := strings.TrimSpace(r.URL.Query().Get("post"))
	district := strings.TrimSpace(r.URL.Query().Get("district"))
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	if category == "" {
		category = strings.TrimSpace(r.URL.Query().Get("cat"))
	}
	searchQuery := strings.TrimSpace(r.URL.Query().Get("q"))
	isViral := strings.TrimSpace(r.URL.Query().Get("viral")) == "true"

	// 301 Permanent Redirect for post query parameter -> clean canonical /news/<slug> URL
	if postID != "" && h.conn != nil {
		var targetSlug, title string
		err := h.conn.QueryRow(r.Context(), "SELECT COALESCE(slug, ''), title FROM content WHERE id::text = $1 LIMIT 1", postID).Scan(&targetSlug, &title)
		if err == nil {
			if targetSlug == "" && title != "" {
				targetSlug = scraper.GenerateArticleSlug(title, postID)
				_, _ = h.conn.Exec(r.Context(), "UPDATE content SET slug = $1 WHERE id::text = $2", targetSlug, postID)
			}
			if targetSlug != "" {
				http.Redirect(w, r, "/news/"+targetSlug, http.StatusMovedPermanently)
				return
			}
		} else {
			// Specified post does not exist or was deleted -> return 404 to avoid Soft 404 indexing
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(renderArticleNotFoundHTML()))
			return
		}
	}

	// 301 Permanent Redirect for district query parameter -> clean canonical URL (only if valid TN district)
	if postID == "" && district != "" && district != "All Districts" && district != "ALL" && district != "TN-ALL / REGIONAL" {
		if slug := districtToSlug(district); slug != "" {
			if _, _, ok := resolveDistrictSlug(slug); ok {
				http.Redirect(w, r, "/district/"+slug, http.StatusMovedPermanently)
				return
			}
		}
	}

	// 301 Permanent Redirect for category query parameter -> clean canonical URL (only if valid category)
	if postID == "" && category != "" && category != "All" && category != "ALL" {
		if strings.EqualFold(category, "User Corner") || strings.EqualFold(category, "user-corner") {
			http.Redirect(w, r, "/user-corner", http.StatusMovedPermanently)
			return
		}
		if slug := categoryToSlug(category); slug != "" {
			if _, _, ok := resolveCategorySlug(slug); ok {
				http.Redirect(w, r, "/category/"+slug, http.StatusMovedPermanently)
				return
			}
		}
	}

	pageHTML := RenderPortalPage()

	if postID != "" && h.conn != nil {
		pageHTML = h.injectPostMetadata(r.Context(), pageHTML, postID, r)
	} else if district != "" && district != "All Districts" && district != "ALL" && district != "TN-ALL / REGIONAL" {
		pageHTML = h.injectDistrictMetadata(pageHTML, district, r)
	} else if category != "" && category != "All" && category != "ALL" {
		pageHTML = h.injectCategoryMetadata(pageHTML, category, r)
	} else if isViral {
		pageHTML = h.injectViralMetadata(pageHTML, r)
		if h.conn != nil {
			pageHTML = h.injectViralArchiveContent(r.Context(), pageHTML)
		}
	} else if searchQuery != "" {
		pageHTML = h.injectSearchMetadata(pageHTML, searchQuery, r)
	} else {
		// Plain homepage: inject server-rendered archive, 38-district directory,
		// and visible FAQs + FAQPage/CollectionPage JSON-LD so crawlers see rich content without JS.
		pageHTML = h.injectHomepageArchiveContent(r.Context(), pageHTML)
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(pageHTML))
}

// renderArticleNotFoundHTML returns a clean, mobile-responsive 404 error page
// with noindex to prevent Soft 404 indexing by Googlebot.
func renderArticleNotFoundHTML() string {
	return `<!DOCTYPE html><html lang="ta"><head><meta charset="UTF-8"><title>Article Not Found | TN24 News</title><meta name="robots" content="noindex, follow"><link rel="shortcut icon" href="/favicon.ico"></head><body style="background:#080f1c;color:#f8fafc;font-family:system-ui,sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;"><div style="text-align:center;padding:20px;"><h1 style="font-size:2rem;color:#ef4444;margin-bottom:8px;">404 — செய்தி கிடைக்கவில்லை</h1><p style="color:#94a3b8;margin-bottom:20px;">நீங்கள் தேடிய செய்தி மாற்றப்பட்டிருக்கலாம் அல்லது நீக்கப்பட்டிருக்கலாம்.</p><a href="/" style="display:inline-block;padding:10px 20px;background:#1557bf;color:#fff;text-decoration:none;border-radius:6px;font-weight:700;">முகப்புப் பக்கம் செல்க →</a></div></body></html>`
}

// HandleNewsArticlePage handles clean article URLs (/news/<slug>).
// Resolves the article by slug or ID fallback, serves deterministic metadata & SSR content,
// and enforces canonical 301 redirects if an alternate or outdated slug was requested.
func (h *PortalHandler) HandleNewsArticlePage(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/news/")
	slug = strings.Trim(slug, "/")
	if slug == "" {
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
		return
	}

	pageHTML := RenderPortalPage()
	if h.conn == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(pageHTML))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var postID, title, desc, thumb, district, category, lang, status string
	var vidPlatform, vidID, vidURL string
	var vidDuration int
	var sourceURL, actualSlug string
	var pubAt, createdAt time.Time
	var srcType, authorFullName, authorUsername string

	shortID := scraper.ExtractShortID(slug)

	err := h.conn.QueryRow(ctx, `
		SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
		       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
		       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'),
		       COALESCE(c.language, 'ta'), COALESCE(c.status, 'PUBLISHED'),
		       COALESCE(c.published_at, c.created_at), c.created_at,
		       COALESCE(vl.platform, ''), COALESCE(vl.external_video_id, ''),
		       COALESCE(vl.canonical_url, ''), COALESCE(vl.duration_seconds, 0),
		       COALESCE(c.source_url, ''), COALESCE(c.slug, ''),
		       COALESCE(c.source_type, 'SCRAPER'),
		       COALESCE(up.full_name, u.username, ''),
		       COALESCE(u.username, '')
		FROM content c
		LEFT JOIN video_links vl ON c.id = vl.content_id
		LEFT JOIN stories s ON c.id = s.content_id
		LEFT JOIN photos p ON c.id = p.content_id
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN users u ON c.author_user_id = u.id
		LEFT JOIN user_profiles up ON u.id = up.user_id
		WHERE c.slug = $1 OR c.id::text = $1 OR ($2 != '' AND c.id::text LIKE $2 || '%')
		LIMIT 1
	`, slug, shortID).Scan(&postID, &title, &desc, &thumb, &district, &category, &lang, &status, &pubAt, &createdAt, &vidPlatform, &vidID, &vidURL, &vidDuration, &sourceURL, &actualSlug, &srcType, &authorFullName, &authorUsername)

	if err != nil || strings.TrimSpace(title) == "" || (status != "" && !strings.EqualFold(status, "PUBLISHED")) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(renderArticleNotFoundHTML()))
		return
	}

	// 301 Permanent Redirect to canonical slug if accessed via short ID or alternate slug
	if actualSlug != "" && slug != actualSlug {
		http.Redirect(w, r, "/news/"+actualSlug, http.StatusMovedPermanently)
		return
	}

	canonicalSlug := actualSlug
	if canonicalSlug == "" {
		canonicalSlug = slug
	}

	pageHTML = h.InjectPostMetadataValues(ctx, pageHTML, postID, title, desc, thumb, district, category, lang, pubAt, createdAt, vidPlatform, vidID, vidURL, vidDuration, r, sourceURL, canonicalSlug, authorFullName, authorUsername)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=120")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(pageHTML))
}

func (h *PortalHandler) HandleGetSinglePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Method not allowed"})
		return
	}

	postID := strings.TrimSpace(r.URL.Query().Get("id"))
	slug := strings.TrimSpace(r.URL.Query().Get("slug"))
	if postID == "" && slug == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Missing article id or slug"})
		return
	}

	if h.conn == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Database not connected"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var it ArticleItem
	var cid pgtype.UUID
	var srcType, authorFullName, authorUsername string
	err := h.conn.QueryRow(ctx, `
		SELECT c.id, c.title, COALESCE(s.body, c.description, ''), c.content_type, COALESCE(c.source_url, ''),
		       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), c.status,
		       COALESCE(vl.external_video_id, ''), COALESCE(vl.canonical_url, ''), COALESCE(vl.platform, ''),
		       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
		       COALESCE(c.published_at, c.created_at), COALESCE(c.is_viral, false),
		       COALESCE(c.slug, ''),
		       COALESCE(c.source_type, 'SCRAPER'),
		       COALESCE(up.full_name, u.username, ''),
		       COALESCE(u.username, '')
		FROM content c
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN video_links vl ON c.id = vl.content_id
		LEFT JOIN stories s ON c.id = s.content_id
		LEFT JOIN photos p ON c.id = p.content_id
		LEFT JOIN users u ON c.author_user_id = u.id
		LEFT JOIN user_profiles up ON u.id = up.user_id
		WHERE ($1 != '' AND c.id::text = $1) OR ($2 != '' AND c.slug = $2)
		LIMIT 1
	`, postID, slug).Scan(&cid, &it.Title, &it.Description, &it.ContentType, &it.SourceURL,
		&it.District, &it.Category, &it.Status, &it.VideoID, &it.VideoURL, &it.VideoType, &it.Thumbnail, &it.CreatedAt, &it.IsViral, &it.Slug,
		&srcType, &authorFullName, &authorUsername)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Article not found"})
		return
	}

	it.ID = fmtUUID(cid)
	if it.Slug == "" {
		it.Slug = scraper.GenerateArticleSlug(it.Title, it.ID)
	}
	it.Title = scraper.CleanHTML(it.Title)
	it.Description = sanitizeEditorialDescription(scraper.CleanHTML(it.Description), it.Title, it.District)
	it.Language = scraper.DetectLanguage(it.Title + " " + it.Description)
	if strings.TrimSpace(it.Thumbnail) == "" {
		it.Thumbnail = scraper.GetFallbackImageWithPerson(it.Title, it.District, it.Category)
	}
	it.SourceType = srcType
	it.AuthorUsername = authorUsername
	if srcType == "USER" {
		if authorFullName != "" {
			it.Author = authorFullName
		} else if authorUsername != "" {
			it.Author = authorUsername
		} else {
			it.Author = "வாசகர் நிருபர்"
		}
	} else {
		it.Author = "TN24 செய்திக் குழு"
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=120, s-maxage=300, stale-while-revalidate=600")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    it,
	})
}

func (h *PortalHandler) injectPostMetadata(ctx context.Context, baseHTML string, postID string, r *http.Request) string {
	if h.conn == nil {
		return baseHTML
	}
	var title, desc, thumb, district, category, lang string
	var vidPlatform, vidID, vidURL string
	var vidDuration int
	var sourceURL, slug string
	var pubAt, createdAt time.Time
	err := h.conn.QueryRow(ctx, `
		SELECT c.title, COALESCE(s.body, c.description, ''),
		       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
		       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'),
		       COALESCE(c.language, 'ta'),
		       COALESCE(c.published_at, c.created_at), c.created_at,
		       COALESCE(vl.platform, ''), COALESCE(vl.external_video_id, ''),
		       COALESCE(vl.canonical_url, ''), COALESCE(vl.duration_seconds, 0),
		       COALESCE(c.source_url, ''), COALESCE(c.slug, '')
		FROM content c
		LEFT JOIN video_links vl ON c.id = vl.content_id
		LEFT JOIN stories s ON c.id = s.content_id
		LEFT JOIN photos p ON c.id = p.content_id
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		WHERE c.id::text = $1 AND c.status = 'PUBLISHED'
		LIMIT 1
	`, postID).Scan(&title, &desc, &thumb, &district, &category, &lang, &pubAt, &createdAt, &vidPlatform, &vidID, &vidURL, &vidDuration, &sourceURL, &slug)

	if err != nil || strings.TrimSpace(title) == "" {
		return baseHTML
	}

	return h.InjectPostMetadataValues(ctx, baseHTML, postID, title, desc, thumb, district, category, lang, pubAt, createdAt, vidPlatform, vidID, vidURL, vidDuration, r, sourceURL, slug)
}

// InjectPostMetadataValues handles deterministic metadata injection for an article.
func (h *PortalHandler) InjectPostMetadataValues(ctx context.Context, baseHTML string, postID, title, desc, thumb, district, category, lang string, pubAt, createdAt time.Time, vidPlatform, vidID, vidURL string, vidDuration int, r *http.Request, sourceURL ...string) string {
	cleanTitle := cleanHeadlineForSEO(title)
	if cleanTitle == "" {
		cleanTitle = scraper.CleanHTML(title)
	}
	cleanTitleEscaped := html.EscapeString(cleanTitle)

	rawUnexpanded := strings.TrimSpace(scraper.CleanHTML(desc))
	isSyntheticStub := rawUnexpanded == "" || strings.HasPrefix(rawUnexpanded, "Report from ") || strings.Contains(rawUnexpanded, "Full coverage: http")

	rawCleanDesc := sanitizeEditorialDescription(rawUnexpanded, cleanTitle, district)
	rawCleanDesc = strings.TrimSpace(rawCleanDesc)

	// metaDesc is non-repetitive and word-boundary truncated (~158 runes) for high SERP CTR
	metaDesc := buildArticleMetaDescription(cleanTitle, rawCleanDesc, district, category, lang)
	metaDescEscaped := html.EscapeString(metaDesc)

	var slug string
	if len(sourceURL) > 1 && sourceURL[1] != "" {
		slug = sourceURL[1]
	}
	if slug == "" {
		slug = scraper.GenerateArticleSlug(cleanTitle, postID)
	}

	fullPostURL := fmt.Sprintf("https://www.tn24.in/news/%s", slug)

	hasVideo := vidID != "" || vidURL != ""
	var embedURL, contentURL string
	if hasVideo {
		contentURL = vidURL
		if vidPlatform == "youtube" || strings.Contains(vidURL, "youtube.com") || strings.Contains(vidURL, "youtu.be") || (vidID != "" && !strings.HasPrefix(vidID, "vid_") && !strings.HasPrefix(vidID, "bbc_")) {
			embedURL = fmt.Sprintf("https://www.youtube.com/embed/%s", vidID)
			if contentURL == "" {
				contentURL = fmt.Sprintf("https://www.youtube.com/watch?v=%s", vidID)
			}
		} else if vidPlatform == "bbc" || strings.Contains(vidURL, "bbc.com") {
			embedURL = vidURL
			if !strings.Contains(embedURL, "/embed") && vidID != "" {
				embedURL = fmt.Sprintf("https://www.bbc.com/ws/av-embeds/articles/%s/ta", vidID)
			}
		} else if vidURL != "" {
			embedURL = vidURL
		}
	}

	if strings.TrimSpace(thumb) == "" {
		if hasVideo && vidPlatform == "youtube" && vidID != "" {
			thumb = fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", vidID)
		} else {
			thumb = scraper.GetFallbackImageWithPerson(cleanTitle, district, category)
		}
	}
	if strings.HasPrefix(thumb, "/") {
		thumb = fmt.Sprintf("https://www.tn24.in%s", thumb)
	}

	// Compute dateMod early — needed for article OG timestamps and NewsArticle schema
	dateMod := createdAt
	if !pubAt.IsZero() && pubAt.After(dateMod) {
		dateMod = pubAt
	}

	// 0. Replace canonical URL
	reCanonical := regexp.MustCompile(`(?i)<link rel="canonical" href=".*?">`)
	baseHTML = reCanonical.ReplaceAllString(baseHTML, fmt.Sprintf(`<link rel="canonical" href="%s">`, fullPostURL))

	// 1. Replace <title> with keyword, district & category optimized title for maximum SERP CTR
	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	articleTitleTag := buildArticleTitleTag(cleanTitle, district, category)
	baseHTML = reTitle.ReplaceAllString(baseHTML, articleTitleTag)

	// Thin-content guard: prevent synthetic/empty text stubs without video from polluting Google's index
	if isSyntheticStub && !hasVideo {
		reRobots := regexp.MustCompile(`(?i)<meta name="robots" content=".*?">`)
		if reRobots.MatchString(baseHTML) {
			baseHTML = reRobots.ReplaceAllString(baseHTML, `<meta name="robots" content="noindex, follow">`)
		} else {
			baseHTML = strings.Replace(baseHTML, "</head>", `<meta name="robots" content="noindex, follow"></head>`, 1)
		}
	}

	// Avoid duplicate LCP downloads: downgrade background homepage shell heroImage to lazy on article URLs
	baseHTML = strings.Replace(
		baseHTML,
		`id="heroImage" src="https://images.unsplash.com/photo-1585829365295-ab7cd400c167?w=1200" alt="தலைப்புச் செய்தி" width="1200" height="675" loading="eager" fetchpriority="high"`,
		`id="heroImage" src="https://images.unsplash.com/photo-1585829365295-ab7cd400c167?w=1200" alt="தலைப்புச் செய்தி" width="1200" height="675" loading="lazy" decoding="async"`,
		1,
	)

	// 2. Replace meta description
	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="description" content="%s">`, metaDescEscaped))

	// 3. Replace og:title
	reOgTitle := regexp.MustCompile(`(?i)<meta property="og:title" content=".*?">`)
	baseHTML = reOgTitle.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:title" content="%s | TN24">`, cleanTitleEscaped))

	// 4. Replace og:description
	reOgDesc := regexp.MustCompile(`(?i)<meta property="og:description" content=".*?">`)
	baseHTML = reOgDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:description" content="%s">`, metaDescEscaped))

	// 5. Replace og:url
	reOgURL := regexp.MustCompile(`(?i)<meta property="og:url" content=".*?">`)
	baseHTML = reOgURL.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:url" content="%s">`, fullPostURL))

	// 6. Replace og:image
	reOgImg := regexp.MustCompile(`(?i)<meta property="og:image" content=".*?">`)
	baseHTML = reOgImg.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:image" content="%s">`, html.EscapeString(thumb)))

	// 7. Replace twitter tags
	reTwTitle := regexp.MustCompile(`(?i)<meta name="twitter:title" content=".*?">`)
	baseHTML = reTwTitle.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:title" content="%s | TN24">`, cleanTitleEscaped))

	reTwDesc := regexp.MustCompile(`(?i)<meta name="twitter:description" content=".*?">`)
	baseHTML = reTwDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:description" content="%s">`, metaDescEscaped))

	reTwImg := regexp.MustCompile(`(?i)<meta name="twitter:image" content=".*?">`)
	baseHTML = reTwImg.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:image" content="%s">`, html.EscapeString(thumb)))

	// A1+A2: Article OG type, timestamps, section & tags — Google Discover & Facebook freshness signals
	reOgType := regexp.MustCompile(`(?i)<meta property="og:type" content=".*?">`)
	if hasVideo && embedURL != "" {
		baseHTML = reOgType.ReplaceAllString(baseHTML, `<meta property="og:type" content="video.other">`)
	} else {
		baseHTML = reOgType.ReplaceAllString(baseHTML, `<meta property="og:type" content="article">`)
	}

	articleOGTags := fmt.Sprintf(`
    <meta property="article:published_time" content="%s">
    <meta property="article:modified_time" content="%s">
    <meta property="article:section" content="%s">
    <meta property="article:tag" content="%s">
    <meta property="article:tag" content="Tamil Nadu News">
    <meta property="article:tag" content="TN24">
    <meta property="article:tag" content="தமிழ் செய்திகள்">
</head>`, pubAt.Format(time.RFC3339), dateMod.Format(time.RFC3339), html.EscapeString(category), html.EscapeString(district))
	baseHTML = strings.Replace(baseHTML, "</head>", articleOGTags, 1)

	if hasVideo && embedURL != "" {
		reTwCard := regexp.MustCompile(`(?i)<meta name="twitter:card" content=".*?">`)
		baseHTML = reTwCard.ReplaceAllString(baseHTML, `<meta name="twitter:card" content="player">`)

		videoMetaTags := fmt.Sprintf(`
    <meta property="og:video" content="%s">
    <meta property="og:video:url" content="%s">
    <meta property="og:video:secure_url" content="%s">
    <meta property="og:video:type" content="text/html">
    <meta property="og:video:width" content="1280">
    <meta property="og:video:height" content="720">
    <meta name="twitter:player" content="%s">
    <meta name="twitter:player:width" content="1280">
    <meta name="twitter:player:height" content="720">
</head>`, html.EscapeString(embedURL), html.EscapeString(embedURL), html.EscapeString(embedURL), html.EscapeString(embedURL))
		baseHTML = strings.Replace(baseHTML, "</head>", videoMetaTags, 1)
	}


	// 8. Inject NewsArticle, VideoObject (if video exists), & Breadcrumb structured data & window.INITIAL_POST_ID
	articleSchemaJSON, _ := json.Marshal(map[string]interface{}{
		"@context": "https://schema.org",
		"@type":    "NewsArticle",
		"mainEntityOfPage": map[string]string{
			"@type": "WebPage",
			"@id":   fullPostURL,
		},
		"headline":            cleanTitle,
		"description":         metaDesc,
		"articleBody":         rawCleanDesc,
		"wordCount":           len(strings.Fields(rawCleanDesc)),
		"image":               []string{thumb},
		"datePublished":       pubAt.Format(time.RFC3339),
		"dateModified":        dateMod.Format(time.RFC3339),
		"inLanguage":          lang,
		"isAccessibleForFree": true,
		"author": (func() []map[string]interface{} {
			if len(sourceURL) > 3 && sourceURL[3] != "" {
				authorName := sourceURL[2]
				if authorName == "" {
					authorName = sourceURL[3]
				}
				return []map[string]interface{}{
					{
						"@type": "Person",
						"name":  authorName,
						"url":   fmt.Sprintf("https://www.tn24.in/author/%s", sourceURL[3]),
						"jobTitle": "Community Contributor",
						"worksFor": map[string]string{
							"@type": "NewsMediaOrganization",
							"name":  "TN24 — Tamil Nadu News",
						},
					},
				}
			}
			return []map[string]interface{}{
				{
					"@type": "NewsMediaOrganization",
					"name":  "TN24 Editorial Desk",
					"url":   "https://www.tn24.in/about",
				},
			}
		})(),
		"keywords":       buildDynamicArticleKeywords(cleanTitle, district, category),
		"articleSection": category,
		"speakable": map[string]interface{}{
			"@type":       "SpeakableSpecification",
			"cssSelector": []string{"#article-crawler-ssr h1", "#article-crawler-ssr [itemprop='articleBody'] p:first-of-type"},
		},
		"contentLocation": map[string]string{
			"@type": "AdministrativeArea",
			"name":  district,
		},
		"publisher": map[string]interface{}{
			"@type": "NewsMediaOrganization",
			"name":  "TN24 — Tamil Nadu News",
			"url":   "https://www.tn24.in/",
			"logo": map[string]string{
				"@type": "ImageObject",
				"url":   "https://www.tn24.in/assets/brand/tn24-profile.jpg",
			},
		},
	})

	var videoSchemaTag string
	if hasVideo && embedURL != "" {
		vObj := map[string]interface{}{
			"@context":     "https://schema.org",
			"@type":        "VideoObject",
			"name":         cleanTitle,
			"description":  metaDesc,
			"thumbnailUrl": []string{thumb},
			"uploadDate":   pubAt.Format(time.RFC3339),
			"embedUrl":     embedURL,
			"contentUrl":   contentURL,
			"inLanguage":   lang,
			"publisher": map[string]interface{}{
				"@type": "NewsMediaOrganization",
				"name":  "TN24 — Tamil Nadu News",
				"url":   "https://www.tn24.in/",
				"logo": map[string]string{
					"@type": "ImageObject",
					"url":   "https://www.tn24.in/assets/brand/tn24-profile.jpg",
				},
			},
		}
		if vidDuration > 0 {
			vObj["duration"] = fmt.Sprintf("PT%dS", vidDuration)
		}
		if vJSON, err := json.Marshal(vObj); err == nil {
			videoSchemaTag = fmt.Sprintf(`<script type="application/ld+json">%s</script>`, string(vJSON))
		}
	}

	districtSlug := districtToSlug(district)
	categorySlug := categoryToSlug(category)
	districtURL := fmt.Sprintf("https://www.tn24.in/district/%s", districtSlug)
	if districtSlug == "" {
		districtURL = "https://www.tn24.in/"
	}
	categoryURL := fmt.Sprintf("https://www.tn24.in/category/%s", categorySlug)
	if categorySlug == "" {
		categoryURL = "https://www.tn24.in/"
	}

	breadcrumbSchemaJSON, _ := json.Marshal(map[string]interface{}{
		"@context": "https://schema.org",
		"@type":    "BreadcrumbList",
		"itemListElement": []map[string]interface{}{
			{
				"@type":    "ListItem",
				"position": 1,
				"name":     "TN24",
				"item":     "https://www.tn24.in/",
			},
			{
				"@type":    "ListItem",
				"position": 2,
				"name":     fmt.Sprintf("%s News", district),
				"item":     districtURL,
			},
			{
				"@type":    "ListItem",
				"position": 3,
				"name":     fmt.Sprintf("%s News", category),
				"item":     categoryURL,
			},
			{
				"@type":    "ListItem",
				"position": 4,
				"name":     cleanTitle,
				"item":     fullPostURL,
			},
		},
	})

	var imgPreloadTag string
	if strings.TrimSpace(thumb) != "" {
		imgPreloadTag = fmt.Sprintf(`<link rel="preload" as="image" href="%s" fetchpriority="high">`, html.EscapeString(thumb))
	}

	injectedHead := fmt.Sprintf(`%s<script type="application/ld+json">%s</script>%s<script type="application/ld+json">%s</script><script>window.INITIAL_POST_ID = %q;</script></head>`, imgPreloadTag, string(articleSchemaJSON), videoSchemaTag, string(breadcrumbSchemaJSON), postID)
	baseHTML = strings.Replace(baseHTML, "</head>", injectedHead, 1)

	// 9. Semantic crawlable SSR article block inside <body> for instant bot indexing & Discover
	var videoPlayerMarkup string
	if hasVideo && embedURL != "" {
		if strings.Contains(embedURL, ".mp4") || strings.Contains(embedURL, ".webm") {
			videoPlayerMarkup = fmt.Sprintf(`<div class="ssr-video"><video controls src="%s" style="width:100%%; max-height:450px;"></video></div>`, html.EscapeString(embedURL))
		} else {
			videoPlayerMarkup = fmt.Sprintf(`<div class="ssr-video"><iframe src="%s" allow="autoplay; fullscreen; encrypted-media" allowfullscreen style="width:100%%; height:380px; border:0;"></iframe></div>`, html.EscapeString(embedURL))
		}
	}

	// Format full story into paragraphs for readable semantic HTML
	storyParagraphs := strings.Split(rawCleanDesc, "\n")
	var formattedStory strings.Builder
	for _, p := range storyParagraphs {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			formattedStory.WriteString(fmt.Sprintf(`<p style="margin-bottom:14px;font-size:1.02rem;line-height:1.8;color:#cbd5e1;">%s</p>`, html.EscapeString(trimmed)))
		}
	}
	articleBodyHTML := formattedStory.String()
	if articleBodyHTML == "" {
		articleBodyHTML = fmt.Sprintf(`<p style="margin-bottom:14px;font-size:1.02rem;line-height:1.8;color:#cbd5e1;">%s</p>`, metaDescEscaped)
	}

	// Query up to 6 topically related published articles (prioritizing same district & same category)
	var relatedArticlesHTML strings.Builder
	if h.conn != nil {
		relRows, err := h.conn.Query(ctx, `
			SELECT c.id::text, c.title, COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), COALESCE(c.slug, '')
			FROM content c
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			LEFT JOIN stories s ON c.id = s.content_id
			WHERE c.status = 'PUBLISHED'
			  AND c.id::text != $1
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
			ORDER BY
			  (CASE WHEN LOWER(COALESCE(d.name, '')) = LOWER($2) THEN 2 ELSE 0 END +
			   CASE WHEN LOWER(COALESCE(cat.name, '')) = LOWER($3) THEN 1 ELSE 0 END) DESC,
			  COALESCE(c.published_at, c.created_at) DESC
			LIMIT 6
		`, postID, district, category)
		if err == nil {
			defer relRows.Close()
			relatedArticlesHTML.WriteString(fmt.Sprintf(`<aside style="margin-top:24px;padding-top:18px;border-top:1px solid #1e293b;">
      <h2 style="font-size:1.05rem;font-weight:700;color:#38bdf8;margin:0 0 12px;">தொடர்புடைய %s &amp; தமிழ்நாடு செய்திகள் | Related %s &amp; %s News</h2>
      <ul style="list-style:none;padding:0;margin:0;display:flex;flex-direction:column;gap:10px;">`, html.EscapeString(district), html.EscapeString(district), html.EscapeString(category)))
			for relRows.Next() {
				var rID, rTitle, rDist, rCat, rSlug string
				if err := relRows.Scan(&rID, &rTitle, &rDist, &rCat, &rSlug); err == nil {
					cleanRTitle := html.EscapeString(cleanHeadlineForSEO(rTitle))
					cleanRDist := html.EscapeString(rDist)
					cleanRCat := html.EscapeString(rCat)
					relatedArticlesHTML.WriteString(fmt.Sprintf(
						`<li><a href="%s" style="color:#e2e8f0;text-decoration:none;font-size:0.92rem;line-height:1.4;display:flex;align-items:center;gap:8px;flex-wrap:wrap;"><span style="color:#38bdf8;font-size:0.8rem;font-weight:700;">📍 %s &bull; %s:</span> <strong>%s</strong></a></li>`,
						articlePath(rSlug, rID), cleanRDist, cleanRCat, cleanRTitle,
					))
				}
			}
			relatedArticlesHTML.WriteString(`</ul></aside>`)
		}
	}
	relatedArticlesHTML.WriteString(renderArticleHubInternalLinks(district, category, districtURL, categoryURL))

	ssrArticleBlock := fmt.Sprintf(`
<article id="article-crawler-ssr" itemscope itemtype="https://schema.org/NewsArticle" style="background:#0d1b2a;border-top:3px solid #e53e3e;padding:18px 20px 24px;margin:0;font-family:'Segoe UI',Arial,sans-serif;color:#e0e0e0;">
  <div style="max-width:900px;margin:0 auto;">
    <nav aria-label="breadcrumb" style="font-size:0.78rem;color:#888;margin-bottom:10px;">
      <a href="/" style="color:#ef4444;text-decoration:none;font-weight:600;">TN24</a>
      <span style="margin:0 6px;">›</span>
      <a href="%s" style="color:#aaa;text-decoration:none;">%s News Today</a>
      <span style="margin:0 6px;">›</span>
      <a href="%s" style="color:#aaa;text-decoration:none;">%s News</a>
    </nav>
    <h1 itemprop="headline" style="font-size:1.35rem;font-weight:800;color:#fff;line-height:1.4;margin:0 0 10px;">%s</h1>
    <div style="font-size:0.82rem;color:#aaa;display:flex;gap:16px;flex-wrap:wrap;margin-bottom:12px;">
      <span>📅 <time itemprop="datePublished" datetime="%s">%s</time></span>
      <span>📍 <span itemprop="contentLocation">%s, Tamil Nadu</span></span>
      <span>🏷️ %s</span>
      <span>✍️ <span itemprop="author">TN24 Editorial Desk</span></span>
      %s
    </div>
    %s
    %s
    <div itemprop="articleBody" style="margin:16px 0;">
      %s
    </div>
    <div style="margin-top:16px;padding-top:12px;border-top:1px solid #1e293b;font-size:0.82rem;color:#666;">
      <a href="%s" style="color:#e53e3e;font-weight:600;">🔗 TN24-ல் நேரலை செய்திகள் பார்க்க / Live Stream on TN24 →</a>
    </div>
    %s
  </div>
</article>`,
		districtURL, html.EscapeString(district),
		categoryURL, html.EscapeString(category),
		cleanTitleEscaped,
		pubAt.Format(time.RFC3339),
		pubAt.Format("02 Jan 2006, 3:04 PM"),
		html.EscapeString(district),
		html.EscapeString(category),
		func() string {
			src := ""
			if len(sourceURL) > 0 {
				src = strings.TrimSpace(sourceURL[0])
			}
			if src == "" {
				return ""
			}
			domain := sourceDomainForDisplay(src)
			if domain == "" {
				return ""
			}
			return fmt.Sprintf(`<span>🔗 Source: <a href="%s" rel="nofollow noopener" target="_blank" style="color:#38bdf8;">%s (original report) ↗</a></span>`, html.EscapeString(src), html.EscapeString(domain))
		}(),
		videoPlayerMarkup,
		func() string {
			if strings.TrimSpace(thumb) != "" {
				return fmt.Sprintf(`<img itemprop="image" src="%s" alt="%s" width="900" height="506" loading="eager" fetchpriority="high" style="aspect-ratio:16/9;object-fit:cover;width:100%%;max-height:480px;border-radius:6px;margin:10px 0;display:block;">`, html.EscapeString(thumb), cleanTitleEscaped)
			}
			return ""
		}(),
		articleBodyHTML,
		fullPostURL,
		relatedArticlesHTML.String(),
	)
	baseHTML = removeHomepageH1(baseHTML)
	baseHTML = strings.Replace(baseHTML, "<body>", "<body>"+ssrArticleBlock, 1)

	return baseHTML
}

var districtTamilMap = map[string]string{
	"Chennai":         "சென்னை",
	"Madurai":         "மதுரை",
	"Coimbatore":      "கோயம்புத்தூர்",
	"Tiruchirappalli": "திருச்சிராப்பள்ளி",
	"Trichy":          "திருச்சிராப்பள்ளி",
	"Salem":           "சேலம்",
	"Tirunelveli":     "திருநெல்வேலி",
	"Erode":           "ஈரோடு",
	"Vellore":         "வேலூர்",
	"Thanjavur":       "தஞ்சாவூர்",
	"Kanyakumari":     "கன்னியாகுமரி",
	"Ranipet":         "ராணிப்பேட்டை",
	"Dindigul":        "திண்டுக்கல்",
	"Tiruppur":        "திருப்பூர்",
	"Virudhunagar":    "விருதுநகர்",
	"Sivagangai":      "சிவகங்கை",
	"Sivaganga":       "சிவகங்கை",
	"Ramanathapuram":  "ராமநாதபுரம்",
	"Thoothukudi":     "தூத்துக்குடி",
	"Theni":           "தேனி",
	"Karur":           "கரூர்",
	"Namakkal":        "நாமக்கல்",
	"Nilgiris":        "நீலகிரி",
	"Cuddalore":       "கடலூர்",
	"Villupuram":      "விழுப்புரம்",
	"Viluppuram":      "விழுப்புரம்",
	"Kallakurichi":    "கள்ளக்குறிச்சி",
	"Chengalpattu":    "செங்கல்பட்டு",
	"Kanchipuram":     "காஞ்சிபுரம்",
	"Tiruvallur":      "திருவள்ளூர்",
	"Tiruvannamalai":  "திருவண்ணாமலை",
	"Dharmapuri":      "தருமபுரி",
	"Krishnagiri":     "கிருஷ்ணகிரி",
	"Pudukkottai":     "புதுக்கோட்டை",
	"Ariyalur":        "அரியலூர்",
	"Perambalur":      "பெரம்பலூர்",
	"Nagapattinam":    "நாகப்பட்டினம்",
	"Tiruvarur":       "திருவாரூர்",
	"Mayiladuthurai":  "மயிலாடுதுறை",
	"Tenkasi":         "தென்காசி",
	"Tirupathur":      "திருப்பத்தூர்",
}

var categoryTamilMap = map[string]string{
	"news":          "செய்திகள்",
	"politics":      "அரசியல்",
	"sports":        "விளையாட்டு",
	"business":      "வணிகம் & பங்குச்சந்தை",
	"entertainment": "சினிமா & பொழுதுபோக்கு",
	"cinema":        "சினிமா",
	"technical":     "தொழில்நுட்பம் & ஏஐ",
	"tech":          "தொழில்நுட்பம்",
	"technology":    "தொழில்நுட்பம்",
	"crime":         "குற்ற நிகழ்வுகள் & சட்டம்",
	"civic":         "பொதுமக்கள் & நலம்",
}

func districtToSlug(name string) string {
	clean := strings.ToLower(strings.TrimSpace(name))
	clean = strings.ReplaceAll(clean, " ", "-")
	switch clean {
	case "trichy":
		return "tiruchirappalli"
	case "sivaganga":
		return "sivagangai"
	case "viluppuram":
		return "villupuram"
	}
	for d := range districtTamilMap {
		if strings.EqualFold(d, name) {
			return strings.ToLower(strings.ReplaceAll(d, " ", "-"))
		}
	}
	return clean
}

func resolveDistrictSlug(slug string) (districtName string, taName string, ok bool) {
	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	switch cleanSlug {
	case "trichy":
		cleanSlug = "tiruchirappalli"
	case "sivaganga":
		cleanSlug = "sivagangai"
	case "viluppuram":
		cleanSlug = "villupuram"
	}
	for d, ta := range districtTamilMap {
		dSlug := strings.ToLower(strings.ReplaceAll(d, " ", "-"))
		if dSlug == cleanSlug || strings.ToLower(d) == cleanSlug {
			return d, ta, true
		}
	}
	return "", "", false
}

func categoryToSlug(name string) string {
	clean := strings.ToLower(strings.TrimSpace(name))
	clean = strings.ReplaceAll(clean, " ", "-")
	switch clean {
	case "cinema":
		return "entertainment"
	case "tech", "technology":
		return "technical"
	}
	return clean
}

func resolveCategorySlug(slug string) (categoryName string, taName string, ok bool) {
	clean := strings.ToLower(strings.TrimSpace(slug))
	switch clean {
	case "news":
		return "News", "செய்திகள்", true
	case "politics":
		return "Politics", "அரசியல்", true
	case "sports":
		return "Sports", "விளையாட்டு", true
	case "business":
		return "Business", "வணிகம்", true
	case "entertainment", "cinema":
		return "Entertainment", "சினிமா", true
	case "technical", "tech", "technology":
		return "Technical", "தொழில்நுட்பம்", true
	case "crime":
		return "Crime", "குற்ற நிகழ்வுகள்", true
	case "civic":
		return "Civic", "பொதுமக்கள் & நலம்", true
	case "events", "event":
		return "Events", "மாநாடுகள் & நிகழ்வுகள்", true
	}
	return "", "", false
}

func removeHomepageH1(baseHTML string) string {
	re := regexp.MustCompile(`(?s)<header class="homepage-seo-header".*?</header>`)
	return re.ReplaceAllString(baseHTML, "")
}

func (h *PortalHandler) HandleDistrictPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rawSlug := strings.TrimPrefix(r.URL.Path, "/district/")
	rawSlug = strings.Trim(rawSlug, "/")
	if rawSlug == "" {
		http.NotFound(w, r)
		return
	}

	districtName, taName, ok := resolveDistrictSlug(rawSlug)
	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=120, stale-while-revalidate=300")

	pageHTML := RenderPortalPage()
	pageHTML = h.injectDistrictPageContent(r.Context(), pageHTML, districtName, taName, rawSlug, r)

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(pageHTML))
}

func (h *PortalHandler) injectDistrictPageContent(ctx context.Context, baseHTML string, district string, taName string, slug string, r *http.Request) string {
	canonicalURL := fmt.Sprintf("https://www.tn24.in/district/%s", slug)
	title, desc := buildDistrictTitleAndDesc(district, taName)

	// Replace head metadata
	reCanonical := regexp.MustCompile(`(?i)<link rel="canonical" href=".*?">`)
	baseHTML = reCanonical.ReplaceAllString(baseHTML, fmt.Sprintf(`<link rel="canonical" href="%s">`, canonicalURL))

	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	baseHTML = reTitle.ReplaceAllString(baseHTML, "<title>"+title+"</title>")

	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="description" content="%s">`, html.EscapeString(desc)))

	reOgTitle := regexp.MustCompile(`(?i)<meta property="og:title" content=".*?">`)
	baseHTML = reOgTitle.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:title" content="%s">`, title))

	reOgDesc := regexp.MustCompile(`(?i)<meta property="og:description" content=".*?">`)
	baseHTML = reOgDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:description" content="%s">`, html.EscapeString(desc)))

	reOgURL := regexp.MustCompile(`(?i)<meta property="og:url" content=".*?">`)
	baseHTML = reOgURL.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:url" content="%s">`, canonicalURL))

	reTwTitle := regexp.MustCompile(`(?i)<meta name="twitter:title" content=".*?">`)
	baseHTML = reTwTitle.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:title" content="%s">`, title))

	reTwDesc := regexp.MustCompile(`(?i)<meta name="twitter:description" content=".*?">`)
	baseHTML = reTwDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:description" content="%s">`, html.EscapeString(desc)))

	// BreadcrumbList JSON-LD
	breadcrumbJSON, _ := json.Marshal(map[string]interface{}{
		"@context": "https://schema.org",
		"@type":    "BreadcrumbList",
		"itemListElement": []map[string]interface{}{
			{
				"@type":    "ListItem",
				"position": 1,
				"name":     "TN24",
				"item":     "https://www.tn24.in/",
			},
			{
				"@type":    "ListItem",
				"position": 2,
				"name":     "Tamil Nadu News",
				"item":     "https://www.tn24.in/",
			},
			{
				"@type":    "ListItem",
				"position": 3,
				"name":     fmt.Sprintf("%s News Today", district),
				"item":     canonicalURL,
			},
		},
	})

	districtFAQs := buildDistrictFAQItems(district, taName, slug)
	faqSchemaStr := marshalFAQSchemaJSON(districtFAQs)

	// Fetch real published articles for this district (deduplicated & non-thin)
	type districtArticle struct {
		id, slug, title, desc, thumb, cat string
		pubAt                             time.Time
	}
	var localArticles []districtArticle
	var hubList []hubListItem
	if h.conn != nil {
		rows, err := h.conn.Query(ctx, `
			SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
			       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
			       COALESCE(cat.name, 'News'),
			       COALESCE(c.published_at, c.created_at),
			       COALESCE(c.slug, '')
			FROM content c
			JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			LEFT JOIN video_links vl ON c.id = vl.content_id
			LEFT JOIN stories s ON c.id = s.content_id
			LEFT JOIN photos p ON c.id = p.content_id
			WHERE c.status = 'PUBLISHED'
			  AND LOWER(d.name) = LOWER($1)
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 16
		`, district)
		if err == nil {
			defer rows.Close()
			seenTitles := make(map[string]bool)
			for rows.Next() {
				var it districtArticle
				if err := rows.Scan(&it.id, &it.title, &it.desc, &it.thumb, &it.cat, &it.pubAt, &it.slug); err == nil {
					norm := scraper.NormalizeTitle(it.title)
					if len([]rune(norm)) >= 8 {
						if seenTitles[norm] {
							continue
						}
						seenTitles[norm] = true
					}
					localArticles = append(localArticles, it)
					hubList = append(hubList, hubListItem{
						Title: cleanHeadlineForSEO(it.title),
						URL:   articlePath(it.slug, it.id),
					})
					if len(localArticles) >= 12 {
						break
					}
				}
			}
		}
	}

	collectionSchemaStr := buildCollectionItemListJSONLD(canonicalURL, fmt.Sprintf("%s News Today – %s செய்திகள்", district, taName), desc, hubList)
	injectedHead := fmt.Sprintf(`<script type="application/ld+json">%s</script><script type="application/ld+json">%s</script><script type="application/ld+json">%s</script><script>window.INITIAL_DISTRICT = %q;</script></head>`,
		string(breadcrumbJSON), faqSchemaStr, collectionSchemaStr, district)
	baseHTML = strings.Replace(baseHTML, "</head>", injectedHead, 1)

	var districtContentHTML strings.Builder
	if len(localArticles) > 0 {
		districtContentHTML.WriteString(fmt.Sprintf(`
    <h2 style="font-size:1.3rem;font-weight:800;color:#f8fafc;margin:0 0 16px;">Latest %s News – சமீபத்திய %s செய்திகள்</h2>
    <div style="display:grid;grid-template-columns:repeat(auto-fill, minmax(300px, 1fr));gap:16px;">`, html.EscapeString(district), html.EscapeString(taName)))

		for _, a := range localArticles {
			cleanATitleRaw := cleanHeadlineForSEO(a.title)
			cleanATitle := html.EscapeString(cleanATitleRaw)
			cleanADesc := scraper.CleanHTML(a.desc)
			cleanADesc = sanitizeEditorialDescription(cleanADesc, cleanATitleRaw, district)
			cleanADesc = truncateCleanBoundary(cleanADesc, 210)
			cleanADescEscaped := html.EscapeString(cleanADesc)

			districtContentHTML.WriteString(fmt.Sprintf(`
        <article itemprop="hasPart" itemscope itemtype="https://schema.org/NewsArticle" style="background:#111e30;border:1px solid #1e2d42;border-radius:8px;padding:16px;display:flex;flex-direction:column;justify-content:space-between;gap:10px;">
          <div>
            <div style="font-size:0.75rem;color:#38bdf8;font-weight:700;margin-bottom:6px;">🏷️ %s &bull; %s</div>
            <h3 itemprop="headline" style="font-size:1.05rem;font-weight:700;line-height:1.4;margin:0 0 8px;">
              <a href="%s" itemprop="url" style="color:#f8fafc;text-decoration:none;">%s</a>
            </h3>
            <p itemprop="description" style="font-size:0.85rem;color:#94a3b8;line-height:1.6;margin:0;">%s</p>
          </div>
          <div style="font-size:0.78rem;color:#64748b;display:flex;justify-content:space-between;align-items:center;padding-top:8px;border-top:1px solid #1e293b;">
            <span>📅 <time itemprop="datePublished" datetime="%s">%s</time></span>
            <a href="%s" style="color:#ef4444;font-weight:600;text-decoration:none;">முழு செய்தி வாசிக்க →</a>
          </div>
        </article>`,
				html.EscapeString(a.cat), html.EscapeString(district),
				articlePath(a.slug, a.id), cleanATitle,
				cleanADescEscaped,
				a.pubAt.Format(time.RFC3339), a.pubAt.Format("02 Jan 2006"),
				articlePath(a.slug, a.id),
			))
		}
		districtContentHTML.WriteString(`
    </div>`)
	} else {
		// When local articles do NOT exist:
		// 1. Show "## <District> News" with short factual message:
		//    "TN24 will publish the latest <District> news and local updates here as they are reported."
		// 2. Then show "## Latest Tamil Nadu News" as a clearly separated secondary section.
		//    Statewide articles are NEVER presented as district articles.
		districtContentHTML.WriteString(fmt.Sprintf(`
    <h2 style="font-size:1.3rem;font-weight:800;color:#f8fafc;margin:0 0 14px;">%s News – %s செய்திகள்</h2>
    <div style="padding:22px 24px;background:#0d1829;border:1px solid #1e293b;border-radius:8px;margin-bottom:28px;">
      <p style="font-size:1.02rem;color:#f1f5f9;margin:0 0 8px;font-weight:600;">TN24 will publish the latest %s news and local updates here as they are reported.</p>
      <p style="font-size:0.9rem;color:#94a3b8;margin:0;line-height:1.6;">%s மாவட்டத்திற்கான சமீபத்திய செய்திகள் மற்றும் புதிய தகவல்கள் உடனுக்குடன் இங்கு தொடர்ந்து பதிவேற்றப்படும்.</p>
    </div>`,
			html.EscapeString(district), html.EscapeString(taName),
			html.EscapeString(district),
			html.EscapeString(taName),
		))

		// Fetch statewide Tamil Nadu news as clearly separated secondary section
		var statewideHTML strings.Builder
		if h.conn != nil {
			swRows, err := h.conn.Query(ctx, `
				SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
				       COALESCE(cat.name, 'News'),
				       COALESCE(c.published_at, c.created_at),
				       COALESCE(c.slug, '')
				FROM content c
				LEFT JOIN categories cat ON c.category_id = cat.id
				LEFT JOIN stories s ON c.id = s.content_id
				WHERE c.status = 'PUBLISHED'
				  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
				ORDER BY COALESCE(c.published_at, c.created_at) DESC
				LIMIT 6
			`)
			if err == nil {
				defer swRows.Close()
				for swRows.Next() {
					var sid, sTitle, sDesc, sCat, sSlug string
					var sPubAt time.Time
					if err := swRows.Scan(&sid, &sTitle, &sDesc, &sCat, &sPubAt, &sSlug); err == nil {
						cleanSTitleRaw := cleanHeadlineForSEO(sTitle)
						cleanSTitle := html.EscapeString(cleanSTitleRaw)
						cleanSDesc := scraper.CleanHTML(sDesc)
						cleanSDesc = sanitizeEditorialDescription(cleanSDesc, cleanSTitleRaw, "Tamil Nadu")
						cleanSDesc = truncateCleanBoundary(cleanSDesc, 180)
						cleanSDescEscaped := html.EscapeString(cleanSDesc)
						statewideHTML.WriteString(fmt.Sprintf(`
        <article itemprop="hasPart" itemscope itemtype="https://schema.org/NewsArticle" style="background:#111e30;border:1px solid #1e2d42;border-radius:8px;padding:16px;display:flex;flex-direction:column;justify-content:space-between;gap:10px;">
          <div>
            <div style="font-size:0.75rem;color:#38bdf8;font-weight:700;margin-bottom:6px;">🏷️ தமிழ்நாடு &bull; %s (மாநிலச் செய்தி)</div>
            <h3 itemprop="headline" style="font-size:1.05rem;font-weight:700;line-height:1.4;margin:0 0 8px;">
              <a href="%s" itemprop="url" style="color:#f8fafc;text-decoration:none;">%s</a>
            </h3>
            <p itemprop="description" style="font-size:0.85rem;color:#94a3b8;line-height:1.6;margin:0;">%s</p>
          </div>
          <div style="font-size:0.78rem;color:#64748b;display:flex;justify-content:space-between;align-items:center;padding-top:8px;border-top:1px solid #1e293b;">
            <span>📅 <time itemprop="datePublished" datetime="%s">%s</time></span>
            <a href="%s" style="color:#ef4444;font-weight:600;text-decoration:none;">முழு செய்தி வாசிக்க →</a>
          </div>
        </article>`,
							html.EscapeString(sCat),
							articlePath(sSlug, sid), cleanSTitle,
							cleanSDescEscaped,
							sPubAt.Format(time.RFC3339), sPubAt.Format("02 Jan 2006"),
							articlePath(sSlug, sid),
						))
					}
				}
			}
		}

		if statewideHTML.Len() > 0 {
			districtContentHTML.WriteString(fmt.Sprintf(`
    <div style="margin-top:28px;padding-top:20px;border-top:1px solid #1a2540;">
      <h2 style="font-size:1.2rem;font-weight:700;color:#38bdf8;margin:0 0 8px;display:flex;align-items:center;gap:8px;">
        <span>🌐</span> <span>Latest Tamil Nadu News – தமிழ்நாடு முக்கிய செய்திகள்</span>
      </h2>
      <p style="font-size:0.85rem;color:#64748b;margin:0 0 16px;">மாநில அளவிலான முதன்மைச் செய்திகள் (Statewide Tamil Nadu News)</p>
      <div style="display:grid;grid-template-columns:repeat(auto-fill, minmax(300px, 1fr));gap:16px;">
        %s
      </div>
    </div>`, statewideHTML.String()))
		}
	}

	overviewAndLinks := renderDistrictOverviewAndInternalLinks(district, taName)
	visibleFAQs := renderVisibleFAQSection(fmt.Sprintf("%s News FAQs – %s செய்திகள் கேள்வி பதில்கள்", district, taName), districtFAQs, true)

	ssrDistrictBlock := fmt.Sprintf(`
<section id="district-crawler-ssr" itemscope itemtype="https://schema.org/CollectionPage" style="background:#080f1c;border-top:3px solid #ef4444;padding:20px 20px 28px;font-family:'Segoe UI',system-ui,Arial,sans-serif;color:#d4d4d4;">
  <div style="max-width:1100px;margin:0 auto;">
    <nav aria-label="breadcrumb" style="font-size:0.8rem;color:#888;margin-bottom:12px;">
      <a href="/" style="color:#ef4444;text-decoration:none;font-weight:600;">TN24</a>
      <span style="margin:0 6px;">›</span>
      <a href="/" style="color:#aaa;text-decoration:none;">Tamil Nadu News</a>
      <span style="margin:0 6px;">›</span>
      <span style="color:#e2e8f0;font-weight:600;">%s News Today</span>
    </nav>
    <h1 itemprop="headline" style="font-size:1.6rem;font-weight:800;color:#fff;line-height:1.3;margin:0 0 8px;">%s News – %s செய்திகள்</h1>
    <p style="font-size:0.92rem;color:#94a3b8;line-height:1.6;margin:0 0 16px;">%s</p>

    %s

    %s

    %s

    <div style="margin-top:24px;padding-top:16px;border-top:1px solid #1a2540;display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:12px;font-size:0.85rem;">
      <span style="color:#64748b;">TN24 %s மாவட்ட செய்திகள் உடனுக்குடன் 24x7</span>
      <a href="/category/politics" style="color:#ef4444;font-weight:600;text-decoration:none;">Latest Tamil Nadu Politics News →</a>
    </div>
  </div>
</section>`,
		html.EscapeString(district),
		html.EscapeString(district), html.EscapeString(taName),
		html.EscapeString(desc),
		overviewAndLinks,
		districtContentHTML.String(),
		visibleFAQs,
		html.EscapeString(district),
	)

	baseHTML = removeHomepageH1(baseHTML)
	baseHTML = strings.Replace(baseHTML, "<body>", "<body>"+ssrDistrictBlock, 1)
	return baseHTML
}

func (h *PortalHandler) HandleCategoryPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rawSlug := strings.TrimPrefix(r.URL.Path, "/category/")
	rawSlug = strings.Trim(rawSlug, "/")
	if rawSlug == "" {
		http.NotFound(w, r)
		return
	}

	categoryName, taName, ok := resolveCategorySlug(rawSlug)
	if !ok {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=120, stale-while-revalidate=300")

	pageHTML := RenderPortalPage()
	pageHTML = h.injectCategoryPageContent(r.Context(), pageHTML, categoryName, taName, rawSlug, r)

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(pageHTML))
}

func (h *PortalHandler) injectCategoryPageContent(ctx context.Context, baseHTML string, category string, taName string, slug string, r *http.Request) string {
	canonicalURL := fmt.Sprintf("https://www.tn24.in/category/%s", slug)
	title, desc := buildCategoryTitleAndDesc(category, taName, slug)

	// Replace head metadata
	reCanonical := regexp.MustCompile(`(?i)<link rel="canonical" href=".*?">`)
	baseHTML = reCanonical.ReplaceAllString(baseHTML, fmt.Sprintf(`<link rel="canonical" href="%s">`, canonicalURL))

	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	baseHTML = reTitle.ReplaceAllString(baseHTML, "<title>"+title+"</title>")

	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="description" content="%s">`, html.EscapeString(desc)))

	reOgTitle := regexp.MustCompile(`(?i)<meta property="og:title" content=".*?">`)
	baseHTML = reOgTitle.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:title" content="%s">`, title))

	reOgDesc := regexp.MustCompile(`(?i)<meta property="og:description" content=".*?">`)
	baseHTML = reOgDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:description" content="%s">`, html.EscapeString(desc)))

	reOgURL := regexp.MustCompile(`(?i)<meta property="og:url" content=".*?">`)
	baseHTML = reOgURL.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:url" content="%s">`, canonicalURL))

	reTwTitle := regexp.MustCompile(`(?i)<meta name="twitter:title" content=".*?">`)
	baseHTML = reTwTitle.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:title" content="%s">`, title))

	reTwDesc := regexp.MustCompile(`(?i)<meta name="twitter:description" content=".*?">`)
	baseHTML = reTwDesc.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta name="twitter:description" content="%s">`, html.EscapeString(desc)))

	// BreadcrumbList JSON-LD
	breadcrumbJSON, _ := json.Marshal(map[string]interface{}{
		"@context": "https://schema.org",
		"@type":    "BreadcrumbList",
		"itemListElement": []map[string]interface{}{
			{
				"@type":    "ListItem",
				"position": 1,
				"name":     "TN24",
				"item":     "https://www.tn24.in/",
			},
			{
				"@type":    "ListItem",
				"position": 2,
				"name":     "Tamil Nadu News",
				"item":     "https://www.tn24.in/",
			},
			{
				"@type":    "ListItem",
				"position": 3,
				"name":     fmt.Sprintf("%s News", category),
				"item":     canonicalURL,
			},
		},
	})

	prof := getCategorySEOProfile(category, taName, slug)
	catFaqSchemaStr := marshalFAQSchemaJSON(prof.FAQs)

	// Fetch real published articles for this category (deduplicated & non-thin)
	var articlesHTML strings.Builder
	var hubList []hubListItem
	if h.conn != nil {
		rows, err := h.conn.Query(ctx, `
			SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
			       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
			       COALESCE(d.name, 'Tamil Nadu'),
			       COALESCE(c.published_at, c.created_at),
			       COALESCE(c.slug, '')
			FROM content c
			JOIN categories cat ON c.category_id = cat.id
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN video_links vl ON c.id = vl.content_id
			LEFT JOIN stories s ON c.id = s.content_id
			LEFT JOIN photos p ON c.id = p.content_id
			WHERE c.status = 'PUBLISHED'
			  AND LOWER(cat.name) = LOWER($1)
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 16
		`, category)
		if err == nil {
			defer rows.Close()
			seenTitles := make(map[string]bool)
			count := 0
			for rows.Next() {
				var id, aTitle, aDesc, aThumb, aDist, aSlug string
				var aPubAt time.Time
				if err := rows.Scan(&id, &aTitle, &aDesc, &aThumb, &aDist, &aPubAt, &aSlug); err == nil {
					norm := scraper.NormalizeTitle(aTitle)
					if len([]rune(norm)) >= 8 {
						if seenTitles[norm] {
							continue
						}
						seenTitles[norm] = true
					}
					cleanATitleRaw := cleanHeadlineForSEO(aTitle)
					cleanATitle := html.EscapeString(cleanATitleRaw)
					cleanADesc := scraper.CleanHTML(aDesc)
					cleanADesc = sanitizeEditorialDescription(cleanADesc, cleanATitleRaw, aDist)
					cleanADesc = truncateCleanBoundary(cleanADesc, 210)
					cleanADescEscaped := html.EscapeString(cleanADesc)

					path := articlePath(aSlug, id)
					hubList = append(hubList, hubListItem{Title: cleanATitleRaw, URL: path})

					articlesHTML.WriteString(fmt.Sprintf(`
        <article itemprop="hasPart" itemscope itemtype="https://schema.org/NewsArticle" style="background:#111e30;border:1px solid #1e2d42;border-radius:8px;padding:16px;display:flex;flex-direction:column;justify-content:space-between;gap:10px;">
          <div>
            <div style="font-size:0.75rem;color:#38bdf8;font-weight:700;margin-bottom:6px;">📍 %s &bull; %s</div>
            <h3 itemprop="headline" style="font-size:1.05rem;font-weight:700;line-height:1.4;margin:0 0 8px;">
              <a href="%s" itemprop="url" style="color:#f8fafc;text-decoration:none;">%s</a>
            </h3>
            <p itemprop="description" style="font-size:0.85rem;color:#94a3b8;line-height:1.6;margin:0;">%s</p>
          </div>
          <div style="font-size:0.78rem;color:#64748b;display:flex;justify-content:space-between;align-items:center;padding-top:8px;border-top:1px solid #1e293b;">
            <span>📅 <time itemprop="datePublished" datetime="%s">%s</time></span>
            <a href="%s" style="color:#ef4444;font-weight:600;text-decoration:none;">முழு செய்தி வாசிக்க →</a>
          </div>
        </article>`,
						html.EscapeString(aDist), html.EscapeString(category),
						path, cleanATitle,
						cleanADescEscaped,
						aPubAt.Format(time.RFC3339), aPubAt.Format("02 Jan 2006"),
						path,
					))
					count++
					if count >= 12 {
						break
					}
				}
			}
		}
	}

	collectionSchemaStr := buildCollectionItemListJSONLD(canonicalURL, fmt.Sprintf("Tamil Nadu %s News – தமிழ்நாடு %s செய்திகள்", category, taName), desc, hubList)
	injectedHead := fmt.Sprintf(`<script type="application/ld+json">%s</script><script type="application/ld+json">%s</script><script type="application/ld+json">%s</script><script>window.INITIAL_CATEGORY = %q;</script></head>`,
		string(breadcrumbJSON), catFaqSchemaStr, collectionSchemaStr, category)
	baseHTML = strings.Replace(baseHTML, "</head>", injectedHead, 1)

	articlesGridContent := articlesHTML.String()
	if articlesGridContent == "" && strings.EqualFold(category, "Events") {
		var evCards strings.Builder
		for _, ev := range GenerateRealtimeTNEvents(time.Now()) {
			distSlug := districtToSlug(ev.District)
			evCards.WriteString(fmt.Sprintf(`
        <article itemscope itemtype="https://schema.org/Event" style="background:#111e30;border:1px solid #1e2d42;border-radius:8px;padding:16px;display:flex;flex-direction:column;justify-content:space-between;gap:10px;">
          <div>
            <div style="font-size:0.75rem;color:#38bdf8;font-weight:700;margin-bottom:6px;">🗓️ %s &bull; 📍 <span itemprop="location">%s</span></div>
            <h3 itemprop="name" style="font-size:1.05rem;font-weight:700;color:#f8fafc;line-height:1.4;margin:0 0 8px;">%s</h3>
            <p itemprop="description" style="font-size:0.85rem;color:#94a3b8;line-height:1.6;margin:0;">%s</p>
          </div>
          <div style="font-size:0.78rem;color:#64748b;display:flex;justify-content:space-between;align-items:center;padding-top:8px;border-top:1px solid #1e293b;">
            <span>🏛️ %s</span>
            <a href="/district/%s" style="color:#ef4444;font-weight:600;text-decoration:none;">%s செய்திகள் →</a>
          </div>
        </article>`,
				html.EscapeString(ev.DateDisplay), html.EscapeString(ev.Venue),
				html.EscapeString(ev.Title), html.EscapeString(ev.Description),
				html.EscapeString(ev.Category), distSlug, html.EscapeString(ev.District),
			))
		}
		articlesGridContent = evCards.String()
	}
	if articlesGridContent == "" {
		articlesGridContent = fmt.Sprintf(`<div style="grid-column:1/-1;padding:24px;background:#111e30;border-radius:8px;text-align:center;color:#94a3b8;">
			<p style="font-size:1rem;margin:0 0 10px;">%s பிரிவிற்கான சமீபத்திய நேரலை செய்திகள் விரைவில் புதுப்பிக்கப்படும்.</p>
			<a href="/" style="color:#38bdf8;font-weight:600;text-decoration:none;">தமிழ்நாடு முக்கிய செய்திகள் பார்க்க →</a>
		</div>`, html.EscapeString(category))
	}

	overviewAndLinks := renderCategoryOverviewAndInternalLinks(category, taName, slug)
	visibleFAQs := renderVisibleFAQSection(fmt.Sprintf("Tamil Nadu %s News FAQs – %s கேள்வி பதில்கள்", category, taName), prof.FAQs, true)

	ssrCategoryBlock := fmt.Sprintf(`
<section id="category-crawler-ssr" itemscope itemtype="https://schema.org/CollectionPage" style="background:#080f1c;border-top:3px solid #ef4444;padding:20px 20px 28px;font-family:'Segoe UI',system-ui,Arial,sans-serif;color:#d4d4d4;">
  <div style="max-width:1100px;margin:0 auto;">
    <nav aria-label="breadcrumb" style="font-size:0.8rem;color:#888;margin-bottom:12px;">
      <a href="/" style="color:#ef4444;text-decoration:none;font-weight:600;">TN24</a>
      <span style="margin:0 6px;">›</span>
      <a href="/" style="color:#aaa;text-decoration:none;">Tamil Nadu News</a>
      <span style="margin:0 6px;">›</span>
      <span style="color:#e2e8f0;font-weight:600;">%s News</span>
    </nav>
    <h1 itemprop="headline" style="font-size:1.6rem;font-weight:800;color:#fff;line-height:1.3;margin:0 0 8px;">Tamil Nadu %s News – தமிழ்நாடு %s செய்திகள்</h1>
    <p style="font-size:0.92rem;color:#94a3b8;line-height:1.6;margin:0 0 16px;">%s</p>

    %s

    <div style="display:grid;grid-template-columns:repeat(auto-fill, minmax(300px, 1fr));gap:16px;">
      %s
    </div>

    %s

    <div style="margin-top:24px;padding-top:16px;border-top:1px solid #1a2540;display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:12px;font-size:0.85rem;">
      <span style="color:#64748b;">TN24 %s செய்திகள் உடனுக்குடன் 24x7</span>
      <a href="/district/chennai" style="color:#ef4444;font-weight:600;text-decoration:none;">Latest Chennai News →</a>
    </div>
  </div>
</section>`,
		html.EscapeString(category),
		html.EscapeString(category), html.EscapeString(taName),
		html.EscapeString(desc),
		overviewAndLinks,
		articlesGridContent,
		visibleFAQs,
		html.EscapeString(category),
	)

	baseHTML = removeHomepageH1(baseHTML)
	baseHTML = strings.Replace(baseHTML, "<body>", "<body>"+ssrCategoryBlock, 1)
	return baseHTML
}

func (h *PortalHandler) injectDistrictMetadata(baseHTML string, district string, r *http.Request) string {
	scheme := "https"
	host := "www.tn24.in"
	if r != nil && r.Host != "" {
		host = r.Host
	}
	taName, ok := districtTamilMap[district]
	if !ok {
		taName = district
	}
	slug := districtToSlug(district)
	pageURL := fmt.Sprintf("%s://%s/district/%s", scheme, host, slug)

	title, rawDesc := buildDistrictTitleAndDesc(district, taName)
	desc := html.EscapeString(rawDesc)

	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	baseHTML = reTitle.ReplaceAllString(baseHTML, "<title>"+title+"</title>")

	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, `<meta name="description" content="`+desc+`">`)

	reCanonical := regexp.MustCompile(`(?i)<link rel="canonical" href=".*?">`)
	baseHTML = reCanonical.ReplaceAllString(baseHTML, fmt.Sprintf(`<link rel="canonical" href="%s">`, pageURL))

	reOgTitle := regexp.MustCompile(`(?i)<meta property="og:title" content=".*?">`)
	baseHTML = reOgTitle.ReplaceAllString(baseHTML, `<meta property="og:title" content="`+title+`">`)

	reOgDesc := regexp.MustCompile(`(?i)<meta property="og:description" content=".*?">`)
	baseHTML = reOgDesc.ReplaceAllString(baseHTML, `<meta property="og:description" content="`+desc+`">`)

	reOgURL := regexp.MustCompile(`(?i)<meta property="og:url" content=".*?">`)
	baseHTML = reOgURL.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:url" content="%s">`, pageURL))

	return baseHTML
}

func (h *PortalHandler) injectCategoryMetadata(baseHTML string, category string, r *http.Request) string {
	scheme := "https"
	host := "www.tn24.in"
	if r != nil && r.Host != "" {
		host = r.Host
	}
	slug := categoryToSlug(category)
	catName, taName, ok := resolveCategorySlug(slug)
	if ok {
		category = catName
	} else {
		taName = category
	}
	pageURL := fmt.Sprintf("%s://%s/category/%s", scheme, host, slug)

	title, rawDesc := buildCategoryTitleAndDesc(category, taName, slug)
	desc := html.EscapeString(rawDesc)

	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	baseHTML = reTitle.ReplaceAllString(baseHTML, "<title>"+title+"</title>")

	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, `<meta name="description" content="`+desc+`">`)

	reCanonical := regexp.MustCompile(`(?i)<link rel="canonical" href=".*?">`)
	baseHTML = reCanonical.ReplaceAllString(baseHTML, fmt.Sprintf(`<link rel="canonical" href="%s">`, pageURL))

	reOgTitle := regexp.MustCompile(`(?i)<meta property="og:title" content=".*?">`)
	baseHTML = reOgTitle.ReplaceAllString(baseHTML, `<meta property="og:title" content="`+title+`">`)

	reOgDesc := regexp.MustCompile(`(?i)<meta property="og:description" content=".*?">`)
	baseHTML = reOgDesc.ReplaceAllString(baseHTML, `<meta property="og:description" content="`+desc+`">`)

	reOgURL := regexp.MustCompile(`(?i)<meta property="og:url" content=".*?">`)
	baseHTML = reOgURL.ReplaceAllString(baseHTML, fmt.Sprintf(`<meta property="og:url" content="%s">`, pageURL))

	return baseHTML
}

func (h *PortalHandler) injectViralMetadata(baseHTML string, r *http.Request) string {
	scheme := "https"
	host := "www.tn24.in"
	if r != nil && r.Host != "" {
		host = r.Host
	}
	pageURL := fmt.Sprintf("%s://%s/?viral=true", scheme, host)
	title := "Trending Tamil News Today – வைரல் செய்திகள் &amp; டிரெண்டிங் வீடியோக்கள் 24x7 | TN24"
	desc := "Trending Tamil Nadu News (வைரல் செய்திகள்): Watch & read today's most-shared Tamil viral stories, breaking videos, political developments & district updates 24x7 on TN24."

	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	baseHTML = reTitle.ReplaceAllString(baseHTML, "<title>"+title+"</title>")

	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, `<meta name="description" content="`+html.EscapeString(desc)+`">`)

	reCanonical := regexp.MustCompile(`(?i)<link rel="canonical" href=".*?">`)
	baseHTML = reCanonical.ReplaceAllString(baseHTML, fmt.Sprintf(`<link rel="canonical" href="%s">`, pageURL))

	return baseHTML
}

func (h *PortalHandler) injectViralArchiveContent(ctx context.Context, baseHTML string) string {
	if h.conn == nil {
		return baseHTML
	}
	qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := h.conn.Query(qctx, `
		SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
		       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'),
		       COALESCE(c.published_at, c.created_at), COALESCE(c.slug, '')
		FROM content c
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN stories s ON c.id = s.content_id
		WHERE c.status = 'PUBLISHED'
		  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
		ORDER BY COALESCE(c.is_viral, false) DESC, COALESCE(c.published_at, c.created_at) DESC
		LIMIT 10
	`)
	if err != nil {
		return baseHTML
	}
	defer rows.Close()

	var cards strings.Builder
	seen := make(map[string]bool)
	for rows.Next() {
		var id, title, desc, dist, cat, slug string
		var pubAt time.Time
		if err := rows.Scan(&id, &title, &desc, &dist, &cat, &pubAt, &slug); err == nil {
			norm := scraper.NormalizeTitle(title)
			if len([]rune(norm)) >= 8 && seen[norm] {
				continue
			}
			seen[norm] = true
			cleanT := html.EscapeString(cleanHeadlineForSEO(title))
			cleanD := html.EscapeString(truncateCleanBoundary(scraper.CleanHTML(desc), 190))
			path := articlePath(slug, id)
			cards.WriteString(fmt.Sprintf(`
      <article style="background:#111e30;border:1px solid #1e2d42;border-radius:8px;padding:16px;">
        <div style="font-size:0.75rem;color:#f97316;font-weight:700;margin-bottom:6px;">🔥 %s &bull; %s</div>
        <h2 style="font-size:1.02rem;font-weight:700;margin:0 0 8px;"><a href="%s" style="color:#f8fafc;text-decoration:none;">%s</a></h2>
        <p style="font-size:0.85rem;color:#94a3b8;line-height:1.6;margin:0;">%s</p>
      </article>`, html.EscapeString(dist), html.EscapeString(cat), path, cleanT, cleanD))
		}
	}
	if cards.Len() == 0 {
		return baseHTML
	}

	ssrViral := fmt.Sprintf(`<section id="viral-crawler-ssr" style="background:#080f1c;border-top:3px solid #f97316;padding:20px;color:#e2e8f0;">
  <div style="max-width:1100px;margin:0 auto;">
    <h1 style="font-size:1.5rem;font-weight:800;color:#fff;margin:0 0 8px;">🔥 Trending Tamil Nadu News – தமிழ்நாடு வைரல் செய்திகள்</h1>
    <p style="font-size:0.9rem;color:#94a3b8;margin:0 0 16px;">Most-read Tamil Nadu viral developments, breaking video stories, and top district headlines curated 24x7 by TN24.</p>
    <div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:14px;">%s</div>
  </div>
</section>`, cards.String())

	baseHTML = removeHomepageH1(baseHTML)
	return strings.Replace(baseHTML, "<body>", "<body>"+ssrViral, 1)
}

func (h *PortalHandler) injectSearchMetadata(baseHTML string, q string, r *http.Request) string {
	cleanQ := html.EscapeString(q)
	title := fmt.Sprintf("%s — தமிழ்நாடு செய்திகள் தேடல் முடிவுகள் | TN24", cleanQ)
	desc := fmt.Sprintf("TN24 search results for %s. தமிழ்நாடு மற்றும் மாவட்ட செய்திகள்.", cleanQ)

	reTitle := regexp.MustCompile(`(?i)<title>.*?</title>`)
	baseHTML = reTitle.ReplaceAllString(baseHTML, "<title>"+title+"</title>")

	reDesc := regexp.MustCompile(`(?i)<meta name="description" content=".*?">`)
	baseHTML = reDesc.ReplaceAllString(baseHTML, `<meta name="description" content="`+desc+`">`)

	// Do not index infinite search query permutations in Google
	reRobots := regexp.MustCompile(`(?i)<meta name="robots" content=".*?">`)
	if reRobots.MatchString(baseHTML) {
		baseHTML = reRobots.ReplaceAllString(baseHTML, `<meta name="robots" content="noindex, follow">`)
	} else {
		baseHTML = strings.Replace(baseHTML, "</head>", `<meta name="robots" content="noindex, follow"></head>`, 1)
	}

	return baseHTML
}

// injectHomepageArchiveContent injects a server-rendered semantic section with
// the latest PUBLISHED articles (title + 200-char summary + date/district)
// directly into the homepage HTML. This guarantees that Googlebot, Google News,
// and the AdSense review crawler see substantial unique text even without
// executing JavaScript — a key requirement to clear "Low value content".
func (h *PortalHandler) injectHomepageArchiveContent(ctx context.Context, baseHTML string) string {
	hpFAQs := buildHomepageFAQItems()
	hpFAQSchema := marshalFAQSchemaJSON(hpFAQs)

	type hpArticle struct {
		id, slug, title, desc, district, cat, source string
		pubAt                                       time.Time
	}
	var articles []hpArticle
	var hubList []hubListItem

	if h.conn != nil {
		qctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		rows, err := h.conn.Query(qctx, `
			SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
			       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'),
			       COALESCE(c.published_at, c.created_at), COALESCE(c.source_url, ''),
			       COALESCE(c.slug, '')
			FROM content c
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			LEFT JOIN stories s ON c.id = s.content_id
			WHERE c.status = 'PUBLISHED'
			  AND COALESCE(c.published_at, c.created_at) >= NOW() - interval '90 days'
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 200
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 18
		`)
		if err == nil {
			defer rows.Close()
			seenTitles := make(map[string]bool)
			seenURLs := make(map[string]bool)
			for rows.Next() {
				var a hpArticle
				if err := rows.Scan(&a.id, &a.title, &a.desc, &a.district, &a.cat, &a.pubAt, &a.source, &a.slug); err == nil {
					norm := scraper.NormalizeTitle(a.title)
					if len([]rune(norm)) >= 8 {
						if seenTitles[norm] {
							continue
						}
						seenTitles[norm] = true
					}
					canonSrc := scraper.CanonicalizeURL(a.source)
					if canonSrc != "" && canonSrc != "http://" && canonSrc != "https://" {
						if seenURLs[canonSrc] {
							continue
						}
						seenURLs[canonSrc] = true
					}
					articles = append(articles, a)
					hubList = append(hubList, hubListItem{
						Title: cleanHeadlineForSEO(a.title),
						URL:   articlePath(a.slug, a.id),
					})
					if len(articles) >= 12 {
						break
					}
				}
			}
		}
	}

	collectionSchema := buildCollectionItemListJSONLD(
		"https://www.tn24.in/",
		"TN24 – Latest Tamil News & Tamil Nadu 38 Districts News",
		"Verified 24x7 Tamil Nadu news across all 38 districts — politics, civic & TNPSC, gold rate & business, cinema, sports, and technology.",
		hubList,
	)
	baseHTML = strings.Replace(baseHTML, "</head>", fmt.Sprintf(`<script type="application/ld+json">%s</script><script type="application/ld+json">%s</script></head>`, hpFAQSchema, collectionSchema), 1)

	var sb strings.Builder
	sb.WriteString(`<section id="homepage-archive-ssr" itemscope itemtype="https://schema.org/CollectionPage" style="background:#f8fafc;border-top:3px solid #1557bf;padding:24px 20px 28px;font-family:'Segoe UI',system-ui,Arial,sans-serif;">`)
	sb.WriteString(`<div style="max-width:1100px;margin:0 auto;">`)
	sb.WriteString(`<h2 style="font-size:1.4rem;font-weight:800;color:#0f172a;margin:0 0 6px;">Latest Tamil Nadu News — சமீபத்திய தமிழ்நாடு செய்திகள்</h2>`)
	sb.WriteString(`<p style="font-size:0.92rem;color:#475569;line-height:1.6;margin:0 0 20px;">TN24 editorial desk curates verified district-level reporting from across all 38 Tamil Nadu districts — politics, civic &amp; TNPSC updates, business &amp; gold rates, cinema, sports and technology — updated round the clock in Tamil and English.</p>`)

	if len(articles) > 0 {
		sb.WriteString(`<div style="display:grid;grid-template-columns:repeat(auto-fill,minmax(300px,1fr));gap:16px;">`)
		for _, a := range articles {
			cleanTitle := html.EscapeString(cleanHeadlineForSEO(a.title))
			if cleanTitle == "" {
				continue
			}
			cleanDesc := truncateCleanBoundary(scraper.CleanHTML(a.desc), 220)
			cleanDescEscaped := html.EscapeString(cleanDesc)
			sourceDomain := sourceDomainForDisplay(a.source)
			path := articlePath(a.slug, a.id)
			sb.WriteString(fmt.Sprintf(`
        <article itemprop="hasPart" itemscope itemtype="https://schema.org/NewsArticle" style="background:#ffffff;border:1px solid #e2e8f0;border-radius:8px;padding:16px;display:flex;flex-direction:column;gap:10px;">
          <div style="font-size:0.75rem;color:#1557bf;font-weight:700;">%s &bull; %s</div>
          <h3 itemprop="headline" style="font-size:1.02rem;font-weight:800;line-height:1.4;margin:0;">
            <a href="%s" itemprop="url" style="color:#0f172a;text-decoration:none;">%s</a>
          </h3>
          <p itemprop="description" style="font-size:0.88rem;color:#475569;line-height:1.6;margin:0;">%s</p>
          <div style="font-size:0.78rem;color:#64748b;display:flex;justify-content:space-between;align-items:center;padding-top:8px;border-top:1px solid #edf2f7;">
            <span>📅 <time itemprop="datePublished" datetime="%s">%s</time>%s</span>
            <a href="%s" style="color:#ef3e36;font-weight:700;text-decoration:none;">முழு செய்தி →</a>
          </div>
        </article>`,
				html.EscapeString(a.cat), html.EscapeString(a.district),
				path, cleanTitle,
				cleanDescEscaped,
				a.pubAt.Format(time.RFC3339), a.pubAt.Format("02 Jan 2006"),
				func() string {
					if sourceDomain != "" {
						return " • Source: " + html.EscapeString(sourceDomain)
					}
					return ""
				}(),
				path,
			))
		}
		sb.WriteString(`</div>`)
	}

	sb.WriteString(renderAll38DistrictsAndCategoriesDirectory())
	sb.WriteString(renderVisibleFAQSection("TN24 News — அடிக்கடி கேட்கப்படும் கேள்விகள் | Frequently Asked Questions", hpFAQs, false))
	sb.WriteString(`</div></section>`)

	return strings.Replace(baseHTML, "<footer", sb.String()+"<footer", 1)
}

// sourceDomainForDisplay extracts a short domain (e.g. "BBC Tamil") for attribution.
func sourceDomainForDisplay(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	parts := strings.Split(host, ".")
	if len(parts) >= 2 {
		return parts[len(parts)-2] + "." + parts[len(parts)-1]
	}
	return host
}

// HandleRSSFeed serves standard RSS 2.0 XML with Media RSS support for aggregators, Google News, and Discover
func (h *PortalHandler) HandleRSSFeed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=1800")

	scheme := "https"
	host := r.Host
	if host == "" || host == "example.com" {
		host = "www.tn24.in"
	}
	base := fmt.Sprintf("%s://%s", scheme, host)

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/">` + "\n")
	sb.WriteString("  <channel>\n")
	sb.WriteString(fmt.Sprintf("    <title>%s</title>\n", html.EscapeString("TN24 — Tamil Nadu News | தமிழ் செய்திகள் 24x7 Live")))
	sb.WriteString(fmt.Sprintf("    <link>%s/</link>\n", base))
	sb.WriteString(fmt.Sprintf("    <description>%s</description>\n", html.EscapeString("TN24 (tn 24) Latest Tamil Nadu news, breaking news, politics, cinema, and district news live 24x7.")))
	sb.WriteString("    <language>ta</language>\n")
	sb.WriteString(fmt.Sprintf("    <lastBuildDate>%s</lastBuildDate>\n", time.Now().Format(time.RFC1123Z)))
	sb.WriteString(fmt.Sprintf("    <atom:link href=\"%s/rss.xml\" rel=\"self\" type=\"application/rss+xml\"/>\n", base))

	if h.conn != nil {
		rows, err := h.conn.Query(r.Context(), `
			SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
			       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
			       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'),
			       COALESCE(c.published_at, c.created_at),
			       COALESCE(c.slug, '')
			FROM content c
			LEFT JOIN video_links vl ON c.id = vl.content_id
			LEFT JOIN stories s ON c.id = s.content_id
			LEFT JOIN photos p ON c.id = p.content_id
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			WHERE c.status = 'PUBLISHED'
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 75
		`)
		if err == nil {
			defer rows.Close()
			seenTitles := make(map[string]bool)
			emitted := 0
			for rows.Next() {
				var id, title, desc, thumb, district, cat, slug string
				var pubAt time.Time
				if err := rows.Scan(&id, &title, &desc, &thumb, &district, &cat, &pubAt, &slug); err == nil {
					norm := scraper.NormalizeTitle(title)
					if len([]rune(norm)) >= 8 {
						if seenTitles[norm] {
							continue
						}
						seenTitles[norm] = true
					}
					cleanTitle := html.EscapeString(cleanHeadlineForSEO(title))
					cleanDesc := html.EscapeString(strings.TrimSpace(scraper.CleanHTML(desc)))
					postURL := articleURL(base, slug, id)
					if strings.TrimSpace(thumb) == "" {
						thumb = scraper.GetFallbackImageWithPerson(cleanTitle, district, cat)
					}
					if strings.HasPrefix(thumb, "/") {
						thumb = fmt.Sprintf("%s%s", base, thumb)
					}

					sb.WriteString("    <item>\n")
					sb.WriteString(fmt.Sprintf("      <title>%s</title>\n", cleanTitle))
					sb.WriteString(fmt.Sprintf("      <link>%s</link>\n", postURL))
					sb.WriteString(fmt.Sprintf("      <guid isPermaLink=\"true\">%s</guid>\n", postURL))
					sb.WriteString(fmt.Sprintf("      <pubDate>%s</pubDate>\n", pubAt.Format(time.RFC1123Z)))
					sb.WriteString(fmt.Sprintf("      <category>%s</category>\n", html.EscapeString(cat)))
					sb.WriteString(fmt.Sprintf("      <description>%s</description>\n", cleanDesc))
					if thumb != "" {
						sb.WriteString(fmt.Sprintf("      <media:content url=\"%s\" medium=\"image\"/>\n", html.EscapeString(thumb)))
					}
					sb.WriteString("    </item>\n")
					emitted++
					if emitted >= 50 {
						break
					}
				}
			}
		}
	}

	sb.WriteString("  </channel>\n")
	sb.WriteString("</rss>\n")
	_, _ = w.Write([]byte(sb.String()))
}

func (h *PortalHandler) HandlePortalFeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = w.Write([]byte(`{"success":false,"message":"Method not allowed"}`))
		return
	}

	if h.conn == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"success":false,"message":"Database not connected"}`))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	districtFilter := strings.TrimSpace(r.URL.Query().Get("district"))
	categoryFilter := strings.TrimSpace(r.URL.Query().Get("category"))
	searchQuery := strings.TrimSpace(r.URL.Query().Get("q"))
	viralFilter := strings.TrimSpace(r.URL.Query().Get("viral"))
	langFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))

	// Portal displays APPROVED (PUBLISHED) content from the permanent archive
	// (90-day window keeps the homepage and feeds substantially populated for
	// readers, Googlebot, and AdSense review; PUBLISHED items are never auto-deleted).
	// Thin-content guard: hide stubs under 200 chars so the portal, sitemap and
	// AdSense crawler only see substantial articles (AdSense "low value" fix).
	whereClauses := []string{"c.status = 'PUBLISHED'", "COALESCE(c.published_at, c.created_at) >= NOW() - interval '90 days'", "LENGTH(COALESCE(c.description, '')) >= 200"}
	var args []interface{}
	argIdx := 1

	if viralFilter == "true" {
		whereClauses = append(whereClauses, "c.is_viral = TRUE")
	}

	if langFilter == "ta" {
		whereClauses = append(whereClauses, "(c.title ~ '[\\u0B80-\\u0BFF]' OR COALESCE(c.description, '') ~ '[\\u0B80-\\u0BFF]')")
	} else if langFilter == "en" {
		whereClauses = append(whereClauses, "(c.title !~ '[\\u0B80-\\u0BFF]' AND COALESCE(c.description, '') !~ '[\\u0B80-\\u0BFF]')")
	}

	if districtFilter != "" && districtFilter != "All Districts" && districtFilter != "ALL" && districtFilter != "TN-ALL / REGIONAL" {
		aliases, hasAliases := getDistrictAliases(districtFilter)
		if hasAliases && len(aliases) > 0 {
			var distParts []string
			distParts = append(distParts, fmt.Sprintf("d.name ILIKE $%d", argIdx))
			args = append(args, "%"+districtFilter+"%")
			argIdx++
			for _, alias := range aliases {
				distParts = append(distParts, fmt.Sprintf("(c.title ILIKE $%d OR COALESCE(c.description, '') ILIKE $%d OR d.name ILIKE $%d)", argIdx, argIdx, argIdx))
				args = append(args, "%"+alias+"%")
				argIdx++
			}
			whereClauses = append(whereClauses, "("+strings.Join(distParts, " OR ")+")")
		} else {
			whereClauses = append(whereClauses, fmt.Sprintf("(d.name ILIKE $%d OR c.title ILIKE $%d OR COALESCE(c.description, '') ILIKE $%d)", argIdx, argIdx, argIdx))
			args = append(args, "%"+districtFilter+"%")
			argIdx++
		}
	}

	if categoryFilter != "" && categoryFilter != "All" && categoryFilter != "ALL" {
		catLower := strings.ToLower(categoryFilter)
		switch catLower {
		case "sports":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%Sports%' OR c.title ILIKE '%கிரிக்கெட்%' OR c.title ILIKE '%கால்பந்து%' OR c.title ILIKE '%துலீப்%' OR c.title ILIKE '%ஐபிஎல்%' OR c.title ILIKE '%cricket%' OR c.title ILIKE '%football%' OR c.title ILIKE '%ipl%' OR c.title ILIKE '%ரோகித்%' OR c.title ILIKE '%தோனி%' OR c.title ILIKE '%கோலி%' OR c.title ILIKE '%செஸ்%' OR c.title ILIKE '%கபடி%' OR c.title ILIKE '%தடகள%' OR c.title ILIKE '%விளையாட்டு செய்தி%' OR c.title ILIKE '%விளையாட்டு அரங்கம்%') AND c.title NOT ILIKE '%NOTE THIS POINT%' AND c.title NOT ILIKE '%அரசியல்%' AND c.title NOT ILIKE '%கூட்டாட்சி%'")
		case "crime":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%Crime%' OR c.title ILIKE '%crime%' OR c.title ILIKE '%குற்றம்%' OR c.title ILIKE '%கைது%' OR c.title ILIKE '%போலீஸ்%' OR c.title ILIKE '%கொலை%' OR c.title ILIKE '%மோசடி%' OR c.title ILIKE '%police%' OR c.title ILIKE '%arrest%')")
		case "politics":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%Politics%' OR c.title ILIKE '%அரசியல்%' OR c.title ILIKE '%அரசு%' OR c.title ILIKE '%கட்சி%' OR c.title ILIKE '%தேர்தல்%' OR c.title ILIKE '%முதல்வர்%' OR c.title ILIKE '%அமைச்சர்%' OR c.title ILIKE '%திமுக%' OR c.title ILIKE '%அதிமுக%' OR c.title ILIKE '%பாஜக%' OR c.title ILIKE '%தவெக%' OR c.title ILIKE '%MLA%' OR c.title ILIKE '%MP%' OR c.title ILIKE '%politics%' OR c.title ILIKE '%minister%' OR c.title ILIKE '%government%' OR COALESCE(c.description, '') ILIKE '%அரசியல்%' OR COALESCE(c.description, '') ILIKE '%அரசு%' OR COALESCE(c.description, '') ILIKE '%முதல்வர்%' OR COALESCE(c.description, '') ILIKE '%அமைச்சர்%')")
		case "technical", "tech":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%Tech%' OR c.title ILIKE '%tech%' OR c.title ILIKE '%ai%' OR c.title ILIKE '%crypto%' OR c.title ILIKE '%bitcoin%' OR c.title ILIKE '%software%' OR c.title ILIKE '%இஸ்ரோ%' OR c.title ILIKE '%விண்கலம்%' OR c.title ILIKE '%செயற்கைக்கோள்%' OR c.title ILIKE '%தொழில்நுட்ப%' OR c.title ILIKE '%சாப்ட்வேர்%' OR c.title ILIKE '%digital%' OR c.title ILIKE '%science%' OR COALESCE(c.description, '') ILIKE '%tech%' OR COALESCE(c.description, '') ILIKE '%தொழில்நுட்ப%' OR COALESCE(c.description, '') ILIKE '%இஸ்ரோ%')")
		case "business":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%Business%' OR cat.name ILIKE '%Finance%' OR c.title ILIKE '%business%' OR c.title ILIKE '%market%' OR c.title ILIKE '%finance%' OR c.title ILIKE '%bank%' OR c.title ILIKE '%வங்கி%' OR c.title ILIKE '%ரூபாய்%' OR c.title ILIKE '%பொருளாதார%' OR c.title ILIKE '%பங்கு%' OR c.title ILIKE '%தங்கம்%' OR c.title ILIKE '%விலை%' OR COALESCE(c.description, '') ILIKE '%finance%' OR COALESCE(c.description, '') ILIKE '%வங்கி%' OR COALESCE(c.description, '') ILIKE '%ரூபாய்%' OR COALESCE(c.description, '') ILIKE '%business%')")
		case "entertainment", "cinema":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%Entertainment%' OR cat.name ILIKE '%Cinema%' OR c.title ILIKE '%cinema%' OR c.title ILIKE '%movie%' OR c.title ILIKE '%actor%' OR c.title ILIKE '%திரைப்பட%' OR c.title ILIKE '%நடிக%' OR c.title ILIKE '%Bigg Boss%' OR c.title ILIKE '%படம்%' OR c.title ILIKE '%விஜய்%' OR c.title ILIKE '%அஜித்%' OR c.title ILIKE '%ரஜினி%' OR c.title ILIKE '%கமல்%' OR c.title ILIKE '%பாடல்%' OR COALESCE(c.description, '') ILIKE '%cinema%' OR COALESCE(c.description, '') ILIKE '%திரைப்பட%' OR COALESCE(c.description, '') ILIKE '%நடிக%')")
		case "news", "civic":
			whereClauses = append(whereClauses, "(cat.name ILIKE '%News%' OR cat.name ILIKE '%Civic%' OR cat.name ILIKE '%General%' OR c.title ILIKE '%செய்தி%' OR c.title ILIKE '%மக்கள்%' OR c.title ILIKE '%மாவட்டம்%' OR COALESCE(c.description, '') ILIKE '%செய்தி%')")
		case "user corner", "user-corner", "வாசகர் அரங்கம்":
			whereClauses = append(whereClauses, "(c.source_type = 'USER' OR cat.slug = 'user-corner' OR cat.name ILIKE '%User Corner%')")
		default:
			whereClauses = append(whereClauses, fmt.Sprintf("(cat.name ILIKE $%d OR c.title ILIKE $%d OR COALESCE(c.description, '') ILIKE $%d)", argIdx, argIdx, argIdx))
			args = append(args, "%"+categoryFilter+"%", "%"+categoryFilter+"%", "%"+categoryFilter+"%")
			argIdx++
		}
	}

	if searchQuery != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(c.title ILIKE $%d OR c.description ILIKE $%d OR d.name ILIKE $%d)", argIdx, argIdx, argIdx))
		args = append(args, "%"+searchQuery+"%")
		argIdx++
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	var mainBannerID, adHeaderID, adSidebarID, adInfeedID, adSquareID string
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'portal_main_banner_id'").Scan(&mainBannerID)
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'portal_ad_banner_header_id'").Scan(&adHeaderID)
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'portal_ad_banner_sidebar_id'").Scan(&adSidebarID)
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'portal_ad_banner_infeed_id'").Scan(&adInfeedID)
	_ = h.conn.QueryRow(ctx, "SELECT value FROM system_settings WHERE key = 'portal_ad_banner_square_id'").Scan(&adSquareID)

	query := fmt.Sprintf(`
		SELECT c.id, c.title, COALESCE(s.body, c.description, ''), c.content_type, COALESCE(c.source_url, ''),
		       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), c.status,
		       COALESCE(vl.external_video_id, ''), COALESCE(vl.canonical_url, ''), COALESCE(vl.platform, ''),
		       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
		       COALESCE(c.published_at, c.created_at), COALESCE(c.is_viral, false),
		       COALESCE(c.slug, ''),
		       COALESCE(c.source_type, 'SCRAPER'),
		       COALESCE(up.full_name, u.username, ''),
		       COALESCE(u.username, '')
		FROM content c
		LEFT JOIN districts d ON c.district_id = d.id
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN video_links vl ON c.id = vl.content_id
		LEFT JOIN stories s ON c.id = s.content_id
		LEFT JOIN photos p ON c.id = p.content_id
		LEFT JOIN users u ON c.author_user_id = u.id
		LEFT JOIN user_profiles up ON u.id = up.user_id
		WHERE %s
		ORDER BY COALESCE(c.published_at, c.created_at) DESC, c.id DESC
		LIMIT 40
	`, whereSQL)

	rows, err := h.conn.Query(ctx, query, args...)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	defer rows.Close()

	var allItems []ArticleItem
	viralCount := 0

	authorPool := []string{"Adam Smith", "P. Senthil Nathan", "K. Radhakrishnan", "Meera Ramanathan", "TN24 Editorial", "S. Vijayakumar", "Ananya Sundaram"}

	for rows.Next() {
		var it ArticleItem
		var cid pgtype.UUID
		var srcType, authorFullName, authorUsername string
		err := rows.Scan(&cid, &it.Title, &it.Description, &it.ContentType, &it.SourceURL,
			&it.District, &it.Category, &it.Status, &it.VideoID, &it.VideoURL, &it.VideoType, &it.Thumbnail, &it.CreatedAt, &it.IsViral, &it.Slug,
			&srcType, &authorFullName, &authorUsername)
		if err == nil {
			it.ID = fmtUUID(cid)
			if it.Slug == "" {
				it.Slug = scraper.GenerateArticleSlug(it.Title, it.ID)
			}
			it.Title = scraper.CleanHTML(it.Title)
			fullDesc := sanitizeEditorialDescription(scraper.CleanHTML(it.Description), it.Title, it.District)
			it.Language = scraper.DetectLanguage(it.Title + " " + fullDesc)
			// Return a compact preview snippet in the feed listing to keep outbound bandwidth minimal.
			// Full article text is loaded on demand from /api/portal/post?id=<id> or SSR /news/<slug>.
			it.Description = truncateCleanBoundary(fullDesc, 240)
			if it.IsViral {
				viralCount++
			}
			if strings.TrimSpace(it.Thumbnail) == "" {
				it.Thumbnail = scraper.GetFallbackImageWithPerson(it.Title, it.District, it.Category)
			}
			it.SourceType = srcType
			it.AuthorUsername = authorUsername
			if srcType == "USER" {
				if authorFullName != "" {
					it.Author = authorFullName
				} else if authorUsername != "" {
					it.Author = authorUsername
				} else {
					it.Author = "வாசகர் நிருபர்"
				}
			} else {
				idx := 0
				if len(it.ID) > 0 {
					idx = int(it.ID[len(it.ID)-1]) % len(authorPool)
				}
				it.Author = authorPool[idx]
			}
			allItems = append(allItems, it)
		}
	}

	// In-memory duplicate removal: retain latest one (allItems is already sorted by latest first)
	var distinctItems []ArticleItem
	seenNormTitles := make(map[string]bool)
	seenCanonURLs := make(map[string]bool)
	seenVideoIDs := make(map[string]bool)

	for _, it := range allItems {
		normT := scraper.NormalizeTitle(it.Title)
		canonU := scraper.CanonicalizeURL(it.SourceURL)

		if len([]rune(normT)) >= 8 {
			if seenNormTitles[normT] {
				continue
			}
			seenNormTitles[normT] = true
		}
		if canonU != "" && canonU != "http://" && canonU != "https://" {
			if seenCanonURLs[canonU] {
				continue
			}
			seenCanonURLs[canonU] = true
		}
		if it.VideoID != "" {
			if seenVideoIDs[it.VideoID] {
				continue
			}
			seenVideoIDs[it.VideoID] = true
		}
		distinctItems = append(distinctItems, it)
	}

	// Strictly ensure allItems is sorted newest first by CreatedAt / PublishedAt
	sort.SliceStable(distinctItems, func(i, j int) bool {
		return distinctItems[i].CreatedAt.After(distinctItems[j].CreatedAt)
	})
	allItems = distinctItems

	resp := PortalFeedResponse{
		HeroTeasers:    make([]ArticleItem, 0),
		LeftFeed:       make([]ArticleItem, 0),
		PressReleases:  make([]ArticleItem, 0),
		CenterArticles: make([]ArticleItem, 0),
		MostRead:       make([]ArticleItem, 0),
		Districts:      []string{"Chennai", "Coimbatore", "Madurai", "Tiruchirappalli", "Salem", "Tirunelveli", "Erode", "Vellore", "Thanjavur", "Kanyakumari", "Ranipet", "Dindigul"},
		Categories:     []string{"News", "Politics", "Civic", "Business", "Technical", "Entertainment", "Crime", "Sports"},
		TotalCount:     len(allItems),
		ViralCount:     viralCount,
		Banners:        make(map[string]*AdBannerSlot),
	}

	// Determine Hero banner
	var heroItem *ArticleItem
	if mainBannerID != "" && districtFilter == "" && categoryFilter == "" && searchQuery == "" {
		// Check if already in allItems
		for i, it := range allItems {
			if it.ID == mainBannerID {
				heroCopy := it
				heroItem = &heroCopy
				allItems = append(allItems[:i], allItems[i+1:]...)
				break
			}
		}
		// If not in top 60, fetch directly
		if heroItem == nil {
			var it ArticleItem
			var cid pgtype.UUID
			singleQ := `
				SELECT c.id, c.title, COALESCE(c.description, ''), c.content_type, COALESCE(c.source_url, ''),
				       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), c.status,
				       COALESCE(vl.external_video_id, ''), COALESCE(vl.canonical_url, ''), COALESCE(vl.platform, ''),
				       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
				       COALESCE(c.published_at, c.created_at), COALESCE(c.is_viral, false)
				FROM content c
				LEFT JOIN districts d ON c.district_id = d.id
				LEFT JOIN categories cat ON c.category_id = cat.id
				LEFT JOIN video_links vl ON c.id = vl.content_id
				LEFT JOIN stories s ON c.id = s.content_id
				LEFT JOIN photos p ON c.id = p.content_id
				WHERE c.id::text = $1 AND c.status = 'PUBLISHED'
				LIMIT 1
			`
			err := h.conn.QueryRow(ctx, singleQ, mainBannerID).Scan(
				&cid, &it.Title, &it.Description, &it.ContentType, &it.SourceURL,
				&it.District, &it.Category, &it.Status, &it.VideoID, &it.VideoURL, &it.VideoType, &it.Thumbnail, &it.CreatedAt, &it.IsViral,
			)
			if err == nil {
				it.ID = fmtUUID(cid)
				it.Title = scraper.CleanHTML(it.Title)
				it.Description = sanitizeEditorialDescription(scraper.CleanHTML(it.Description), it.Title, it.District)
				if strings.TrimSpace(it.Thumbnail) == "" {
					it.Thumbnail = scraper.GetFallbackImageWithPerson(it.Title, it.District, it.Category)
				}
				it.Author = "TN24 Chief Correspondent"
				heroItem = &it
			}
		}
	}

	if heroItem == nil && len(allItems) > 0 {
		bestIdx := 0
		// Pick from the top 5 newest articles the first one that has a clean thumbnail
		topCheck := 5
		if len(allItems) < topCheck {
			topCheck = len(allItems)
		}
		for i := 0; i < topCheck; i++ {
			it := allItems[i]
			hasRealImage := strings.TrimSpace(it.Thumbnail) != "" &&
				!strings.Contains(it.Thumbnail, "upload.wikimedia.org") &&
				!strings.Contains(it.Thumbnail, "/admin/api/maps/svg") &&
				!strings.Contains(it.Thumbnail, "dummy.svg")
			if hasRealImage {
				bestIdx = i
				break
			}
		}

		chosen := allItems[bestIdx]
		heroItem = &chosen
		allItems = append(allItems[:bestIdx], allItems[bestIdx+1:]...)
	}
	resp.Hero = heroItem

	// Helper to find or load item for Ad slot
	findOrLoadItem := func(slotID string) *ArticleItem {
		if slotID == "" {
			return nil
		}
		for _, it := range allItems {
			if it.ID == slotID {
				cp := it
				return &cp
			}
		}
		var it ArticleItem
		var cid pgtype.UUID
		singleQ := `
			SELECT c.id, c.title, COALESCE(c.description, ''), c.content_type, COALESCE(c.source_url, ''),
			       COALESCE(d.name, 'Tamil Nadu'), COALESCE(cat.name, 'News'), c.status,
			       COALESCE(vl.external_video_id, ''), COALESCE(vl.canonical_url, ''), COALESCE(vl.platform, ''),
			       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
			       COALESCE(c.published_at, c.created_at), COALESCE(c.is_viral, false)
			FROM content c
			LEFT JOIN districts d ON c.district_id = d.id
			LEFT JOIN categories cat ON c.category_id = cat.id
			LEFT JOIN video_links vl ON c.id = vl.content_id
			LEFT JOIN stories s ON c.id = s.content_id
			LEFT JOIN photos p ON c.id = p.content_id
			WHERE c.id::text = $1 AND c.status = 'PUBLISHED'
			LIMIT 1
		`
		err := h.conn.QueryRow(ctx, singleQ, slotID).Scan(
			&cid, &it.Title, &it.Description, &it.ContentType, &it.SourceURL,
			&it.District, &it.Category, &it.Status, &it.VideoID, &it.VideoURL, &it.VideoType, &it.Thumbnail, &it.CreatedAt, &it.IsViral,
		)
		if err == nil {
			it.ID = fmtUUID(cid)
			it.Title = scraper.CleanHTML(it.Title)
			fullDesc := scraper.CleanHTML(it.Description)
			it.Language = scraper.DetectLanguage(it.Title + " " + fullDesc)
			it.Description = truncateCleanBoundary(fullDesc, 240)
			if strings.TrimSpace(it.Thumbnail) == "" {
				it.Thumbnail = scraper.GetFallbackImageWithPerson(it.Title, it.District, it.Category)
			}
			it.Author = "TN24 Editorial"
			return &it
		}
		return nil
	}

	assignSlot := func(slotName, slotID string) {
		if slotID != "" {
			if it := findOrLoadItem(slotID); it != nil {
				resp.Banners[slotName] = &AdBannerSlot{
					Type:    "article",
					Article: it,
				}
				return
			}
		}
		resp.Banners[slotName] = &AdBannerSlot{
			Type:     "brand",
			AssetURL: "/assets/brand/tn24-" + slotName + ".svg?v=20260908c",
		}
	}

	assignSlot("header", adHeaderID)
	assignSlot("sidebar", adSidebarID)
	assignSlot("infeed", adInfeedID)
	assignSlot("square", adSquareID)

	isFiltered := (districtFilter != "" || categoryFilter != "" || viralFilter == "true" || searchQuery != "")
	if isFiltered {
		// When a filter is active (e.g. Sports, Viral Radar, or specific District/Search),
		// all matched articles must be presented directly in the Center Editorial feed!
		if heroItem != nil {
			resp.CenterArticles = append(resp.CenterArticles, *heroItem)
		}
		resp.CenterArticles = append(resp.CenterArticles, allItems...)
		for i := 0; i < len(allItems) && i < 3; i++ {
			resp.HeroTeasers = append(resp.HeroTeasers, allItems[i])
		}
		for i := 0; i < len(allItems) && i < 5; i++ {
			resp.LeftFeed = append(resp.LeftFeed, allItems[i])
		}
	} else {
		for i := 0; i < len(allItems) && i < 3; i++ {
			resp.HeroTeasers = append(resp.HeroTeasers, allItems[i])
		}

		for i := 0; i < len(allItems) && i < 6; i++ {
			resp.LeftFeed = append(resp.LeftFeed, allItems[i])
		}

		for i := 0; i < len(allItems) && i < 6; i++ {
			resp.PressReleases = append(resp.PressReleases, allItems[i])
		}

		// Center editorial grid shows all articles in strictly newest-first order
		resp.CenterArticles = append(resp.CenterArticles, allItems...)
	}

	// Guarantee strict newest-first ordering on the Center Articles feed
	sort.SliceStable(resp.CenterArticles, func(i, j int) bool {
		return resp.CenterArticles[i].CreatedAt.After(resp.CenterArticles[j].CreatedAt)
	})

	// Populate MostRead: prioritize viral articles and high-interest stories, maintaining genuine engagement ranking
	mostReadPool := make([]ArticleItem, len(allItems))
	copy(mostReadPool, allItems)
	sort.SliceStable(mostReadPool, func(i, j int) bool {
		scoreI := 0
		scoreJ := 0
		if mostReadPool[i].IsViral {
			scoreI += 100
		}
		if mostReadPool[j].IsViral {
			scoreJ += 100
		}
		if !strings.Contains(mostReadPool[i].Thumbnail, "/admin/api/maps/svg") && strings.TrimSpace(mostReadPool[i].Thumbnail) != "" {
			scoreI += 20
		}
		if !strings.Contains(mostReadPool[j].Thumbnail, "/admin/api/maps/svg") && strings.TrimSpace(mostReadPool[j].Thumbnail) != "" {
			scoreJ += 20
		}
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		return mostReadPool[i].CreatedAt.After(mostReadPool[j].CreatedAt)
	})
	for i := 0; i < len(mostReadPool) && i < 5; i++ {
		resp.MostRead = append(resp.MostRead, mostReadPool[i])
	}

	resp.Events = GenerateRealtimeTNEvents(time.Now())

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60, s-maxage=120, stale-while-revalidate=300")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    resp,
		"message": "Portal feed fetched successfully",
	})
}

func GenerateRealtimeTNEvents(now time.Time) []EventItem {
	d1Start := now.AddDate(0, 0, 4)
	d1End := now.AddDate(0, 0, 6)
	d2Start := now.AddDate(0, 0, 9)
	d2End := now.AddDate(0, 0, 11)
	d3Start := now.AddDate(0, 0, 16)
	d3End := now.AddDate(0, 0, 19)
	d4Start := now.AddDate(0, 0, 24)
	d4End := now.AddDate(0, 0, 26)
	d5Start := now.AddDate(0, 1, 2)
	d5End := now.AddDate(0, 1, 5)
	d6Start := now.AddDate(0, 1, 10)
	d6End := now.AddDate(0, 1, 12)
	d7Start := now.AddDate(0, 1, 18)
	d7End := now.AddDate(0, 1, 20)
	d8Start := now.AddDate(0, 2, 5)
	d8End := now.AddDate(0, 2, 7)

	fmtRange := func(s, e time.Time) string {
		if s.Month() == e.Month() {
			return fmt.Sprintf("%s %02d - %02d, %d", strings.ToUpper(s.Format("Jan")), s.Day(), e.Day(), s.Year())
		}
		return fmt.Sprintf("%s %02d - %s %02d, %d", strings.ToUpper(s.Format("Jan")), s.Day(), strings.ToUpper(e.Format("Jan")), e.Day(), s.Year())
	}

	return []EventItem{
		{
			ID:          "event-1",
			Title:       "TN Global Investors Meet & Innovation Summit",
			Category:    "Governance & Industry",
			District:    "Chennai",
			Venue:       "Chennai Trade Centre • Nandambakkam",
			Badge:       "TN",
			BadgeColor:  "#0284c7",
			DateDisplay: fmtRange(d1Start, d1End),
			Countdown:   "In 4 Days",
			Status:      "REGISTRATION OPEN",
			Description: "Premier global summit hosting international delegates, tech entrepreneurs, policy makers, and industrial leaders to accelerate Tamil Nadu's $1 Trillion economy roadmap.",
		},
		{
			ID:          "event-2",
			Title:       "Tamil Nadu Agri-Tech & Modern Farmers Summit",
			Category:    "Agriculture & Innovation",
			District:    "Madurai",
			Venue:       "Madurai Convention Centre • Madurai",
			Badge:       "AG",
			BadgeColor:  "#16a34a",
			DateDisplay: fmtRange(d2Start, d2End),
			Countdown:   "In 9 Days",
			Status:      "UPCOMING",
			Description: "State-level agricultural exhibition featuring drone farming, precision irrigation, organic horticulture value chain, and direct farmer-to-market trade pavilions.",
		},
		{
			ID:          "event-3",
			Title:       "Coimbatore International EV & Automation Expo",
			Category:    "Tech & Manufacturing",
			District:    "Coimbatore",
			Venue:       "CODISSIA Trade Fair Complex • Coimbatore",
			Badge:       "EV",
			BadgeColor:  "#8b5cf6",
			DateDisplay: fmtRange(d3Start, d3End),
			Countdown:   "In 2 Weeks",
			Status:      "FEATURED",
			Description: "South India's flagship electric mobility, battery technology, and smart factory robotics showcase with over 350+ global manufacturers and research institutes.",
		},
		{
			ID:          "event-4",
			Title:       "Tamil Nadu Cultural & International Book Fair",
			Category:    "Arts & Literature",
			District:    "Tiruchirappalli",
			Venue:       "YMCA International Grounds • Tiruchirappalli",
			Badge:       "CL",
			BadgeColor:  "#ea580c",
			DateDisplay: fmtRange(d4Start, d4End),
			Countdown:   "In 3 Weeks",
			Status:      "OPEN TO PUBLIC",
			Description: "Celebrating classical and contemporary Tamil literature, digital publishing, multilingual authors panel, and cultural performing arts pavilions.",
		},
		{
			ID:          "event-5",
			Title:       "TN State Youth & CM Trophy Sports Championship",
			Category:    "Sports & Athletics",
			District:    "Chennai",
			Venue:       "Jawaharlal Nehru Stadium • Chennai",
			Badge:       "SP",
			BadgeColor:  "#ec4899",
			DateDisplay: fmtRange(d5Start, d5End),
			Countdown:   "Next Month",
			Status:      "CONFIRMED",
			Description: "State-wide inter-district athletic championships, swimming, football, kabaddi, and track events featuring top emerging athletes from all 38 districts.",
		},
		{
			ID:          "event-6",
			Title:       "Salem Global Textile & Sustainable Handloom Conclave",
			Category:    "Commerce & Textile",
			District:    "Salem",
			Venue:       "Salem Trade Centre • Shevapet",
			Badge:       "TX",
			BadgeColor:  "#0d9488",
			DateDisplay: fmtRange(d6Start, d6End),
			Countdown:   "In 6 Weeks",
			Status:      "BUYER PASSES",
			Description: "International textile buyer-seller meet focusing on technical textiles, sustainable organic dyes, modern spinning innovations, and export corridors.",
		},
		{
			ID:          "event-7",
			Title:       "Hosur Advanced Aerospace & Defense Manufacturing Expo",
			Category:    "Aerospace & Defense",
			District:    "Krishnagiri",
			Venue:       "Hosur Industrial Growth Centre • Hosur",
			Badge:       "AD",
			BadgeColor:  "#6366f1",
			DateDisplay: fmtRange(d7Start, d7End),
			Countdown:   "In 7 Weeks",
			Status:      "INDUSTRY PASS",
			Description: "Showcasing Tamil Nadu Defense Industrial Corridor components, drone propulsion systems, precision machining, and avionics supply chains.",
		},
		{
			ID:          "event-8",
			Title:       "Thanjavur Heritage Tourism & Chola Architecture Conclave",
			Category:    "Tourism & Heritage",
			District:    "Thanjavur",
			Venue:       "Royal Palace Heritage Complex • Thanjavur",
			Badge:       "TR",
			BadgeColor:  "#eab308",
			DateDisplay: fmtRange(d8Start, d8End),
			Countdown:   "Next Quarter",
			Status:      "DELEGATE REGISTRATION",
			Description: "UNESCO world heritage celebration, temple art preservation conference, classical Thanjavur arts festival, and eco-tourism promotion panels.",
		},
	}
}

func (h *PortalHandler) HandleBrandAssets(w http.ResponseWriter, r *http.Request) {
	rawPath := r.URL.Path
	parts := strings.Split(rawPath, "/")
	name := ""
	if len(parts) > 0 {
		name = parts[len(parts)-1]
	}
	name = strings.ToLower(strings.TrimSpace(name))

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	if r.URL.Query().Get("v") != "" {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=604800, stale-while-revalidate=86400")
	}

	switch name {
	case "tn24-logo.svg":
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 260 52" width="260" height="52">
			<defs>
				<linearGradient id="logoCapsuleBg" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#0b1329" />
					<stop offset="50%" stop-color="#070d1c" />
					<stop offset="100%" stop-color="#030712" />
				</linearGradient>
				<linearGradient id="capsuleBorder" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#38bdf8" />
					<stop offset="50%" stop-color="#6366f1" />
					<stop offset="100%" stop-color="#f43f5e" />
				</linearGradient>
				<linearGradient id="emblemBg" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#1e293b" />
					<stop offset="100%" stop-color="#0f172a" />
				</linearGradient>
				<linearGradient id="badge24" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#ef4444" />
					<stop offset="100%" stop-color="#f97316" />
				</linearGradient>
			</defs>
			<rect x="1" y="1" width="258" height="50" rx="10" fill="url(#logoCapsuleBg)" stroke="url(#capsuleBorder)" stroke-width="1.2" />
			<rect x="7" y="7" width="36" height="36" rx="8" fill="url(#emblemBg)" stroke="#38bdf8" stroke-width="1.2" />
			<path d="M 23 13 L 30 13 L 23 23 L 31 23 L 19 37 L 23 27 L 17 27 Z" fill="#38bdf8" />
			<text x="52" y="32" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="900" font-size="24" fill="#ffffff" letter-spacing="0.5">TN</text>
			<rect x="92" y="12" width="42" height="24" rx="5" fill="url(#badge24)" />
			<text x="113" y="29.5" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="900" font-size="16" fill="#ffffff" text-anchor="middle" letter-spacing="0.5">24</text>
			<rect x="142" y="15" width="38" height="18" rx="4" fill="#0284c7" />
			<circle cx="150" cy="24" r="2.5" fill="#f43f5e" />
			<text x="165" y="27.5" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="8.5" fill="#ffffff" text-anchor="middle" letter-spacing="0.5">LIVE</text>
			<text x="53" y="44" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="7.5" fill="#94a3b8" letter-spacing="1.2">24/7 TAMIL NADU NEWS</text>
		</svg>`))
	case "tn24-profile.jpg", "profile.jpg":
		if jpgPath := resolveBrandProfileImagePath(); jpgPath != "" {
			w.Header().Set("Content-Type", "image/jpeg")
			http.ServeFile(w, r, jpgPath)
			return
		}
		fallthrough
	case "tn24-profile.svg", "profile.svg":
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" width="512" height="512">
			<defs>
				<radialGradient id="profileBg" cx="50%" cy="50%" r="50%">
					<stop offset="0%" stop-color="#0b1329" />
					<stop offset="80%" stop-color="#030712" />
					<stop offset="100%" stop-color="#010308" />
				</radialGradient>
				<linearGradient id="profileRing" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#38bdf8" />
					<stop offset="50%" stop-color="#6366f1" />
					<stop offset="100%" stop-color="#f43f5e" />
				</linearGradient>
				<linearGradient id="shieldFill" x1="0%" y1="0%" x2="0%" y2="100%">
					<stop offset="0%" stop-color="#0f172a" />
					<stop offset="100%" stop-color="#020617" />
				</linearGradient>
				<linearGradient id="badge24Profile" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#ef4444" />
					<stop offset="100%" stop-color="#f97316" />
				</linearGradient>
				<linearGradient id="livePillBg" x1="0%" y1="0%" x2="100%" y2="0%">
					<stop offset="0%" stop-color="#0369a1" />
					<stop offset="100%" stop-color="#0284c7" />
				</linearGradient>
				<filter id="glowG" x="-20%" y="-20%" width="140%" height="140%">
					<feGaussianBlur stdDeviation="6" result="blur" />
					<feComposite in="SourceGraphic" in2="blur" operator="over" />
				</filter>
			</defs>
			<!-- Circular Profile Canvas -->
			<circle cx="256" cy="256" r="250" fill="url(#profileBg)" stroke="url(#profileRing)" stroke-width="6" />
			
			<!-- Background Glow Emblem -->
			<path d="M 256 95 L 365 145 L 365 270 C 365 345 256 395 256 395 C 256 395 147 345 147 270 L 147 145 Z" fill="url(#shieldFill)" stroke="#38bdf8" stroke-width="3.5" filter="url(#glowG)" opacity="0.9" />
			
			<!-- Inner Shield Border -->
			<path d="M 256 112 L 350 155 L 350 265 C 350 330 256 375 256 375 C 256 375 162 330 162 265 L 162 155 Z" fill="none" stroke="rgba(244,63,94,0.4)" stroke-width="2" />
			
			<!-- Center Brand Typography -->
			<g transform="translate(0, -10)">
				<text x="180" y="272" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="900" font-size="115" fill="#ffffff" text-anchor="middle" letter-spacing="-2">TN</text>
				<rect x="256" y="180" width="135" height="100" rx="22" fill="url(#badge24Profile)" filter="url(#glowG)" />
				<text x="323" y="260" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="900" font-size="78" fill="#ffffff" text-anchor="middle">24</text>
			</g>

			<!-- 24/7 Live Capsule -->
			<g transform="translate(0, 15)">
				<rect x="156" y="320" width="200" height="42" rx="21" fill="url(#livePillBg)" stroke="#38bdf8" stroke-width="2" />
				<circle cx="180" cy="341" r="5.5" fill="#4ade80" />
				<text x="260" y="347" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="900" font-size="16" fill="#ffffff" text-anchor="middle" letter-spacing="2.5">24/7 LIVE</text>
				<circle cx="332" cy="341" r="5.5" fill="#ef4444" />
			</g>

			<!-- Bottom State Tagline -->
			<text x="256" y="442" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="14" fill="#38bdf8" text-anchor="middle" letter-spacing="4">TAMIL NADU NEWS</text>
		</svg>`))
	case "tn24-icon.svg", "favicon.svg", "favicon.ico", "favicon.png", "icon.svg":
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write([]byte(GetBrandFaviconSVG()))
		return
	case "tn24-header.svg", "tn24-leaderboard.svg":
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 728 90" width="728" height="90">
			<defs>
				<linearGradient id="bgH" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#091326" />
					<stop offset="100%" stop-color="#0f172a" />
				</linearGradient>
				<pattern id="gridH" width="20" height="20" patternUnits="userSpaceOnUse">
					<line x1="0" y1="0" x2="20" y2="0" stroke="rgba(56,189,248,0.07)" stroke-width="1" />
					<line x1="0" y1="0" x2="0" y2="20" stroke="rgba(56,189,248,0.07)" stroke-width="1" />
				</pattern>
				<linearGradient id="cyanPill" x1="0%" y1="0%" x2="100%" y2="0%">
					<stop offset="0%" stop-color="#0284c7" />
					<stop offset="100%" stop-color="#38bdf8" />
				</linearGradient>
			</defs>
			<rect width="728" height="90" rx="8" fill="url(#bgH)" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="6,4" />
			<rect width="728" height="90" rx="8" fill="url(#gridH)" />
			<rect x="20" y="18" width="138" height="22" rx="4" fill="url(#cyanPill)"/>
			<text x="89" y="33" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="10" fill="#091326" text-anchor="middle" letter-spacing="0.5">📢 ADVERTISE WITH US</text>
			<text x="172" y="34" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="14" fill="#f8fafc" letter-spacing="0.3">உங்கள் வணிக விளம்பரங்களுக்கு தொடர்பு கொள்ளவும்</text>
			<text x="20" y="58" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="500" font-size="11.5" fill="#94a3b8">Reach 1.85M+ Daily Readers across 38 Districts in Tamil Nadu • Digital Showcase Leaderboard</text>
			<text x="20" y="74" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="11.5" fill="#38bdf8">Email: tn24now@gmail.com</text>
			<rect x="560" y="22" width="148" height="46" rx="6" fill="#1e293b" stroke="#38bdf8" stroke-width="1.5"/>
			<text x="634" y="42" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="11.5" fill="#38bdf8" text-anchor="middle">தொடர்புக்கு ↗</text>
			<text x="634" y="57" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="9" fill="#94a3b8" text-anchor="middle">tn24now@gmail.com</text>
		</svg>`))
	case "tn24-sidebar.svg":
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 250 250" width="250" height="250">
			<defs>
				<linearGradient id="bgS" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#091326" />
					<stop offset="100%" stop-color="#0f172a" />
				</linearGradient>
				<pattern id="gridS" width="20" height="20" patternUnits="userSpaceOnUse">
					<line x1="0" y1="0" x2="20" y2="0" stroke="rgba(56,189,248,0.07)" stroke-width="1" />
					<line x1="0" y1="0" x2="0" y2="20" stroke="rgba(56,189,248,0.07)" stroke-width="1" />
				</pattern>
				<linearGradient id="cyanPillS" x1="0%" y1="0%" x2="100%" y2="0%">
					<stop offset="0%" stop-color="#0284c7" />
					<stop offset="100%" stop-color="#38bdf8" />
				</linearGradient>
			</defs>
			<rect width="250" height="250" rx="10" fill="url(#bgS)" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="6,4"/>
			<rect width="250" height="250" rx="10" fill="url(#gridS)" />
			<rect x="18" y="16" width="138" height="22" rx="4" fill="url(#cyanPillS)"/>
			<text x="87" y="31" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="9.5" fill="#091326" text-anchor="middle" letter-spacing="0.5">📢 ADVERTISE WITH US</text>
			<rect x="18" y="48" width="214" height="130" rx="8" fill="#131c31" stroke="rgba(56,189,248,0.35)" stroke-width="1"/>
			<circle cx="125" cy="80" r="16" fill="rgba(56,189,248,0.12)"/>
			<text x="125" y="86" font-family="sans-serif" font-size="16" fill="#38bdf8" text-anchor="middle">📢</text>
			<text x="125" y="112" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="12" fill="#f8fafc" text-anchor="middle">விளம்பரம் செய்ய தொடர்பு கொள்ளவும்</text>
			<text x="125" y="132" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="11" fill="#38bdf8" text-anchor="middle">tn24now@gmail.com</text>
			<text x="125" y="152" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="500" font-size="10" fill="#94a3b8" text-anchor="middle">தமிழ்நாடு முழுவதும் பிராண்ட் விளம்பரம்</text>
			<text x="125" y="168" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="600" font-size="9" fill="#64748b" text-anchor="middle">250 × 250 SIDEBAR SPOT</text>
			<rect x="18" y="190" width="214" height="38" rx="6" fill="#1e293b" stroke="#38bdf8" stroke-width="1.2"/>
			<text x="125" y="214" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="11" fill="#38bdf8" text-anchor="middle">தொடர்புக்கு: tn24now@gmail.com ↗</text>
		</svg>`))
	case "tn24-square.svg":
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200" width="200" height="200">
			<defs>
				<linearGradient id="bgSq" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#091326" />
					<stop offset="100%" stop-color="#0f172a" />
				</linearGradient>
				<pattern id="gridSq" width="16" height="16" patternUnits="userSpaceOnUse">
					<line x1="0" y1="0" x2="16" y2="0" stroke="rgba(56,189,248,0.07)" stroke-width="1" />
					<line x1="0" y1="0" x2="0" y2="16" stroke="rgba(56,189,248,0.07)" stroke-width="1" />
				</pattern>
				<linearGradient id="cyanPillSq" x1="0%" y1="0%" x2="100%" y2="0%">
					<stop offset="0%" stop-color="#0284c7" />
					<stop offset="100%" stop-color="#38bdf8" />
				</linearGradient>
			</defs>
			<rect width="200" height="200" rx="10" fill="url(#bgSq)" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="5,4"/>
			<rect width="200" height="200" rx="10" fill="url(#gridSq)" />
			<rect x="16" y="14" width="130" height="20" rx="4" fill="url(#cyanPillSq)"/>
			<text x="81" y="28" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="8.5" fill="#091326" text-anchor="middle" letter-spacing="0.5">📢 ADVERTISE WITH US</text>
			<circle cx="100" cy="65" r="15" fill="rgba(56,189,248,0.12)"/>
			<text x="100" y="71" font-family="sans-serif" font-size="14" fill="#38bdf8" text-anchor="middle">📢</text>
			<text x="100" y="96" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="11" fill="#f8fafc" text-anchor="middle">விளம்பரம் செய்ய</text>
			<text x="100" y="112" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="10" fill="#38bdf8" text-anchor="middle">tn24now@gmail.com</text>
			<text x="100" y="128" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="500" font-size="8.5" fill="#94a3b8" text-anchor="middle">தொடர்பு கொள்ளவும்</text>
			<rect x="16" y="148" width="168" height="34" rx="5" fill="#1e293b" stroke="#38bdf8" stroke-width="1"/>
			<text x="100" y="170" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="9" fill="#38bdf8" text-anchor="middle">tn24now@gmail.com ↗</text>
		</svg>`))
	case "tn24-infeed.svg":
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 728 90" width="728" height="90">
			<defs>
				<linearGradient id="bgInf" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#091326" />
					<stop offset="100%" stop-color="#0f172a" />
				</linearGradient>
				<pattern id="gridInf" width="20" height="20" patternUnits="userSpaceOnUse">
					<line x1="0" y1="0" x2="20" y2="0" stroke="rgba(168,85,247,0.08)" stroke-width="1" />
					<line x1="0" y1="0" x2="0" y2="20" stroke="rgba(168,85,247,0.08)" stroke-width="1" />
				</pattern>
				<linearGradient id="purplePill" x1="0%" y1="0%" x2="100%" y2="0%">
					<stop offset="0%" stop-color="#7c3aed" />
					<stop offset="100%" stop-color="#a855f7" />
				</linearGradient>
			</defs>
			<rect width="728" height="90" rx="8" fill="url(#bgInf)" stroke="#a855f7" stroke-width="1.5" stroke-dasharray="6,4" />
			<rect width="728" height="90" rx="8" fill="url(#gridInf)" />
			<rect x="20" y="18" width="144" height="22" rx="4" fill="url(#purplePill)"/>
			<text x="92" y="33" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="10" fill="#ffffff" text-anchor="middle" letter-spacing="0.5">📢 SPONSORED ADS</text>
			<text x="176" y="34" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="14" fill="#f8fafc" letter-spacing="0.3">உங்கள் பிராண்ட் விளம்பரங்களுக்கு தொடர்பு கொள்ளவும்</text>
			<text x="20" y="58" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="500" font-size="11.5" fill="#cbd5e1">TN24 In-Feed Native Stream Placement • Highest Engagement Advertising Space</text>
			<text x="20" y="74" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="11.5" fill="#c084fc">Email: tn24now@gmail.com</text>
			<rect x="560" y="22" width="148" height="46" rx="6" fill="#1e1b4b" stroke="#a855f7" stroke-width="1.5"/>
			<text x="634" y="42" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="800" font-size="11.5" fill="#c084fc" text-anchor="middle">தொடர்புக்கு ↗</text>
			<text x="634" y="57" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-weight="700" font-size="9" fill="#cbd5e1" text-anchor="middle">tn24now@gmail.com</text>
		</svg>`))
	default:
		// Universal Fallback Vector Placeholder (handles dummy.svg, missing images, placeholders)
		_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 450" width="100%" height="100%">
			<defs>
				<linearGradient id="dummyBg" x1="0%" y1="0%" x2="100%" y2="100%">
					<stop offset="0%" stop-color="#091326" />
					<stop offset="50%" stop-color="#0f172a" />
					<stop offset="100%" stop-color="#1e293b" />
				</linearGradient>
				<pattern id="dummyGrid" width="30" height="30" patternUnits="userSpaceOnUse">
					<path d="M 30 0 L 0 0 0 30" fill="none" stroke="rgba(56,189,248,0.06)" stroke-width="1"/>
				</pattern>
			</defs>
			<rect width="800" height="450" fill="url(#dummyBg)" />
			<rect width="800" height="450" fill="url(#dummyGrid)" />
			<circle cx="400" cy="200" r="44" fill="rgba(56,189,248,0.12)" stroke="#38bdf8" stroke-width="1.5" stroke-dasharray="4,4"/>
			<text x="400" y="212" font-family="system-ui, sans-serif" font-size="34" text-anchor="middle">🏛️</text>
			<text x="400" y="280" font-family="system-ui, sans-serif" font-weight="800" font-size="22" fill="#f8fafc" text-anchor="middle" letter-spacing="1">TN24 MEDIA ASSET</text>
			<text x="400" y="310" font-family="system-ui, sans-serif" font-weight="500" font-size="14" fill="#94a3b8" text-anchor="middle">Official Tamil Nadu Regional &amp; District Coverage</text>
			<rect x="300" y="340" width="200" height="32" rx="6" fill="#0f172a" stroke="#38bdf8" stroke-width="1"/>
			<text x="400" y="361" font-family="monospace" font-weight="700" font-size="12" fill="#38bdf8" text-anchor="middle">tn24.news • 2026</text>
		</svg>`))
	}
}

func fmtUUID(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	src := u.Bytes
	return fmt.Sprintf("%02x%02x%02x%02x-%02x%02x-%02x%02x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		src[0], src[1], src[2], src[3],
		src[4], src[5],
		src[6], src[7],
		src[8], src[9],
		src[10], src[11], src[12], src[13], src[14], src[15],
	)
}

func getDistrictAliases(district string) ([]string, bool) {
	m := map[string][]string{
		"chennai":         {"சென்னை", "chennai", "தாம்பரம்", "ஆவடி"},
		"coimbatore":      {"கோவை", "கோயம்புத்தூர்", "coimbatore", "பொள்ளாச்சி"},
		"madurai":         {"மதுரை", "madurai", "மேலூர்"},
		"tiruchirappalli": {"திருச்சி", "திருச்சிராப்பள்ளி", "trichy", "tiruchirappalli", "ஸ்ரீரங்கம்"},
		"salem":           {"சேலம்", "salem", "ஆத்தூர்", "மேட்டூர்"},
		"tirunelveli":     {"திருநெல்வேலி", "நெல்லை", "tirunelveli"},
		"erode":           {"ஈரோடு", "erode", "பவானி", "கோபிசெட்டிபாளையம்"},
		"vellore":         {"வேலூர்", "காட்பாடி", "குடியாத்தம்", "vellore"},
		"thanjavur":       {"தஞ்சாவூர்", "தஞ்சை", "thanjavur", "கும்பகோணம்"},
		"kanyakumari":     {"கன்னியாகுமரி", "நாகர்கோவில்", "kanyakumari"},
		"ranipet":         {"ராணிப்பேட்டை", "ஆற்காடு", "ranipet"},
		"dindigul":        {"திண்டுக்கல்", "பழனி", "கொடைக்கானல்", "dindigul"},
		"tiruppur":        {"திருப்பூர்", "tiruppur", "அவிநாசி"},
		"kanchipuram":     {"காஞ்சிபுரம்", "காஞ்சி", "kanchipuram"},
		"chengalpattu":    {"செங்கல்பட்டு", "மகாபலிபுரம்", "chengalpattu"},
		"tiruvallur":      {"திருவள்ளூர்", "tiruvallur"},
		"cuddalore":       {"கடலூர்", "சிதம்பரம்", "neyveli", "cuddalore"},
		"dharmapuri":      {"தருமபுரி", "dharmapuri"},
		"krishnagiri":     {"கிருஷ்ணகிரி", "ஓசூர்", "hosur", "krishnagiri"},
		"theni":           {"தேனி", "theni"},
		"thoothukudi":     {"தூத்துக்குடி", "thoothukudi", "tuticorin", "கோவில்பட்டி"},
		"sivaganga":       {"சிவகங்கை", "காரைக்குடி", "sivaganga"},
		"ramanathapuram":  {"ராமநாதபுரம்", "ராமேஸ்வரம்", "ramanathapuram"},
		"virudhunagar":    {"விருதுநகர்", "சிவகாசி", "virudhunagar"},
		"nilgiris":        {"நீலகிரி", "ஊட்டி", "ooty", "nilgiris"},
		"namakkal":        {"நாமக்கல்", "namakkal"},
		"tiruvannamalai":  {"திருவண்ணாமலை", "tiruvannamalai"},
		"tiruvarur":       {"திருவாரூர்", "tiruvarur"},
		"nagapattinam":    {"நாகப்பட்டினம்", "நாகை", "nagapattinam"},
		"pudukkottai":     {"புதுக்கோட்டை", "pudukkottai"},
		"karur":           {"கரூர்", "karur"},
		"ariyalur":        {"அரியலூர்", "ariyalur"},
		"perambalur":      {"பெரம்பலூர்", "perambalur"},
		"viluppuram":      {"விழுப்புரம்", "viluppuram"},
		"kallakurichi":    {"கள்ளக்குறிச்சி", "kallakurichi"},
		"tenkasi":         {"தென்காசி", "குற்றாலம்", "tenkasi"},
		"tirupattur":      {"திருப்பத்தூர்", "ஆம்பூர்", "வாணியம்பாடி", "tirupattur"},
		"mayiladuthurai":  {"மயிலாடுதுறை", "mayiladuthurai"},
	}
	aliases, ok := m[strings.ToLower(strings.TrimSpace(district))]
	return aliases, ok
}

func sanitizeEditorialDescription(desc, title, district string) string {
	clean := strings.TrimSpace(desc)
	if clean == "" || strings.HasPrefix(clean, "Report from ") || strings.Contains(clean, "Full coverage: http") {
		if strings.ContainsAny(title, "அஆஇஈஉஊஎஏஐஒஓஔகஙசஞடணதநபமயரலவழளறன") {
			dist := district
			if dist == "" {
				dist = "தமிழ்நாடு"
			}
			return fmt.Sprintf("%s - %s மற்றும் தமிழ்நாடு வட்டார முக்கிய நிகழ்வுகள் குறித்த விரிவான கள நிலவரம் மற்றும் நேரடி செய்தி தொகுப்பு.", title, dist)
		}
		dist := district
		if dist == "" {
			dist = "Tamil Nadu"
		}
		return fmt.Sprintf("%s. Comprehensive on-ground news coverage and latest regional updates from %s.", title, dist)
	}
	return clean
}

// HandleAdsTxt serves /ads.txt — required by Google AdSense to authorize
// Google as a DIRECT seller of ads on this domain.
// Without this file AdSense dashboard shows "Ads.txt: Not found" and
// refuses to serve ads.
func (h *PortalHandler) HandleAdsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	// Format: <ad network domain>, <publisher ID>, <relationship>, <certification authority ID>
	_, _ = w.Write([]byte("google.com, pub-1894301748406603, DIRECT, f08c47fec0942fa0\n"))
}

func (h *PortalHandler) HandleRobotsTxt(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")

	scheme := "https"
	host := r.Host
	if host == "" || host == "example.com" {
		host = "www.tn24.in"
	}

	robotsContent := fmt.Sprintf(`User-agent: *
Allow: /
Allow: /api/portal/feed
Allow: /privacy
Allow: /terms
Allow: /about
Allow: /contact
Allow: /editorial
Allow: /rss.xml
Allow: /feed.xml
Allow: /sitemap-video.xml
Disallow: /admin
Disallow: /admin/*
Disallow: /api/scraper/*
Disallow: /api/auth/*

User-agent: Googlebot-News
Allow: /
Allow: /sitemap-news.xml
Allow: /rss.xml

User-agent: Googlebot-Video
Allow: /
Allow: /sitemap-video.xml

Sitemap: %s://%s/sitemap-index.xml
Sitemap: %s://%s/sitemap.xml
Sitemap: %s://%s/sitemap-news.xml
Sitemap: %s://%s/sitemap-video.xml
`, scheme, host, scheme, host, scheme, host, scheme, host)
	_, _ = w.Write([]byte(robotsContent))
}

// HandleSitemapIndexXML serves the XML sitemap index per sitemaps.org protocol.
// It bundles /sitemap.xml (all articles/districts/categories), /sitemap-news.xml (Google News 48h),
// and /sitemap-video.xml (Video content) into a unified master index for search engine crawlers.
func (h *PortalHandler) HandleSitemapIndexXML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	scheme := "https"
	host := r.Host
	if host == "" || host == "example.com" {
		host = "www.tn24.in"
	}
	base := fmt.Sprintf("%s://%s", scheme, host)

	lastmod := time.Now().UTC().Format(time.RFC3339)
	if h.conn != nil {
		var maxPub time.Time
		if err := h.conn.QueryRow(r.Context(), "SELECT MAX(COALESCE(published_at, created_at)) FROM content WHERE status = 'PUBLISHED'").Scan(&maxPub); err == nil && !maxPub.IsZero() {
			lastmod = maxPub.Format(time.RFC3339)
		}
	}

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	sb.WriteString(fmt.Sprintf("  <sitemap>\n    <loc>%s/sitemap.xml</loc>\n    <lastmod>%s</lastmod>\n  </sitemap>\n", base, lastmod))
	sb.WriteString(fmt.Sprintf("  <sitemap>\n    <loc>%s/sitemap-news.xml</loc>\n    <lastmod>%s</lastmod>\n  </sitemap>\n", base, lastmod))
	sb.WriteString(fmt.Sprintf("  <sitemap>\n    <loc>%s/sitemap-video.xml</loc>\n    <lastmod>%s</lastmod>\n  </sitemap>\n", base, lastmod))
	sb.WriteString(`</sitemapindex>`)

	_, _ = w.Write([]byte(sb.String()))
}

func (h *PortalHandler) HandleSitemapXML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	scheme := "https"
	host := r.Host
	if host == "" || host == "example.com" {
		host = "www.tn24.in"
	}
	base := fmt.Sprintf("%s://%s", scheme, host)
	staticLastmod := "2026-09-08"

	// Fetch genuine lastmod for homepage (newest published article date)
	homeLastmod := staticLastmod
	if h.conn != nil {
		var maxPub time.Time
		if err := h.conn.QueryRow(r.Context(), "SELECT MAX(COALESCE(published_at, created_at)) FROM content WHERE status = 'PUBLISHED'").Scan(&maxPub); err == nil && !maxPub.IsZero() {
			homeLastmod = maxPub.Format("2006-01-02")
		}
	}

	// Fetch genuine lastmod timestamps per category
	catLastmods := make(map[string]string)
	if h.conn != nil {
		cRows, err := h.conn.Query(r.Context(), `
			SELECT LOWER(cat.name), MAX(COALESCE(c.published_at, c.created_at))
			FROM content c
			JOIN categories cat ON c.category_id = cat.id
			WHERE c.status = 'PUBLISHED'
			GROUP BY LOWER(cat.name)
		`)
		if err == nil {
			defer cRows.Close()
			for cRows.Next() {
				var cName string
				var cMax time.Time
				if err := cRows.Scan(&cName, &cMax); err == nil && !cMax.IsZero() {
					catLastmods[cName] = cMax.Format("2006-01-02")
				}
			}
		}
	}

	// Fetch genuine lastmod timestamps per district
	distLastmods := make(map[string]string)
	if h.conn != nil {
		dRows, err := h.conn.Query(r.Context(), `
			SELECT LOWER(d.name), MAX(COALESCE(c.published_at, c.created_at))
			FROM content c
			JOIN districts d ON c.district_id = d.id
			WHERE c.status = 'PUBLISHED'
			GROUP BY LOWER(d.name)
		`)
		if err == nil {
			defer dRows.Close()
			for dRows.Next() {
				var dName string
				var dMax time.Time
				if err := dRows.Scan(&dName, &dMax); err == nil && !dMax.IsZero() {
					distLastmods[dName] = dMax.Format("2006-01-02")
				}
			}
		}
	}

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")

	// Core Static Pages — use genuine fixed publication/launch dates, not today's date
	sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s/</loc>
        <lastmod>%s</lastmod>
        <changefreq>always</changefreq>
        <priority>1.0</priority>
    </url>
    <url>
        <loc>%s/about</loc>
        <lastmod>%s</lastmod>
        <changefreq>monthly</changefreq>
        <priority>0.7</priority>
    </url>
    <url>
        <loc>%s/privacy</loc>
        <lastmod>%s</lastmod>
        <changefreq>monthly</changefreq>
        <priority>0.6</priority>
    </url>
    <url>
        <loc>%s/terms</loc>
        <lastmod>%s</lastmod>
        <changefreq>monthly</changefreq>
        <priority>0.6</priority>
    </url>
    <url>
        <loc>%s/contact</loc>
        <lastmod>%s</lastmod>
        <changefreq>monthly</changefreq>
        <priority>0.6</priority>
    </url>
    <url>
        <loc>%s/editorial</loc>
        <lastmod>%s</lastmod>
        <changefreq>monthly</changefreq>
        <priority>0.6</priority>
    </url>
`, base, homeLastmod, base, staticLastmod, base, staticLastmod, base, staticLastmod, base, staticLastmod, base, staticLastmod))

	// Categories — lastmod reflects actual latest content update for that category
	cats := []string{"news", "politics", "sports", "business", "entertainment", "technical", "crime", "civic"}
	for _, c := range cats {
		cMod := staticLastmod
		if lm, exists := catLastmods[strings.ToLower(c)]; exists {
			cMod = lm
		}
		sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s/category/%s</loc>
        <lastmod>%s</lastmod>
        <changefreq>hourly</changefreq>
        <priority>0.8</priority>
    </url>
`, base, c, cMod))
	}

	// All 38 Official Districts of Tamil Nadu — lastmod reflects actual latest content update for that district
	allDistricts := []string{
		"ariyalur", "chengalpattu", "chennai", "coimbatore", "cuddalore",
		"dharmapuri", "dindigul", "erode", "kallakurichi", "kanchipuram",
		"kanyakumari", "karur", "krishnagiri", "madurai", "mayiladuthurai",
		"nagapattinam", "namakkal", "nilgiris", "perambalur", "pudukkottai",
		"ramanathapuram", "ranipet", "salem", "sivagangai", "tenkasi",
		"thanjavur", "theni", "thoothukudi", "tiruchirappalli", "tirunelveli",
		"tirupathur", "tiruppur", "tiruvallur", "tiruvannamalai", "tiruvarur",
		"vellore", "villupuram", "virudhunagar",
	}
	for _, d := range allDistricts {
		dMod := staticLastmod
		if lm, exists := distLastmods[strings.ToLower(d)]; exists {
			dMod = lm
		}
		sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s/district/%s</loc>
        <lastmod>%s</lastmod>
        <changefreq>hourly</changefreq>
        <priority>0.8</priority>
    </url>
`, base, d, dMod))
	}

	// Dynamic Published Articles (Top 1000 unique, non-thin articles)
	if h.conn != nil {
		rows, err := h.conn.Query(r.Context(), `
			SELECT c.id::text, COALESCE(c.slug, ''), COALESCE(c.published_at, c.created_at), c.title, COALESCE(c.source_url, '')
			FROM content c
			LEFT JOIN stories s ON c.id = s.content_id
			WHERE c.status = 'PUBLISHED'
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 1200
		`)
		if err == nil {
			defer rows.Close()
			seenSlugs := make(map[string]bool)
			seenTitles := make(map[string]bool)
			seenSources := make(map[string]bool)
			emitted := 0
			for rows.Next() {
				var aID, aSlug, aTitle, aSource string
				var aMod time.Time
				if err := rows.Scan(&aID, &aSlug, &aMod, &aTitle, &aSource); err == nil {
					normT := scraper.NormalizeTitle(aTitle)
					if len([]rune(normT)) >= 8 {
						if seenTitles[normT] {
							continue
						}
						seenTitles[normT] = true
					}
					canonSrc := scraper.CanonicalizeURL(aSource)
					if canonSrc != "" && canonSrc != "http://" && canonSrc != "https://" {
						if seenSources[canonSrc] {
							continue
						}
						seenSources[canonSrc] = true
					}
					if aSlug == "" && aTitle != "" {
						aSlug = scraper.GenerateArticleSlug(aTitle, aID)
					}
					loc := articleURL(base, aSlug, aID)
					if seenSlugs[loc] {
						continue
					}
					seenSlugs[loc] = true
					sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s</loc>
        <lastmod>%s</lastmod>
        <changefreq>daily</changefreq>
        <priority>0.75</priority>
    </url>
`, loc, aMod.Format("2006-01-02")))
					emitted++
					if emitted >= 1000 {
						break
					}
				}
			}
		}
	}

	sb.WriteString("</urlset>\n")
	_, _ = w.Write([]byte(sb.String()))
}

// HandleNewsSitemapXML serves Google News specific sitemap (/sitemap-news.xml)
// with unique, non-thin articles from the last 48 hours per Google News sitemap specifications.
func (h *PortalHandler) HandleNewsSitemapXML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=1800")

	scheme := "https"
	host := r.Host
	if host == "" || host == "example.com" {
		host = "www.tn24.in"
	}
	base := fmt.Sprintf("%s://%s", scheme, host)

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"
        xmlns:news="http://www.google.com/schemas/sitemap-news/0.9">` + "\n")

	if h.conn != nil {
		rows, err := h.conn.Query(r.Context(), `
			SELECT c.id::text, c.title, COALESCE(c.language, 'ta'), COALESCE(c.published_at, c.created_at), COALESCE(c.slug, '')
			FROM content c
			LEFT JOIN stories s ON c.id = s.content_id
			WHERE c.status = 'PUBLISHED'
			  AND COALESCE(c.published_at, c.created_at) >= NOW() - INTERVAL '48 hours'
			  AND LENGTH(COALESCE(s.body, c.description, '')) >= 120
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 300
		`)
		if err == nil {
			defer rows.Close()
			seenTitles := make(map[string]bool)
			seenLocs := make(map[string]bool)
			emitted := 0
			for rows.Next() {
				var aID, aTitle, aLang, aSlug string
				var aPub time.Time
				if err := rows.Scan(&aID, &aTitle, &aLang, &aPub, &aSlug); err == nil {
					normT := scraper.NormalizeTitle(aTitle)
					if len([]rune(normT)) >= 8 {
						if seenTitles[normT] {
							continue
						}
						seenTitles[normT] = true
					}
					loc := articleURL(base, aSlug, aID)
					if seenLocs[loc] {
						continue
					}
					seenLocs[loc] = true
					cleanTitle := html.EscapeString(cleanHeadlineForSEO(aTitle))
					if aLang == "" {
						aLang = "ta"
					}
					sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s</loc>
        <news:news>
            <news:publication>
                <news:name>TN24 — Tamil Nadu News</news:name>
                <news:language>%s</news:language>
            </news:publication>
            <news:publication_date>%s</news:publication_date>
            <news:title>%s</news:title>
        </news:news>
    </url>
`, loc, aLang, aPub.Format(time.RFC3339), cleanTitle))
					emitted++
					if emitted >= 250 {
						break
					}
				}
			}
		}
	}

	sb.WriteString("</urlset>\n")
	_, _ = w.Write([]byte(sb.String()))
}

// HandleVideoSitemapXML serves Google Video Sitemap compliant XML for video indexing
func (h *PortalHandler) HandleVideoSitemapXML(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")

	scheme := "https"
	host := "www.tn24.in"
	if r != nil && r.Host != "" {
		host = r.Host
	}
	base := fmt.Sprintf("%s://%s", scheme, host)

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:video="http://www.google.com/schemas/sitemap-video/1.1">` + "\n")

	videoCount := 0

	if h.conn != nil {
		rows, err := h.conn.Query(r.Context(), `
			SELECT c.id::text, c.title, COALESCE(s.body, c.description, ''),
			       COALESCE(vl.thumbnail_url, s.single_photo_url, (p.photo_urls)[1], ''),
			       COALESCE(vl.platform, ''), COALESCE(vl.external_video_id, ''),
			       COALESCE(vl.canonical_url, c.source_url, ''), COALESCE(vl.duration_seconds, 0),
			       COALESCE(c.published_at, c.created_at),
			       COALESCE(c.slug, ''), COALESCE(d.name, 'Tamil Nadu')
			FROM content c
			LEFT JOIN video_links vl ON c.id = vl.content_id
			LEFT JOIN stories s ON c.id = s.content_id
			LEFT JOIN photos p ON c.id = p.content_id
			LEFT JOIN districts d ON c.district_id = d.id
			WHERE c.status = 'PUBLISHED'
			  AND (
			      (vl.external_video_id IS NOT NULL AND vl.external_video_id != '')
			      OR (vl.canonical_url IS NOT NULL AND vl.canonical_url != '')
			      OR c.content_type = 'VIDEO_LINK'
			      OR c.source_url LIKE '%youtube%'
			      OR c.source_url LIKE '%youtu.be%'
			      OR (c.source_url LIKE '%bbc.com%' AND (c.source_url LIKE '%/av-embeds/%' OR c.source_url LIKE '%/video%'))
			  )
			ORDER BY COALESCE(c.published_at, c.created_at) DESC
			LIMIT 250
		`)
		if err == nil {
			defer rows.Close()
			seenVideos := make(map[string]bool)
			for rows.Next() {
				var aID, aTitle, aDesc, aThumb, aPlatform, aVidID, aVidURL, aSlug, aDist string
				var aDuration int
				var aPub time.Time
				if err := rows.Scan(&aID, &aTitle, &aDesc, &aThumb, &aPlatform, &aVidID, &aVidURL, &aDuration, &aPub, &aSlug, &aDist); err == nil {
					if aVidID == "" && aVidURL != "" {
						aVidID = scraper.ExtractYouTubeID(aVidURL)
					}
					if aPlatform == "" {
						if strings.Contains(aVidURL, "bbc.com") {
							aPlatform = "bbc"
						} else {
							aPlatform = "youtube"
						}
					}

					var playerLoc string
					if aPlatform == "youtube" || strings.Contains(aVidURL, "youtube.com") || strings.Contains(aVidURL, "youtu.be") || (aVidID != "" && !strings.HasPrefix(aVidID, "vid_") && !strings.HasPrefix(aVidID, "bbc_")) {
						if aVidID != "" {
							playerLoc = fmt.Sprintf("https://www.youtube.com/embed/%s", aVidID)
						} else {
							playerLoc = aVidURL
						}
					} else if aPlatform == "bbc" || strings.Contains(aVidURL, "bbc.com") {
						playerLoc = aVidURL
					} else if aVidURL != "" {
						playerLoc = aVidURL
					}

					if playerLoc == "" || seenVideos[playerLoc] {
						continue
					}
					seenVideos[playerLoc] = true

					cleanTitleRaw := cleanHeadlineForSEO(aTitle)
					cleanTitle := html.EscapeString(cleanTitleRaw)
					cleanDescRaw := sanitizeEditorialDescription(scraper.CleanHTML(aDesc), cleanTitleRaw, aDist)
					cleanDesc := html.EscapeString(truncateCleanBoundary(cleanDescRaw, 190))
					if cleanDesc == "" {
						cleanDesc = cleanTitle
					}

					if strings.TrimSpace(aThumb) == "" {
						if aVidID != "" && (aPlatform == "youtube" || (!strings.HasPrefix(aVidID, "vid_") && !strings.HasPrefix(aVidID, "bbc_"))) {
							aThumb = fmt.Sprintf("https://img.youtube.com/vi/%s/hqdefault.jpg", aVidID)
						} else {
							continue // P2.13: Require genuine video thumbnail
						}
					}
					if strings.HasPrefix(aThumb, "/") {
						aThumb = base + aThumb
					}
					aThumb = html.EscapeString(aThumb)

					sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s</loc>
        <video:video>
            <video:thumbnail_loc>%s</video:thumbnail_loc>
            <video:title>%s</video:title>
            <video:description>%s</video:description>
            <video:player_loc allow_embed="yes">%s</video:player_loc>
            <video:publication_date>%s</video:publication_date>
            <video:family_friendly>yes</video:family_friendly>
`, articleURL(base, aSlug, aID), aThumb, cleanTitle, cleanDesc, html.EscapeString(playerLoc), aPub.Format(time.RFC3339)))
					if aDuration > 0 {
						sb.WriteString(fmt.Sprintf(`            <video:duration>%d</video:duration>
`, aDuration))
					}
					sb.WriteString(`        </video:video>
    </url>
`)
					videoCount++
				}
			}
		}
	}

	// Google strictly requires at least one <url> tag inside <urlset>.
	// If no published videos yet exist in the DB, provide a valid baseline video entry
	// for TN24's live video stream to avoid Search Console "Missing XML tag: url" error.
	if videoCount == 0 {
		nowStr := time.Now().Format("2006-01-02T15:04:05Z07:00")
		sb.WriteString(fmt.Sprintf(`    <url>
        <loc>%s/?viral=true</loc>
        <video:video>
            <video:thumbnail_loc>%s/assets/brand/tn24-profile.jpg</video:thumbnail_loc>
            <video:title>TN24 Tamil Nadu Live News &amp; Trending Videos | தமிழ்நாடு நேரலை வீடியோ</video:title>
            <video:description>TN24 24x7 live Tamil Nadu breaking news, trending video coverage, politics, and civic updates.</video:description>
            <video:player_loc allow_embed="yes">https://www.youtube.com/embed/live_stream?channel=UCnrf2x9o_qXlSfZg1sK4Nqg</video:player_loc>
            <video:publication_date>%s</video:publication_date>
            <video:family_friendly>yes</video:family_friendly>
        </video:video>
    </url>
`, base, base, nowStr))
	}

	sb.WriteString("</urlset>\n")
	_, _ = w.Write([]byte(sb.String()))
}

// HandlePrivacyPolicy serves the Privacy Policy page — required for Google AdSense approval.
func (h *PortalHandler) HandlePrivacyPolicy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(renderStaticPageWithCanonical(
		"Privacy Policy | TN24 — Tamil Nadu News",
		"தனியுரிமைக் கொள்கை — Privacy Policy",
		"TN24 Privacy Policy — How we collect, use, and protect your data as a reader of Tamil Nadu's leading digital news platform.",
		`
<h2>Privacy Policy</h2>
<p><strong>Effective Date:</strong> September 2026</p>
<p>TN24 (<strong>www.tn24.in</strong>) is committed to protecting your privacy. This Privacy Policy explains how we collect, use, and safeguard your information when you visit our website. By using TN24, you agree to the practices described in this policy.</p>

<h3>1. Information We Collect</h3>
<ul>
  <li><strong>Log Data:</strong> Browser type, IP address, operating system, referring URLs, and pages visited — collected automatically via server logs for security and diagnostics.</li>
  <li><strong>Session Cookies:</strong> Essential short-lived cookies required to maintain your browsing session on the portal.</li>
  <li><strong>Analytics Cookies:</strong> We use analytics tools to understand aggregate site traffic, popular content categories, and reader behaviour. All analytics data is anonymised before processing.</li>
  <li><strong>Advertising Cookies:</strong> Google AdSense uses cookies to serve relevant advertisements based on prior visits to our site and other websites. You may opt out of personalised advertising at any time by visiting <a href="https://www.google.com/settings/ads" target="_blank" rel="noopener">Google Ads Settings</a> or <a href="https://optout.aboutads.info" target="_blank" rel="noopener">aboutads.info</a>.</li>
</ul>

<h3>2. How We Use Your Information</h3>
<ul>
  <li>To operate and maintain the TN24 Tamil news portal and deliver breaking news across all 38 Tamil Nadu districts.</li>
  <li>To analyse site traffic patterns and improve reader experience, page performance, and content relevance.</li>
  <li>To display advertisements that financially support our free, independent news publishing operations.</li>
  <li>To investigate and respond to content grievances as required under IT Rules 2021.</li>
</ul>

<h3>3. Third-Party Services</h3>
<p>TN24 works with the following trusted third-party providers. Each has its own privacy policy and data practices:</p>
<ul>
  <li><strong>Google AdSense:</strong> Advertising network — <a href="https://policies.google.com/privacy" target="_blank" rel="noopener">Google Privacy Policy</a></li>
  <li><strong>Google Analytics:</strong> Audience measurement and anonymised reporting.</li>
  <li><strong>YouTube / Google:</strong> Embedded video content served from YouTube's platform.</li>
  <li><strong>Cloudflare:</strong> CDN and security layer for fast, secure content delivery.</li>
</ul>

<h3>4. Data Retention</h3>
<p>News articles, editorial content, and associated metadata published on TN24 are retained indefinitely as part of our permanent public news archive. We believe in maintaining a complete and accessible record of local Tamil Nadu news for readers, researchers, and the public. Log data is retained for up to 90 days for security purposes, after which it is purged.</p>

<h3>5. Cookies — Your Choices</h3>
<p>You can control and delete cookies through your browser settings at any time. Disabling cookies may affect certain features of the TN24 portal. For more information on managing cookies, visit <a href="https://www.allaboutcookies.org" target="_blank" rel="noopener">allaboutcookies.org</a>.</p>

<h3>6. Children's Privacy</h3>
<p>TN24 is a general-audience news portal and is not directed to children under the age of 13. We do not knowingly collect personal data from children. If you believe a child has provided us with personal information, please contact us at the email below and we will promptly delete it.</p>

<h3>7. Your Rights</h3>
<p>Under applicable Indian data protection law, you have the right to access, correct, or request deletion of your personal data. To exercise these rights, please contact us at <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a>. We will respond within 15 business days.</p>

<h3>8. Grievance Officer</h3>
<p>In accordance with the Information Technology (Intermediary Guidelines and Digital Media Ethics Code) Rules, 2021, our designated Grievance Officer can be reached at:</p>
<p><strong>Grievance Officer:</strong> Editorial Desk, TN24 Media<br>
Email: <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a><br>
Response time: Within 24 hours of receipt. Resolution within 15 days.<br>
Region: Tamil Nadu, India</p>

<h3>9. Changes to This Policy</h3>
<p>We may update this Privacy Policy from time to time to reflect changes in law, technology, or our editorial practices. The effective date at the top of this page will always reflect the most recent revision. We encourage you to review this policy periodically.</p>

<h3>10. Contact Us</h3>
<p>If you have any questions, concerns, or requests regarding this Privacy Policy, please reach out to us at <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a>. We are committed to addressing your concerns promptly and transparently.</p>
`, "https://www.tn24.in/privacy")))
}

// HandleTermsOfService serves the Terms of Service page — required by Google Publisher Center and Reader Revenue Manager.
func (h *PortalHandler) HandleTermsOfService(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(renderStaticPageWithCanonical("Terms of Service | TN24 — Tamil Nadu News", "பயன்பாட்டு விதிகள் — Terms of Service",
		"TN24 Terms of Service — the rules and conditions for using Tamil Nadu's leading digital news platform, including content usage, user submissions, advertising, and grievance redressal.",
		`
<h2>Terms of Service</h2>
<p><strong>Effective Date:</strong> September 2026</p>
<p>Welcome to <strong>TN24</strong> (<strong>www.tn24.in</strong>). By accessing or using our news portal, newsletter, or related digital services, you agree to comply with and be bound by these Terms of Service.</p>

<h3>1. Use of Content</h3>
<p>All editorial articles, text, images, videos, audio, and branding assets on TN24 are the property of TN24 News Media Network or its verified content licensors and are protected by applicable copyright laws. Content is provided solely for personal, non-commercial informational reading.</p>

<h3>2. User Submissions &amp; Conduct</h3>
<ul>
  <li>Readers and contributors agree not to submit defamatory, unlawful, harassing, infringing, or objectionable content.</li>
  <li>TN24 reserves the right to review, edit, or remove any user-submitted news tip, comment, or contribution that violates community standards.</li>
</ul>

<h3>3. Reader Revenue, Subscriptions &amp; Newsletter</h3>
<ul>
  <li>TN24 offers optional newsletter subscriptions and reader revenue contributions powered by Google Reader Revenue Manager.</li>
  <li>Subscribers agree to receive editorial newsletters, breaking news digests, and occasional service updates. You may opt out at any time using the unsubscribe link provided in every newsletter email.</li>
  <li>Reader contributions directly support independent local reporting across all 38 districts of Tamil Nadu.</li>
</ul>

<h3>4. Third-Party Links &amp; Advertising</h3>
<p>TN24 may display advertisements through Google AdSense and provide external links for source attribution. We do not endorse and are not responsible for the content, privacy policies, or practices of third-party websites.</p>

<h3>5. Disclaimer &amp; Limitation of Liability</h3>
<p>All news reports and financial indicators (such as gold, silver, and currency rates) are published in good faith for general informational purposes. TN24 makes no warranties regarding the complete accuracy of third-party market data and shall not be liable for decisions made based on published information.</p>

<h3>6. Grievance Redressal Mechanism</h3>
<p>In compliance with the Information Technology (Intermediary Guidelines and Digital Media Ethics Code) Rules, 2021:</p>
<p><strong>Grievance Officer:</strong> Editorial Desk, TN24 Media<br>
Email: <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a><br>
Tamil Nadu, India</p>

<h3>7. Governing Law</h3>
<p>These Terms are governed by and construed in accordance with the laws of India, under the exclusive jurisdiction of the competent courts in Chennai, Tamil Nadu.</p>

<h3>8. Contact Us</h3>
<p>If you have any questions about these Terms of Service, please contact us at <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a>.</p>
`, "https://www.tn24.in/terms")))
}

// HandleAboutUs serves the About Us page — required for Google AdSense approval.
func (h *PortalHandler) HandleAboutUs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(renderStaticPageWithCanonical(
		"About Us | TN24 — Tamil Nadu News | தமிழ் செய்திகள்",
		"எங்களைப் பற்றி — About TN24",
		"Learn about TN24 — Tamil Nadu's independent 24/7 digital news platform covering breaking news, politics, civic affairs, and cultural events across all 38 districts in Tamil and English.",
		`
<h2>About TN24 — Tamil Nadu's Digital Newsroom</h2>

<p><strong>TN24</strong> (www.tn24.in) is Tamil Nadu's independent, round-the-clock digital news platform. Launched with a singular purpose — to bring fast, accurate, and community-grounded journalism to every corner of Tamil Nadu — TN24 covers breaking news, politics, civic affairs, entertainment, sports, and cultural events across all 38 districts of the state, in both Tamil and English.</p>

<p>In a media landscape often dominated by metropolitan voices, TN24 was built to amplify local stories: the civic grievance in Dindigul that deserves national attention, the festival in Tirunelveli that captures Tamil culture, the policy announcement in Madurai that affects hundreds of thousands of residents. Every story matters. Every district has a voice on TN24.</p>

<h3>நமது நோக்கம் — Our Mission</h3>
<p>Our mission is to deliver unbiased, verified, and timely news in Tamil and English — empowering Tamil Nadu citizens with the information they need to participate meaningfully in civic, cultural, and democratic life. We are committed to independent journalism that serves the public interest, free from political pressure or commercial compromise in our editorial decisions.</p>

<h3>What We Cover</h3>
<ul>
  <li><strong>Breaking News &amp; Live Updates:</strong> Real-time coverage of major events as they unfold across Tamil Nadu — from government announcements to natural events, accidents, and social developments.</li>
  <li><strong>Politics &amp; Governance:</strong> Comprehensive coverage of state politics, election updates, legislative developments, and government policy — with source attribution and editorial fact-checking on every major claim.</li>
  <li><strong>District-Level Hyper-Local News:</strong> Dedicated feeds for all 38 Tamil Nadu districts including Chennai, Madurai, Coimbatore, Trichy, Salem, Tirunelveli, Erode, Vellore, Thanjavur, Kanyakumari, and more — ensuring local news doesn't get buried under statewide headlines.</li>
  <li><strong>Sports:</strong> Tamil Nadu cricket, IPL, CSK fan coverage, football, kabaddi, local tournaments, and athlete spotlights.</li>
  <li><strong>Entertainment &amp; Cinema:</strong> Kollywood film releases, star interviews, box office updates, music launches, and cultural events.</li>
  <li><strong>Civic Affairs &amp; Public Service:</strong> Government job notifications (TNPSC), exam results, public utility announcements, and welfare scheme updates that directly impact everyday lives.</li>
  <li><strong>Business &amp; Economy:</strong> Daily gold and silver rates for major Tamil Nadu cities, market updates, MSME news, and economic policy coverage.</li>
  <li><strong>Weather &amp; Environment:</strong> Real-time weather alerts, monsoon tracking, cyclone warnings, and environmental news specific to Tamil Nadu.</li>
</ul>

<h3>எங்கள் ஆசிரியக் குழு — Editorial Standards</h3>
<p>TN24 operates under a strict editorial code. Every article published on our platform goes through a structured review process: factual claims are sourced and attributed, sensitive topics are handled with care for community impact, and corrections are issued transparently when errors are identified. We follow the editorial principles outlined in our <a href="/editorial">Editorial &amp; Corrections Policy</a>.</p>

<p>Our editorial team is made up of experienced journalists, digital reporters, and community contributors from across Tamil Nadu. We believe journalism is a public service, and every story we publish reflects that responsibility. Reader feedback, tips, and corrections are welcomed — they make our reporting stronger.</p>

<h3>Community Reporting</h3>
<p>TN24 invites verified community contributors to submit news tips, photo reports, and local event coverage. All community submissions go through editorial moderation before publication, ensuring accuracy and adherence to our content standards. Verified contributors earn trust scores and recognition within our platform.</p>

<h3>Legal Compliance</h3>
<p>TN24 operates in full compliance with the Information Technology (Intermediary Guidelines and Digital Media Ethics Code) Rules, 2021. We have a designated Grievance Officer, respond to content complaints within 24 hours, and resolve grievances within 15 days as mandated by law. Our content moderation systems actively screen for defamatory, communally sensitive, and unlawful content before publication.</p>

<h3>தொடர்பு கொள்ள — Connect With Us</h3>
<p>Email: <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a><br>
Website: <a href="https://www.tn24.in">www.tn24.in</a><br>
Operating Region: Tamil Nadu, India<br>
Newsroom Language: Tamil (தமிழ்) and English</p>

<p>For editorial queries, corrections, content partnerships, or advertising, please use our <a href="/contact">Contact page</a>.</p>
`, "https://www.tn24.in/about")))
}

// HandleContactUs serves the Contact page — required for Google AdSense approval.
func (h *PortalHandler) HandleContactUs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(renderStaticPageWithCanonical(
		"Contact Us | TN24 — Tamil Nadu News | தமிழ் செய்திகள்",
		"தொடர்பு கொள்ளுங்கள் — Contact TN24",
		"Contact TN24 newsroom for news tips, editorial corrections, content grievances, advertising inquiries, and partnership opportunities. We respond within 24 hours.",
		`
<h2>தொடர்பு கொள்ளுங்கள் — Get in Touch</h2>
<p>TN24 is Tamil Nadu's independent 24/7 digital newsroom. We welcome reader feedback, news tips, corrections, and partnership inquiries. Our team is committed to responding promptly and transparently.</p>

<h3>📰 Newsroom &amp; Editorial (செய்தி அறை)</h3>
<p>Have a news tip, local story lead, or correction request? Our editorial desk reviews every submission.</p>
<p>Email: <a href="mailto:tn24now@gmail.com"><strong>tn24now@gmail.com</strong></a><br>
Response time: Within 24 hours on working days.</p>
<p>For factual corrections, please include the article title, the specific claim you believe is incorrect, and the source of the accurate information. See our <a href="/editorial">Editorial &amp; Corrections Policy</a> for full details.</p>

<h3>⚠️ Content Grievance / IT Rules 2021 (புகார் அளிக்க)</h3>
<p>In accordance with the <strong>Information Technology (Intermediary Guidelines and Digital Media Ethics Code) Rules, 2021</strong>, you may submit a formal content grievance via our <a href="/">portal grievance form</a> or by writing directly to our Grievance Officer:</p>
<p><strong>Grievance Officer:</strong> TN24 Editorial Desk<br>
Email: <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a><br>
Acknowledgement: Within <strong>24 hours</strong> of receipt.<br>
Resolution: Within <strong>15 days</strong> as mandated by law.</p>

<h3>📢 Advertising &amp; Brand Partnerships (விளம்பர தொடர்புக்கு)</h3>
<p>TN24 reaches engaged Tamil-language readers across all 38 districts of Tamil Nadu. We offer a range of digital advertising formats including banner placements, sponsored content, and district-targeted campaigns.</p>
<p>To discuss advertising options, rates, or brand partnerships:<br>
Email: <a href="mailto:tn24now@gmail.com"><strong>tn24now@gmail.com</strong></a></p>

<h3>🤝 Community Contributors (சமூக செய்தியாளர்கள்)</h3>
<p>TN24 welcomes community reporters and local journalists from every district of Tamil Nadu. If you are interested in contributing local news, civic updates, or cultural event coverage to TN24, please write to us with your area of expertise and district. All contributions go through editorial review before publication.</p>

<h3>🌐 Website</h3>
<p><a href="https://www.tn24.in">www.tn24.in</a><br>
Operating Region: Tamil Nadu, India</p>
`, "https://www.tn24.in/contact")))
}

// HandleEditorialPolicy serves the Editorial & Corrections Policy page — key trust signal for AdSense and Google News.
func (h *PortalHandler) HandleEditorialPolicy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(renderStaticPageWithCanonical(
		"Editorial Policy | TN24 — Tamil Nadu News",
		"ஆசிரியக் கொள்கை — Editorial & Corrections Policy",
		"TN24 Editorial Policy — our standards for accuracy, fact-checking, source verification, corrections, and independent journalism across Tamil Nadu.",
		`
<h2>TN24 Editorial &amp; Corrections Policy</h2>
<p>TN24 is committed to delivering accurate, fair, and independent journalism in Tamil and English. This page outlines the editorial standards and principles that govern every piece of content we publish on www.tn24.in.</p>

<h3>1. Editorial Independence</h3>
<p>TN24's editorial team operates with full independence from advertisers, commercial partners, and political interests. Advertising revenue supports our operations, but no advertiser has any influence over our editorial decisions, headlines, or content. Our journalists select, report, and publish stories based solely on news value, public interest, and editorial merit.</p>

<h3>2. Accuracy &amp; Fact-Checking</h3>
<p>Accuracy is the foundation of everything we publish. Before any article goes live on TN24:</p>
<ul>
  <li>All factual claims are cross-referenced with at least one credible, verifiable primary source — government press releases, official statements, established news agencies, or direct reporter observation.</li>
  <li>Quantitative data (statistics, vote counts, financial figures, commodity prices) are sourced from official or recognised authoritative bodies and clearly attributed in the article body.</li>
  <li>Breaking news articles carry a clear timestamp and are updated in real-time as verified information becomes available. Unverified early reports are labelled appropriately.</li>
  <li>Photographs, videos, and embedded media are verified for authenticity before publication. Manipulated or out-of-context media is not published.</li>
</ul>

<h3>3. Source Transparency</h3>
<p>TN24 attributes sources clearly in every article. When sources request anonymity for legitimate safety reasons, we indicate that sources have been withheld while stating the nature of the source (e.g., "a senior district official"). We do not fabricate sources or misrepresent anonymous information. Readers are encouraged to flag articles where sourcing appears unclear.</p>

<h3>4. Corrections Policy (திருத்தக் கொள்கை)</h3>
<p>We take errors seriously. If an article on TN24 contains a factual inaccuracy, we correct it promptly and transparently:</p>
<ul>
  <li>Corrections are clearly noted at the top or bottom of the corrected article, stating what was changed and when.</li>
  <li>Minor typographical corrections are fixed silently. Substantive factual corrections are always disclosed.</li>
  <li>We do not remove published articles to hide errors — instead, we correct them in place and note the correction.</li>
  <li>To report an error, email us at <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a> with the article title, the claim you believe is incorrect, and supporting evidence. We will review and respond within 48 hours.</li>
</ul>

<h3>5. Content Moderation Standards</h3>
<p>TN24 does not publish content that is defamatory, communally inflammatory, sexually explicit, abusive, or unlawful. Community-submitted tips and contributions go through an automated moderation layer and editorial human review before publication. Content that violates our community standards is rejected or quarantined for review. Serious violations are reported to appropriate authorities as required by law.</p>

<h3>6. Sensitive Reporting Guidelines</h3>
<p>TN24 follows established responsible reporting guidelines for sensitive topics including:</p>
<ul>
  <li><strong>Communal &amp; Religious Issues:</strong> Language is chosen carefully to avoid inflaming tensions. Both sides of disputes are represented where possible.</li>
  <li><strong>Suicide &amp; Mental Health:</strong> We follow WHO media guidelines on suicide reporting — details of methods are not published, and helpline information is included where relevant.</li>
  <li><strong>Crime Reporting:</strong> Victims of crimes, especially minors and sexual assault survivors, are not identified by name. Accused persons are referred to as suspects until convicted.</li>
  <li><strong>Disaster Reporting:</strong> During natural disasters and emergencies, our priority is to publish verified emergency information (helplines, shelter locations, official warnings) promptly over narrative reporting.</li>
</ul>

<h3>7. Sponsored &amp; Promotional Content</h3>
<p>Any sponsored, promoted, or paid content on TN24 is clearly labelled as "Sponsored" or "Advertisement". Paid content does not influence or appear within our editorial news feeds. Native advertising, if any, is always clearly distinguished from organic editorial content.</p>

<h3>8. Complaints &amp; Feedback</h3>
<p>Readers, sources, and subjects of our reporting may direct complaints or feedback to our editorial desk at <a href="mailto:tn24now@gmail.com">tn24now@gmail.com</a>. Formal content grievances under IT Rules 2021 may be submitted via our <a href="/">grievance portal</a> or directly to our designated Grievance Officer at the same email address. We acknowledge all editorial complaints within 24 hours and resolve them within 15 days.</p>

<h3>9. Updates to This Policy</h3>
<p>This Editorial Policy reflects TN24's ongoing commitment to responsible journalism. It may be updated from time to time as our coverage grows and editorial practices evolve. The most current version is always available at www.tn24.in/editorial.</p>
`, "https://www.tn24.in/editorial")))
}

// renderStaticPage renders a simple, SEO-friendly HTML page for Privacy Policy, About Us, Contact, Editorial, etc.
// canonicalURL should be the full canonical URL for this specific page (e.g. "https://www.tn24.in/privacy")
func renderStaticPage(title, heading, metaDesc, bodyHTML string) string {
	return renderStaticPageWithCanonical(title, heading, metaDesc, bodyHTML, "https://www.tn24.in/")
}

func renderStaticPageWithCanonical(title, heading, metaDesc, bodyHTML, canonicalURL string) string {
	return `<!DOCTYPE html>
<html lang="ta">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>` + title + `</title>
<!-- Favicon & Application Icons -->
<link rel="icon" type="image/svg+xml" href="/assets/brand/tn24-icon.svg">
<link rel="icon" type="image/x-icon" href="/favicon.ico">
<link rel="alternate icon" type="image/svg+xml" href="/favicon.svg">
<link rel="apple-touch-icon" sizes="180x180" href="/assets/brand/tn24-icon.svg">
<link rel="shortcut icon" href="/favicon.ico">
<meta name="description" content="` + metaDesc + `">
<meta name="keywords" content="tn 24, news tamil 24x7 live, tamil nadu news, news live tamilnadu, தமிழ் செய்திகள், today news in tamil, news tamil today, tamil news online, latest tamil news, tamil nadu news in tamil, news tamil nadu">
<meta name="robots" content="index, follow">
<link rel="canonical" href="` + canonicalURL + `">
<script type="application/ld+json">` + buildStaticPageStructuredData(title, metaDesc, canonicalURL) + `</script>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body { font-family: 'Segoe UI', Arial, sans-serif; background: #0f0f0f; color: #e0e0e0; line-height: 1.8; }
  header { background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%); padding: 16px 24px; display: flex; align-items: center; gap: 16px; border-bottom: 2px solid #e53e3e; }
  header a { text-decoration: none; color: #fff; font-size: 1.6rem; font-weight: 800; letter-spacing: -0.5px; }
  header span { color: #e53e3e; }
  nav { background: #161616; padding: 10px 24px; display: flex; gap: 20px; flex-wrap: wrap; }
  nav a { color: #aaa; text-decoration: none; font-size: 0.9rem; } nav a:hover { color: #fff; }
  .container { max-width: 860px; margin: 40px auto; padding: 0 24px 60px; }
  h1 { font-size: 1.5rem; color: #e53e3e; margin-bottom: 24px; border-bottom: 1px solid #333; padding-bottom: 12px; }
  h2 { font-size: 1.3rem; color: #fff; margin: 28px 0 12px; }
  h3 { font-size: 1.05rem; color: #ccc; margin: 20px 0 8px; }
  p { color: #bbb; margin-bottom: 12px; }
  ul { margin: 8px 0 12px 20px; color: #bbb; }
  li { margin-bottom: 6px; }
  a { color: #e53e3e; }
  footer { text-align: center; padding: 24px; background: #111; color: #555; font-size: 0.82rem; border-top: 1px solid #222; margin-top: 40px; }
</style>
<!-- Google AdSense -->
<script async src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-1894301748406603" crossorigin="anonymous"></script>

<!-- Google Reader Revenue Manager (Subscribe with Google) -->
<script async type="application/javascript" src="https://news.google.com/swg/js/v1/swg-basic.js"></script>
<script>
  (self.SWG_BASIC = self.SWG_BASIC || []).push( basicSubscriptions => {
    basicSubscriptions.init({
      type: "NewsArticle",
      isPartOfType: ["Product"],
      isPartOfProductId: "CAowvuTHDA:openaccess",
      clientOptions: { theme: "light", lang: "ta" },
    });
  });
</script>
</head>
<body>
<header>
  <a href="/">TN<span>24</span></a>
  <span style="color:#aaa;font-size:0.85rem;">TN24 &mdash; Tamil Nadu News | தமிழ் செய்திகள் | 24x7 Live</span>
</header>
<nav>
  <a href="/">🏠 Home</a>
  <a href="/about">About</a>
  <a href="/editorial">Editorial Policy</a>
  <a href="/privacy">Privacy</a>
  <a href="/terms">Terms</a>
  <a href="/contact">Contact</a>
</nav>
<div class="container">
  <h1>` + heading + `</h1>
  ` + bodyHTML + `
  <!-- Google AdSense Ad Unit -->
  <div style="margin: 32px auto 16px; text-align: center; max-width: 100%; overflow: hidden;">
    <!-- ad unit -->
    <ins class="adsbygoogle"
         style="display:block"
         data-ad-client="ca-pub-1894301748406603"
         data-ad-slot="3023623233"
         data-ad-format="auto"
         data-full-width-responsive="true"></ins>
    <script>
         (adsbygoogle = window.adsbygoogle || []).push({});
    </script>
  </div>
</div>
<footer>
  &copy; 2026 TN24 &mdash; www.tn24.in &nbsp;|&nbsp; <a href="/privacy">Privacy Policy</a> &nbsp;|&nbsp; <a href="/terms">Terms of Service</a> &nbsp;|&nbsp; <a href="/about">About Us</a> &nbsp;|&nbsp; <a href="/contact">Contact</a>
</footer>
</body>
</html>`
}

// HandleFavicon serves the high-resolution brand favicon for /favicon.ico and /favicon.svg
func (h *PortalHandler) HandleFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=604800, stale-while-revalidate=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(GetBrandFaviconSVG()))
}

// GetBrandFaviconSVG returns a high-contrast, scalable SVG favicon optimized for 16x16, 32x32, and high-DPI displays.
func GetBrandFaviconSVG() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
	<defs>
		<linearGradient id="favBg" x1="0%" y1="0%" x2="100%" y2="100%">
			<stop offset="0%" stop-color="#0b1329" />
			<stop offset="100%" stop-color="#020617" />
		</linearGradient>
		<linearGradient id="favBorder" x1="0%" y1="0%" x2="100%" y2="100%">
			<stop offset="0%" stop-color="#38bdf8" />
			<stop offset="50%" stop-color="#6366f1" />
			<stop offset="100%" stop-color="#ef4444" />
		</linearGradient>
		<linearGradient id="favRedPill" x1="0%" y1="0%" x2="100%" y2="100%">
			<stop offset="0%" stop-color="#ef4444" />
			<stop offset="100%" stop-color="#dc2626" />
		</linearGradient>
	</defs>
	<rect x="1.5" y="1.5" width="61" height="61" rx="14" fill="url(#favBg)" stroke="url(#favBorder)" stroke-width="2.5" />
	<!-- TN in Bold White -->
	<text x="20.5" y="44" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif" font-weight="900" font-size="28" fill="#ffffff" text-anchor="middle" letter-spacing="-0.5">TN</text>
	<!-- 24 in Red Badge -->
	<rect x="34.5" y="16" width="26" height="32" rx="6" fill="url(#favRedPill)" />
	<text x="47.5" y="40.5" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif" font-weight="900" font-size="21" fill="#ffffff" text-anchor="middle">24</text>
</svg>`
}

