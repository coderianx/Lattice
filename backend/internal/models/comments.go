package models

// CreateNewCommentReq is the request body of POST /api/v1/posts/{id}/comments.
type CreateNewCommentReq struct {
	// Content is the text body of the new comment.
	Content string `json:"content"`
	// ParentCommentID points at the comment this one replies to. It is
	// nil for a top-level comment. A comment that is itself a reply
	// cannot be replied to, so the nesting is one level deep at most.
	ParentCommentID *int64 `json:"parent_comment_id"`
}
