package comments

import (
	"errors"
	"strings"

	"github.com/coderianx/Lattice/backend/internal/models"
)

var (
	// maxCommentContentLength matches the post content bound so a reply
	// is never longer than the text it answers to.
	maxCommentContentLength int = 1000

	defaultCommentListLimit int = 20
	minCommentListLimit     int = 1
	maxCommentListLimit     int = 50
)

// normalizeCreateNewCommentReq trims the content so the exact text that
// passes validation is the one stored. The parent comment id is left
// untouched: it is a number, never free-form text.
func normalizeCreateNewCommentReq(req *models.CreateNewCommentReq) {
	req.Content = strings.TrimSpace(req.Content)
}

// validateCreateNewCommentReq checks that the request can be stored
// as-is. Messages are written for the client: they flow verbatim into
// the 400 {"error": ...} response.
func validateCreateNewCommentReq(req *models.CreateNewCommentReq) error {
	if len(req.Content) == 0 || len(req.Content) > maxCommentContentLength {
		return errors.New("invalid_content")
	}

	if req.ParentCommentID != nil && *req.ParentCommentID <= 0 {
		return errors.New("invalid_parent_comment_id")
	}

	return nil
}
