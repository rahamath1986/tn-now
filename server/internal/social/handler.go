package social

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"tn-now/server/internal/db"
)

type Handler struct {
	q    *db.Queries
	conn *pgxpool.Pool
}

func NewHandler(q *db.Queries, conn *pgxpool.Pool) *Handler {
	return &Handler{q: q, conn: conn}
}

// EnsureSchema auto-creates engagement tables if migrations haven't been run yet.
func (h *Handler) EnsureSchema(ctx context.Context) error {
	if h.conn == nil {
		return nil
	}
	_, err := h.conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS app_reactions (
			content_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			reaction VARCHAR(16) NOT NULL CHECK (reaction IN ('like', 'dislike')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (content_id, user_id)
		);
		CREATE INDEX IF NOT EXISTS idx_app_reactions_content ON app_reactions (content_id, reaction);

		CREATE TABLE IF NOT EXISTS app_bookmarks (
			content_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (content_id, user_id)
		);
		CREATE INDEX IF NOT EXISTS idx_app_bookmarks_user ON app_bookmarks (user_id, created_at DESC);

		CREATE TABLE IF NOT EXISTS app_comments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			content_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			author_name VARCHAR(120) NOT NULL DEFAULT 'TN24 Reader',
			location VARCHAR(120) NOT NULL DEFAULT '',
			parent_id UUID REFERENCES app_comments(id) ON DELETE CASCADE,
			reply_to VARCHAR(120) NOT NULL DEFAULT '',
			body TEXT NOT NULL,
			is_hidden BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_app_comments_content ON app_comments (content_id, created_at DESC);

		CREATE TABLE IF NOT EXISTS app_comment_likes (
			comment_id UUID NOT NULL REFERENCES app_comments(id) ON DELETE CASCADE,
			user_id TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (comment_id, user_id)
		);

		CREATE TABLE IF NOT EXISTS app_comment_flags (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			comment_id UUID NOT NULL REFERENCES app_comments(id) ON DELETE CASCADE,
			reporter_id TEXT NOT NULL,
			reason VARCHAR(120) NOT NULL DEFAULT 'Abusive or spam',
			status VARCHAR(32) NOT NULL DEFAULT 'OPEN',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (comment_id, reporter_id)
		);
		CREATE INDEX IF NOT EXISTS idx_app_comment_flags_status ON app_comment_flags (status, created_at DESC);

		CREATE TABLE IF NOT EXISTS app_content_reports (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			content_id TEXT NOT NULL,
			reporter_id TEXT NOT NULL,
			reason VARCHAR(160) NOT NULL,
			details TEXT NOT NULL DEFAULT '',
			status VARCHAR(32) NOT NULL DEFAULT 'OPEN',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_app_content_reports_status ON app_content_reports (status, created_at DESC);

		CREATE TABLE IF NOT EXISTS app_content_shares (
			content_id TEXT PRIMARY KEY,
			share_count BIGINT NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	return err
}

var blockedCommentTerms = []string{
	"abuse", "idiot", "stupid", "hate", "scam", "spam",
	"முட்டாள்", "திருட்டு", "கேவலம்",
}

// IsAbusiveText detects blocked abusive/spam phrases for Parental Control.
func IsAbusiveText(text string) bool {
	lower := strings.ToLower(text)
	for _, term := range blockedCommentTerms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

type likeRequest struct {
	ContentID string `json:"contentId"`
	UserID    string `json:"userId"`
	Action    string `json:"action"` // 'like' | 'unlike'
}

type dislikeRequest struct {
	ContentID string `json:"contentId"`
	UserID    string `json:"userId"`
	Action    string `json:"action"` // 'dislike' | 'undislike'
}

type bookmarkRequest struct {
	ContentID string `json:"contentId"`
	UserID    string `json:"userId"`
	Action    string `json:"action"` // 'bookmark' | 'unbookmark'
}

type commentRequest struct {
	ContentID  string `json:"contentId"`
	UserID     string `json:"userId"`
	AuthorName string `json:"authorName"`
	Location   string `json:"location"`
	ParentID   string `json:"parentId"`
	ReplyTo    string `json:"replyTo"`
	Body       string `json:"body"`
	Parental   bool   `json:"parental"`
}

type commentLikeRequest struct {
	CommentID string `json:"commentId"`
	UserID    string `json:"userId"`
	Action    string `json:"action"` // 'like' | 'unlike'
}

type commentFlagRequest struct {
	CommentID  string `json:"commentId"`
	ReporterID string `json:"reporterId"`
	UserID     string `json:"userId"`
	Reason     string `json:"reason"`
}

type reportRequest struct {
	ContentID  string `json:"contentId"`
	ReporterID string `json:"reporterId"`
	UserID     string `json:"userId"`
	Reason     string `json:"reason"`
	Details    string `json:"details"`
}

type shareRequest struct {
	ContentID string `json:"contentId"`
	Channel   string `json:"channel"` // 'whatsapp' | 'telegram' | 'x' | 'email' | 'copy'
}

type CommentDTO struct {
	ID         string    `json:"id"`
	ContentID  string    `json:"contentId"`
	UserID     string    `json:"userId"`
	AuthorName string    `json:"authorName"`
	Location   string    `json:"location"`
	ParentID   string    `json:"parentId,omitempty"`
	ReplyTo    string    `json:"replyTo,omitempty"`
	Body       string    `json:"body"`
	Likes      int64     `json:"likes"`
	IsLiked    bool      `json:"isLiked"`
	IsFlagged  bool      `json:"isFlagged"`
	CreatedAt  time.Time `json:"createdAt"`
}

type ReactionSummary struct {
	ContentID    string `json:"contentId"`
	Likes        int64  `json:"likes"`
	Dislikes     int64  `json:"dislikes"`
	CommentCount int64  `json:"commentCount"`
	ShareCount   int64  `json:"shareCount"`
	UserReaction string `json:"userReaction"` // 'like' | 'dislike' | ''
	Bookmarked   bool   `json:"bookmarked"`
	Liked        string `json:"liked"`    // backwards-compatible 'true'|'false'
	Disliked     string `json:"disliked"` // 'true'|'false'
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/social/like", h.HandleLike)
	mux.HandleFunc("/social/dislike", h.HandleDislike)
	mux.HandleFunc("/social/reactions", h.HandleGetReactions)
	mux.HandleFunc("/social/bookmark", h.HandleBookmark)
	mux.HandleFunc("/social/bookmarks", h.HandleGetBookmarks)
	mux.HandleFunc("/social/comment", h.HandleComment)
	mux.HandleFunc("/social/comments", h.HandleGetComments)
	mux.HandleFunc("/social/comment/like", h.HandleCommentLike)
	mux.HandleFunc("/social/comment/flag", h.HandleCommentFlag)
	mux.HandleFunc("/social/report", h.HandleReportContent)
	mux.HandleFunc("/social/share", h.HandleShare)
}

func (h *Handler) fetchReactionSummary(ctx context.Context, contentID, userID string) ReactionSummary {
	summary := ReactionSummary{
		ContentID: contentID,
		Liked:     "false",
		Disliked:  "false",
	}
	if h.conn == nil {
		return summary
	}

	_ = h.conn.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN reaction = 'like' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reaction = 'dislike' THEN 1 ELSE 0 END), 0)
		FROM app_reactions
		WHERE content_id = $1
	`, contentID).Scan(&summary.Likes, &summary.Dislikes)

	_ = h.conn.QueryRow(ctx, `
		SELECT COUNT(*) FROM app_comments WHERE content_id = $1 AND is_hidden = FALSE
	`, contentID).Scan(&summary.CommentCount)

	_ = h.conn.QueryRow(ctx, `
		SELECT COALESCE(share_count, 0) FROM app_content_shares WHERE content_id = $1
	`, contentID).Scan(&summary.ShareCount)

	if userID != "" {
		var r string
		if err := h.conn.QueryRow(ctx, `
			SELECT reaction FROM app_reactions WHERE content_id = $1 AND user_id = $2
		`, contentID, userID).Scan(&r); err == nil {
			summary.UserReaction = r
			if r == "like" {
				summary.Liked = "true"
			} else if r == "dislike" {
				summary.Disliked = "true"
			}
		}

		var exists bool
		if err := h.conn.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM app_bookmarks WHERE content_id = $1 AND user_id = $2)
		`, contentID, userID).Scan(&exists); err == nil {
			summary.Bookmarked = exists
		}
	}

	return summary
}

