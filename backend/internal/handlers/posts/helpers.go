package posts

import (
	"errors"
	"strings"

	"github.com/coderianx/Lattice/backend/internal/models"
)

var (
	maxPostContentLength int = 1000
	maxPostTags          int = 10
	maxPostTagLength     int = 32

	defaultPostListLimit int = 20
	minPostListLimit     int = 1
	maxPostListLimit     int = 50

	latestPostsLimit int = 50
)

func normalizeCreateNewPostReq(req *models.CreateNewPostReq) {
	req.Content = strings.TrimSpace(req.Content)

	for i, tag := range req.Tags {
		req.Tags[i] = strings.TrimSpace(tag)
	}
}

func validateCreateNewPostReq(req *models.CreateNewPostReq) error {
	if len(req.Content) == 0 || len(req.Content) > maxPostContentLength {
		return errors.New("invalid_content")
	}

	if len(req.Tags) > maxPostTags {
		return errors.New("invalid_tag")
	}

	for _, tag := range req.Tags {
		if len(tag) == 0 || len(tag) > maxPostTagLength {
			return errors.New("invalid_tag")
		}
	}

	return nil
}
