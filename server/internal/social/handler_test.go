package social

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSocialHandlerValidation(t *testing.T) {
	handler := NewHandler(nil, nil)

	// 1. Like missing contentId
	body, _ := json.Marshal(map[string]string{
		"contentId": "",
		"userId":    "user-123",
	})
	req := httptest.NewRequest(http.MethodPost, "/social/like", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	handler.HandleLike(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for missing contentId on like, got %d", rr.Code)
	}

	// 2. Dislike missing contentId
	reqDislike := httptest.NewRequest(http.MethodPost, "/social/dislike", bytes.NewReader(body))
	rrDislike := httptest.NewRecorder()
	handler.HandleDislike(rrDislike, reqDislike)
	if rrDislike.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for missing contentId on dislike, got %d", rrDislike.Code)
	}

	// 3. Comment empty body
	bodyComment, _ := json.Marshal(map[string]string{
		"contentId": "content-123",
		"userId":    "user-123",
		"body":      "   ",
	})
	reqComment := httptest.NewRequest(http.MethodPost, "/social/comment", bytes.NewReader(bodyComment))
	rrComment := httptest.NewRecorder()
	handler.HandleComment(rrComment, reqComment)
	if rrComment.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for empty comment body, got %d", rrComment.Code)
	}

	// 4. Comment blocked by Parental Control filter
	bodyAbuse, _ := json.Marshal(map[string]interface{}{
		"contentId": "content-123",
		"userId":    "user-123",
		"body":      "this is spam abuse",
		"parental":  true,
	})
	reqAbuse := httptest.NewRequest(http.MethodPost, "/social/comment", bytes.NewReader(bodyAbuse))
	rrAbuse := httptest.NewRecorder()
	handler.HandleComment(rrAbuse, reqAbuse)
	if rrAbuse.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for abusive comment with parental=true, got %d", rrAbuse.Code)
	}

	// 5. Comment like invalid UUID
	bodyCLike, _ := json.Marshal(map[string]string{
		"commentId": "not-a-uuid",
		"userId":    "user-123",
	})
	reqCLike := httptest.NewRequest(http.MethodPost, "/social/comment/like", bytes.NewReader(bodyCLike))
	rrCLike := httptest.NewRecorder()
	handler.HandleCommentLike(rrCLike, reqCLike)
	if rrCLike.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for invalid commentId UUID, got %d", rrCLike.Code)
	}

	// 6. Report missing reason
	bodyReport, _ := json.Marshal(map[string]string{
		"contentId": "art-1",
		"reason":    "",
	})
	reqReport := httptest.NewRequest(http.MethodPost, "/social/report", bytes.NewReader(bodyReport))
	rrReport := httptest.NewRecorder()
	handler.HandleReportContent(rrReport, reqReport)
	if rrReport.Code != http.StatusUnprocessableEntity {
		t.Errorf("Expected 422 for missing report reason, got %d", rrReport.Code)
	}

	// 7. Share endpoint returns canonical share URL even without DB
	bodyShare, _ := json.Marshal(map[string]string{
		"contentId": "art-rice-price",
		"channel":   "whatsapp",
	})
	reqShare := httptest.NewRequest(http.MethodPost, "/social/share", bytes.NewReader(bodyShare))
	rrShare := httptest.NewRecorder()
	handler.HandleShare(rrShare, reqShare)
	if rrShare.Code != http.StatusOK {
		t.Errorf("Expected 200 for share tracking, got %d", rrShare.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rrShare.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Invalid JSON response: %v", err)
	}
	if resp["success"] != true {
		t.Errorf("Expected success=true, got %v", resp["success"])
	}

	// 8. Abusive filter helper check
	if !IsAbusiveText("this comment is SPAM") {
		t.Errorf("Expected IsAbusiveText to flag English spam")
	}
	if !IsAbusiveText("இது மிகவும் கேவலம்") {
		t.Errorf("Expected IsAbusiveText to flag blocked Tamil word")
	}
	if IsAbusiveText("Great local reporting from Madurai!") {
		t.Errorf("Expected clean comment to pass IsAbusiveText")
	}
}