func (h *Handler) HandleLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req likeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.ContentID = strings.TrimSpace(req.ContentID)
	req.UserID = strings.TrimSpace(req.UserID)
	if req.ContentID == "" || req.UserID == "" {
		writeError(w, http.StatusUnprocessableEntity, "contentId and userId are required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	ctx := r.Context()
	if strings.EqualFold(req.Action, "unlike") {
		if _, err := h.conn.Exec(ctx, `
			DELETE FROM app_reactions WHERE content_id = $1 AND user_id = $2 AND reaction = 'like'
		`, req.ContentID, req.UserID); err != nil {
			slog.Error("Failed to remove like", slog.String("error", err.Error()))
			writeError(w, http.StatusInternalServerError, "Failed to remove like")
			return
		}
		if h.q != nil && isValidUUID(req.ContentID) && isValidUUID(req.UserID) {
			_ = h.q.DeleteLike(ctx, db.DeleteLikeParams{
				ContentID: stringToUUID(req.ContentID),
				UserID:    stringToUUID(req.UserID),
			})
		}
		summary := h.fetchReactionSummary(ctx, req.ContentID, req.UserID)
		writeSuccess(w, http.StatusOK, summary, "Like removed")
		return
	}

	// Upsert like (automatically switches away from dislike if previously disliked)
	if _, err := h.conn.Exec(ctx, `
		INSERT INTO app_reactions (content_id, user_id, reaction, updated_at)
		VALUES ($1, $2, 'like', NOW())
		ON CONFLICT (content_id, user_id)
		DO UPDATE SET reaction = 'like', updated_at = NOW()
	`, req.ContentID, req.UserID); err != nil {
		slog.Error("Failed to save like", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to add like")
		return
	}
	if h.q != nil && isValidUUID(req.ContentID) && isValidUUID(req.UserID) {
		_, _ = h.q.CreateLike(ctx, db.CreateLikeParams{
			ContentID: stringToUUID(req.ContentID),
			UserID:    stringToUUID(req.UserID),
		})
	}

	summary := h.fetchReactionSummary(ctx, req.ContentID, req.UserID)
	writeSuccess(w, http.StatusOK, summary, "Like added")
}

func (h *Handler) HandleDislike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req dislikeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.ContentID = strings.TrimSpace(req.ContentID)
	req.UserID = strings.TrimSpace(req.UserID)
	if req.ContentID == "" || req.UserID == "" {
		writeError(w, http.StatusUnprocessableEntity, "contentId and userId are required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	ctx := r.Context()
	if strings.EqualFold(req.Action, "undislike") {
		if _, err := h.conn.Exec(ctx, `
			DELETE FROM app_reactions WHERE content_id = $1 AND user_id = $2 AND reaction = 'dislike'
		`, req.ContentID, req.UserID); err != nil {
			slog.Error("Failed to remove dislike", slog.String("error", err.Error()))
			writeError(w, http.StatusInternalServerError, "Failed to remove dislike")
			return
		}
		summary := h.fetchReactionSummary(ctx, req.ContentID, req.UserID)
		writeSuccess(w, http.StatusOK, summary, "Dislike removed")
		return
	}

	// Upsert dislike (automatically removes any previous like)
	if _, err := h.conn.Exec(ctx, `
		INSERT INTO app_reactions (content_id, user_id, reaction, updated_at)
		VALUES ($1, $2, 'dislike', NOW())
		ON CONFLICT (content_id, user_id)
		DO UPDATE SET reaction = 'dislike', updated_at = NOW()
	`, req.ContentID, req.UserID); err != nil {
		slog.Error("Failed to save dislike", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to add dislike")
		return
	}
	if h.q != nil && isValidUUID(req.ContentID) && isValidUUID(req.UserID) {
		_ = h.q.DeleteLike(ctx, db.DeleteLikeParams{
			ContentID: stringToUUID(req.ContentID),
			UserID:    stringToUUID(req.UserID),
		})
	}

	summary := h.fetchReactionSummary(ctx, req.ContentID, req.UserID)
	writeSuccess(w, http.StatusOK, summary, "Dislike added")
}

func (h *Handler) HandleGetReactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	contentID := strings.TrimSpace(r.URL.Query().Get("content_id"))
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if contentID == "" {
		writeError(w, http.StatusBadRequest, "content_id parameter is required")
		return
	}
	summary := h.fetchReactionSummary(r.Context(), contentID, userID)
	writeSuccess(w, http.StatusOK, summary, "Reactions retrieved")
}

func (h *Handler) HandleBookmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req bookmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.ContentID = strings.TrimSpace(req.ContentID)
	req.UserID = strings.TrimSpace(req.UserID)
	if req.ContentID == "" || req.UserID == "" {
		writeError(w, http.StatusUnprocessableEntity, "contentId and userId are required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	ctx := r.Context()
	if strings.EqualFold(req.Action, "unbookmark") {
		if _, err := h.conn.Exec(ctx, `
			DELETE FROM app_bookmarks WHERE content_id = $1 AND user_id = $2
		`, req.ContentID, req.UserID); err != nil {
			slog.Error("Failed to remove bookmark", slog.String("error", err.Error()))
			writeError(w, http.StatusInternalServerError, "Failed to remove bookmark")
			return
		}
		if h.q != nil && isValidUUID(req.ContentID) && isValidUUID(req.UserID) {
			_ = h.q.DeleteBookmark(ctx, db.DeleteBookmarkParams{
				ContentID: stringToUUID(req.ContentID),
				UserID:    stringToUUID(req.UserID),
			})
		}
		writeSuccess(w, http.StatusOK, map[string]interface{}{
			"contentId":  req.ContentID,
			"bookmarked": "false",
		}, "Bookmark removed")
		return
	}

	if _, err := h.conn.Exec(ctx, `
		INSERT INTO app_bookmarks (content_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (content_id, user_id) DO NOTHING
	`, req.ContentID, req.UserID); err != nil {
		slog.Error("Failed to add bookmark", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to add bookmark")
		return
	}
	if h.q != nil && isValidUUID(req.ContentID) && isValidUUID(req.UserID) {
		_, _ = h.q.CreateBookmark(ctx, db.CreateBookmarkParams{
			ContentID: stringToUUID(req.ContentID),
			UserID:    stringToUUID(req.UserID),
		})
	}

	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"contentId":  req.ContentID,
		"bookmarked": "true",
	}, "Bookmark added")
}

func (h *Handler) HandleGetBookmarks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id parameter is required")
		return
	}
	if h.conn == nil {
		writeSuccess(w, http.StatusOK, []string{}, "Bookmarks retrieved")
		return
	}
	rows, err := h.conn.Query(r.Context(), `
		SELECT content_id, created_at
		FROM app_bookmarks
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		slog.Error("Failed to list bookmarks", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to list bookmarks")
		return
	}
	defer rows.Close()

	type bookmarkItem struct {
		ContentID string    `json:"contentId"`
		CreatedAt time.Time `json:"createdAt"`
	}
	items := make([]bookmarkItem, 0)
	for rows.Next() {
		var it bookmarkItem
		if err := rows.Scan(&it.ContentID, &it.CreatedAt); err == nil {
			items = append(items, it)
		}
	}
	writeSuccess(w, http.StatusOK, items, "Bookmarks retrieved")
}

func (h *Handler) HandleComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req commentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.ContentID = strings.TrimSpace(req.ContentID)
	req.UserID = strings.TrimSpace(req.UserID)
	req.Body = strings.TrimSpace(req.Body)
	if req.ContentID == "" || req.UserID == "" || req.Body == "" {
		writeError(w, http.StatusUnprocessableEntity, "contentId, userId, and non-empty body are required")
		return
	}
	if len(req.Body) > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "Comment must be 1000 characters or fewer")
		return
	}
	if req.Parental && IsAbusiveText(req.Body) {
		writeError(w, http.StatusUnprocessableEntity, "Comment blocked by parental control filter")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	authorName := strings.TrimSpace(req.AuthorName)
	if authorName == "" {
		if strings.Contains(req.UserID, "@") {
			authorName = strings.Split(req.UserID, "@")[0]
		} else {
			authorName = "TN24 Reader"
		}
	}
	location := strings.TrimSpace(req.Location)
	replyTo := strings.TrimSpace(req.ReplyTo)

	var parentUUID pgtype.UUID
	if strings.TrimSpace(req.ParentID) != "" && isValidUUID(req.ParentID) {
		parentUUID = stringToUUID(req.ParentID)
	}

	ctx := r.Context()
	var dto CommentDTO
	var idUUID pgtype.UUID
	var outParent pgtype.UUID
	err := h.conn.QueryRow(ctx, `
		INSERT INTO app_comments (content_id, user_id, author_name, location, parent_id, reply_to, body)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, content_id, user_id, author_name, location, parent_id, reply_to, body, created_at
	`, req.ContentID, req.UserID, authorName, location, parentUUID, replyTo, req.Body).Scan(
		&idUUID,
		&dto.ContentID,
		&dto.UserID,
		&dto.AuthorName,
		&dto.Location,
		&outParent,
		&dto.ReplyTo,
		&dto.Body,
		&dto.CreatedAt,
	)
	if err != nil {
		slog.Error("Failed to create comment", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to add comment")
		return
	}
	dto.ID = uuidToString(idUUID)
	if outParent.Valid {
		dto.ParentID = uuidToString(outParent)
	}

	if h.q != nil && isValidUUID(req.ContentID) && isValidUUID(req.UserID) {
		_, _ = h.q.CreateComment(ctx, db.CreateCommentParams{
			ContentID: stringToUUID(req.ContentID),
			UserID:    stringToUUID(req.UserID),
			Body:      req.Body,
		})
	}

	writeSuccess(w, http.StatusCreated, dto, "Comment posted successfully")
}

func (h *Handler) HandleGetComments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	contentID := strings.TrimSpace(r.URL.Query().Get("content_id"))
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	parental := strings.EqualFold(r.URL.Query().Get("parental"), "true") || r.URL.Query().Get("parental") == "1"

	if contentID == "" {
		writeError(w, http.StatusBadRequest, "content_id parameter is required")
		return
	}
	if h.conn == nil {
		writeSuccess(w, http.StatusOK, []CommentDTO{}, "Comments retrieved")
		return
	}

	rows, err := h.conn.Query(r.Context(), `
		SELECT
			c.id,
			c.content_id,
			c.user_id,
			c.author_name,
			c.location,
			c.parent_id,
			c.reply_to,
			c.body,
			c.created_at,
			(SELECT COUNT(*) FROM app_comment_likes cl WHERE cl.comment_id = c.id) AS likes,
			CASE WHEN $2 <> '' THEN EXISTS(SELECT 1 FROM app_comment_likes cl WHERE cl.comment_id = c.id AND cl.user_id = $2) ELSE FALSE END AS is_liked,
			EXISTS(SELECT 1 FROM app_comment_flags cf WHERE cf.comment_id = c.id AND cf.status = 'OPEN') AS is_flagged
		FROM app_comments c
		WHERE c.content_id = $1 AND c.is_hidden = FALSE
		ORDER BY c.created_at DESC
	`, contentID, userID)
	if err != nil {
		slog.Error("Failed to fetch comments", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	defer rows.Close()

	comments := make([]CommentDTO, 0)
	for rows.Next() {
		var dto CommentDTO
		var idUUID, parentUUID pgtype.UUID
		if err := rows.Scan(
			&idUUID,
			&dto.ContentID,
			&dto.UserID,
			&dto.AuthorName,
			&dto.Location,
			&parentUUID,
			&dto.ReplyTo,
			&dto.Body,
			&dto.CreatedAt,
			&dto.Likes,
			&dto.IsLiked,
			&dto.IsFlagged,
		); err != nil {
			continue
		}
		if parental && (dto.IsFlagged || IsAbusiveText(dto.Body)) {
			continue
		}
		dto.ID = uuidToString(idUUID)
		if parentUUID.Valid {
			dto.ParentID = uuidToString(parentUUID)
		}
		comments = append(comments, dto)
	}

	writeSuccess(w, http.StatusOK, comments, "Comments retrieved")
}

func (h *Handler) HandleCommentLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req commentLikeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.CommentID = strings.TrimSpace(req.CommentID)
	req.UserID = strings.TrimSpace(req.UserID)
	if req.CommentID == "" || req.UserID == "" || !isValidUUID(req.CommentID) {
		writeError(w, http.StatusUnprocessableEntity, "valid commentId (UUID) and userId are required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	ctx := r.Context()
	cID := stringToUUID(req.CommentID)
	if strings.EqualFold(req.Action, "unlike") {
		_, err := h.conn.Exec(ctx, `
			DELETE FROM app_comment_likes WHERE comment_id = $1 AND user_id = $2
		`, cID, req.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to unlike comment")
			return
		}
	} else {
		_, err := h.conn.Exec(ctx, `
			INSERT INTO app_comment_likes (comment_id, user_id)
			VALUES ($1, $2)
			ON CONFLICT (comment_id, user_id) DO NOTHING
		`, cID, req.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to like comment")
			return
		}
	}

	var count int64
	_ = h.conn.QueryRow(ctx, `SELECT COUNT(*) FROM app_comment_likes WHERE comment_id = $1`, cID).Scan(&count)
	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"commentId": req.CommentID,
		"likes":     count,
		"liked":     !strings.EqualFold(req.Action, "unlike"),
	}, "Comment reaction updated")
}

func (h *Handler) HandleCommentFlag(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req commentFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	reporter := strings.TrimSpace(req.ReporterID)
	if reporter == "" {
		reporter = strings.TrimSpace(req.UserID)
	}
	if reporter == "" {
		reporter = "guest"
	}
	if !isValidUUID(req.CommentID) {
		writeError(w, http.StatusUnprocessableEntity, "valid commentId (UUID) is required")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Abusive or spam"
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	_, err := h.conn.Exec(r.Context(), `
		INSERT INTO app_comment_flags (comment_id, reporter_id, reason, status)
		VALUES ($1, $2, $3, 'OPEN')
		ON CONFLICT (comment_id, reporter_id) DO NOTHING
	`, stringToUUID(req.CommentID), reporter, reason)
	if err != nil {
		slog.Error("Failed to flag comment", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to flag comment")
		return
	}
	writeSuccess(w, http.StatusCreated, map[string]interface{}{
		"commentId": req.CommentID,
		"flagged":   true,
	}, "Comment flagged for review")
}

func (h *Handler) HandleReportContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req reportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.ContentID = strings.TrimSpace(req.ContentID)
	req.Reason = strings.TrimSpace(req.Reason)
	reporter := strings.TrimSpace(req.ReporterID)
	if reporter == "" {
		reporter = strings.TrimSpace(req.UserID)
	}
	if reporter == "" {
		reporter = "guest"
	}
	if req.ContentID == "" || req.Reason == "" {
		writeError(w, http.StatusUnprocessableEntity, "contentId and reason are required")
		return
	}
	if h.conn == nil {
		writeError(w, http.StatusServiceUnavailable, "Database unavailable")
		return
	}

	var id pgtype.UUID
	err := h.conn.QueryRow(r.Context(), `
		INSERT INTO app_content_reports (content_id, reporter_id, reason, details, status)
		VALUES ($1, $2, $3, $4, 'OPEN')
		RETURNING id
	`, req.ContentID, reporter, req.Reason, strings.TrimSpace(req.Details)).Scan(&id)
	if err != nil {
		slog.Error("Failed to submit report", slog.String("error", err.Error()))
		writeError(w, http.StatusInternalServerError, "Failed to submit report")
		return
	}
	writeSuccess(w, http.StatusCreated, map[string]interface{}{
		"id":        uuidToString(id),
		"contentId": req.ContentID,
		"reason":    req.Reason,
		"status":    "OPEN",
	}, "Report submitted successfully")
}

func (h *Handler) HandleShare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var req shareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.ContentID = strings.TrimSpace(req.ContentID)
	if req.ContentID == "" {
		writeError(w, http.StatusUnprocessableEntity, "contentId is required")
		return
	}
	var shareCount int64 = 1
	if h.conn != nil {
		_ = h.conn.QueryRow(r.Context(), `
			INSERT INTO app_content_shares (content_id, share_count, updated_at)
			VALUES ($1, 1, NOW())
			ON CONFLICT (content_id)
			DO UPDATE SET share_count = app_content_shares.share_count + 1, updated_at = NOW()
			RETURNING share_count
		`, req.ContentID).Scan(&shareCount)
	}
	writeSuccess(w, http.StatusOK, map[string]interface{}{
		"contentId":  req.ContentID,
		"channel":    req.Channel,
		"shareCount": shareCount,
		"shareUrl":   fmt.Sprintf("https://www.tn24.in/news/%s", req.ContentID),
	}, "Share tracked")
}

func isValidUUID(s string) bool {
	var u pgtype.UUID
	return u.Scan(strings.TrimSpace(s)) == nil && u.Valid
}

func stringToUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	_ = u.Scan(strings.TrimSpace(s))
	return u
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
