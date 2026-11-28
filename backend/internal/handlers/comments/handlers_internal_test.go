package comments

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseCommentListPagination(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		target     string
		wantLimit  int
		wantOffset int
		wantErr    string
	}{
		{
			name:       "defaults when parameters are absent",
			target:     "/api/v1/posts/1/comments",
			wantLimit:  defaultCommentListLimit,
			wantOffset: 0,
		},
		{
			name:       "defaults when parameters are empty",
			target:     "/api/v1/posts/1/comments?limit=&offset=",
			wantLimit:  defaultCommentListLimit,
			wantOffset: 0,
		},
		{
			name:       "minimum limit",
			target:     "/api/v1/posts/1/comments?limit=1",
			wantLimit:  1,
			wantOffset: 0,
		},
		{
			name:       "maximum limit",
			target:     "/api/v1/posts/1/comments?limit=50",
			wantLimit:  50,
			wantOffset: 0,
		},
		{
			name:       "custom limit and offset",
			target:     "/api/v1/posts/1/comments?limit=10&offset=25",
			wantLimit:  10,
			wantOffset: 25,
		},
		{
			name:       "zero offset is valid",
			target:     "/api/v1/posts/1/comments?offset=0",
			wantLimit:  defaultCommentListLimit,
			wantOffset: 0,
		},
		{
			name:    "non-numeric limit",
			target:  "/api/v1/posts/1/comments?limit=abc",
			wantErr: "invalid_limit",
		},
		{
			name:    "limit below minimum",
			target:  "/api/v1/posts/1/comments?limit=0",
			wantErr: "invalid_limit",
		},
		{
			name:    "negative limit",
			target:  "/api/v1/posts/1/comments?limit=-1",
			wantErr: "invalid_limit",
		},
		{
			name:    "limit above maximum",
			target:  "/api/v1/posts/1/comments?limit=51",
			wantErr: "invalid_limit",
		},
		{
			name:    "limit overflows int",
			target:  "/api/v1/posts/1/comments?limit=99999999999999999999",
			wantErr: "invalid_limit",
		},
		{
			name:    "non-numeric offset",
			target:  "/api/v1/posts/1/comments?offset=abc",
			wantErr: "invalid_offset",
		},
		{
			name:    "negative offset",
			target:  "/api/v1/posts/1/comments?offset=-1",
			wantErr: "invalid_offset",
		},
		{
			name:    "offset overflows int",
			target:  "/api/v1/posts/1/comments?offset=99999999999999999999",
			wantErr: "invalid_offset",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			limit, offset, errCode := parseCommentListPagination(
				httptest.NewRequest(http.MethodGet, tt.target, nil),
			)

			assert.Equal(t, tt.wantLimit, limit)
			assert.Equal(t, tt.wantOffset, offset)
			assert.Equal(t, tt.wantErr, errCode)
		})
	}
}
