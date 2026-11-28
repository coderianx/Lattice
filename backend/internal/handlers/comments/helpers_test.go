package comments

import (
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeCreateNewCommentReq(t *testing.T) {
	t.Parallel()

	parentID := int64(42)

	tests := []struct {
		name     string
		req      models.CreateNewCommentReq
		expected models.CreateNewCommentReq
	}{
		{
			name: "clean input is unchanged",
			req: models.CreateNewCommentReq{
				Content: "hello lattice",
			},
			expected: models.CreateNewCommentReq{
				Content: "hello lattice",
			},
		},
		{
			name: "surrounding whitespace is trimmed from content",
			req: models.CreateNewCommentReq{
				Content: "\t hello lattice \n",
			},
			expected: models.CreateNewCommentReq{
				Content: "hello lattice",
			},
		},
		{
			name: "inner whitespace survives",
			req: models.CreateNewCommentReq{
				Content: "hello  lattice",
			},
			expected: models.CreateNewCommentReq{
				Content: "hello  lattice",
			},
		},
		{
			name: "parent comment id is untouched",
			req: models.CreateNewCommentReq{
				Content:         "  hello lattice  ",
				ParentCommentID: &parentID,
			},
			expected: models.CreateNewCommentReq{
				Content:         "hello lattice",
				ParentCommentID: &parentID,
			},
		},
		{
			name:     "whitespace-only content becomes empty",
			req:      models.CreateNewCommentReq{Content: "  "},
			expected: models.CreateNewCommentReq{Content: ""},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			normalizeCreateNewCommentReq(&tt.req)

			assert.Equal(t, tt.expected, tt.req)
		})
	}
}

func TestValidateCreateNewCommentReq(t *testing.T) {
	t.Parallel()

	parentID := int64(42)
	zeroID := int64(0)
	negativeID := int64(-5)

	tests := []struct {
		name    string
		req     models.CreateNewCommentReq
		wantErr string
	}{
		{
			name:    "valid root comment",
			req:     models.CreateNewCommentReq{Content: "hello lattice"},
			wantErr: "",
		},
		{
			name: "valid reply",
			req: models.CreateNewCommentReq{
				Content:         "hello lattice",
				ParentCommentID: &parentID,
			},
			wantErr: "",
		},
		{
			name:    "empty content",
			req:     models.CreateNewCommentReq{Content: ""},
			wantErr: "invalid_content",
		},
		{
			name:    "content at maximum length (1000)",
			req:     models.CreateNewCommentReq{Content: strings.Repeat("x", 1000)},
			wantErr: "",
		},
		{
			name:    "content above maximum length",
			req:     models.CreateNewCommentReq{Content: strings.Repeat("x", 1001)},
			wantErr: "invalid_content",
		},
		{
			name: "zero parent comment id",
			req: models.CreateNewCommentReq{
				Content:         "hello",
				ParentCommentID: &zeroID,
			},
			wantErr: "invalid_parent_comment_id",
		},
		{
			name: "negative parent comment id",
			req: models.CreateNewCommentReq{
				Content:         "hello",
				ParentCommentID: &negativeID,
			},
			wantErr: "invalid_parent_comment_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateCreateNewCommentReq(&tt.req)

			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
		})
	}
}

func FuzzNormalizeCreateNewCommentReq(f *testing.F) {
	f.Add(" content ")
	f.Add("")

	f.Fuzz(func(t *testing.T, content string) {
		req := models.CreateNewCommentReq{Content: content}

		normalizeCreateNewCommentReq(&req)

		if req.Content != strings.TrimSpace(content) {
			t.Fatalf("Content = %q, want %q", req.Content, strings.TrimSpace(content))
		}

		if req.ParentCommentID != nil {
			t.Fatalf("ParentCommentID = %v, want nil", *req.ParentCommentID)
		}
	})
}

func FuzzValidateCreateNewCommentReq(f *testing.F) {
	f.Add("hello lattice")
	f.Add("")

	f.Fuzz(func(t *testing.T, content string) {
		err := validateCreateNewCommentReq(&models.CreateNewCommentReq{
			Content: content,
		})

		if err == nil {
			if len(content) == 0 || len(content) > maxCommentContentLength {
				t.Fatalf("accepted content of length %d", len(content))
			}

			return
		}

		switch err.Error() {
		case "invalid_content", "invalid_parent_comment_id":
		default:
			t.Fatalf("unknown error code %q", err.Error())
		}
	})
}
