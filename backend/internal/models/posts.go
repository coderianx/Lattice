package models

// CreateNewPostReq is the request body of POST /api/v1/posts.
type CreateNewPostReq struct {
	// Content is the text body of the new post.
	Content string `json:"content"`
	// Tags are optional labels attached to the post.
	Tags []string `json:"tags"`
}
