package posts

import (
	"strings"
	"testing"

	"github.com/coderianx/Lattice/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeCreateNewPostReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		req      models.CreateNewPostReq
		expected models.CreateNewPostReq
	}{
		{
			name: "clean input is unchanged",
			req: models.CreateNewPostReq{
				Content: "hello lattice",
				Tags:    []string{"go", "intro"},
			},
			expected: models.CreateNewPostReq{
				Content: "hello lattice",
				Tags:    []string{"go", "intro"},
			},
		},
		{
			name: "surrounding whitespace is trimmed from content and tags",
			req: models.CreateNewPostReq{
				Content: "\t hello lattice \n",
				Tags:    []string{" go ", "\tintro\n"},
			},
			expected: models.CreateNewPostReq{
				Content: "hello lattice",
				Tags:    []string{"go", "intro"},
			},
		},
		{
			name: "inner whitespace survives",
			req: models.CreateNewPostReq{
				Content: "hello  lattice",
				Tags:    []string{"tag  one"},
			},
			expected: models.CreateNewPostReq{
				Content: "hello  lattice",
				Tags:    []string{"tag  one"},
			},
		},
		{
			name:     "nil tags stay nil",
			req:      models.CreateNewPostReq{Content: "hello", Tags: nil},
			expected: models.CreateNewPostReq{Content: "hello", Tags: nil},
		},
		{
			name:     "whitespace-only content becomes empty",
			req:      models.CreateNewPostReq{Content: "  ", Tags: []string{" x "}},
			expected: models.CreateNewPostReq{Content: "", Tags: []string{"x"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			normalizeCreateNewPostReq(&tt.req)

			assert.Equal(t, tt.expected, tt.req)
		})
	}
}

func TestValidateCreateNewPostReq(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		req     models.CreateNewPostReq
		wantErr string
	}{
		{
			name:    "valid with tags",
			req:     models.CreateNewPostReq{Content: "hello lattice", Tags: []string{"go", "intro"}},
			wantErr: "",
		},
		{
			name:    "valid without tags",
			req:     models.CreateNewPostReq{Content: "hello lattice"},
			wantErr: "",
		},
		{
			name:    "valid with an empty tags slice",
			req:     models.CreateNewPostReq{Content: "hello lattice", Tags: []string{}},
			wantErr: "",
		},
		{
			name:    "empty content",
			req:     models.CreateNewPostReq{Content: "", Tags: []string{"go"}},
			wantErr: "invalid_content",
		},
		{
			name:    "content at maximum length (1000)",
			req:     models.CreateNewPostReq{Content: strings.Repeat("x", 1000)},
			wantErr: "",
		},
		{
			name:    "content above maximum length",
			req:     models.CreateNewPostReq{Content: strings.Repeat("x", 1001)},
			wantErr: "invalid_content",
		},
		{
			name:    "multi-paragraph content stays valid",
			req:     models.CreateNewPostReq{Content: "first\n\nsecond\n\nthird"},
			wantErr: "",
		},
		{
			name:    "ten tags are allowed",
			req:     models.CreateNewPostReq{Content: "hello", Tags: strings.Split("a b c d e f g h i j", " ")},
			wantErr: "",
		},
		{
			name:    "eleven tags are rejected",
			req:     models.CreateNewPostReq{Content: "hello", Tags: strings.Split("a b c d e f g h i j k", " ")},
			wantErr: "invalid_tag",
		},
		{
			name:    "empty tag after normalization is rejected",
			req:     models.CreateNewPostReq{Content: "hello", Tags: []string{""}},
			wantErr: "invalid_tag",
		},
		{
			name:    "tag above maximum length",
			req:     models.CreateNewPostReq{Content: "hello", Tags: []string{strings.Repeat("x", 33)}},
			wantErr: "invalid_tag",
		},
		{
			name:    "tag at maximum length (32)",
			req:     models.CreateNewPostReq{Content: "hello", Tags: []string{strings.Repeat("x", 32)}},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateCreateNewPostReq(&tt.req)

			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
		})
	}
}

func FuzzNormalizeCreateNewPostReq(f *testing.F) {
	f.Add(" content ", " tag ")
	f.Add("", "")

	f.Fuzz(func(t *testing.T, content, tag string) {
		req := models.CreateNewPostReq{Content: content, Tags: []string{tag}}

		normalizeCreateNewPostReq(&req)

		if req.Content != strings.TrimSpace(content) {
			t.Fatalf("Content = %q, want %q", req.Content, strings.TrimSpace(content))
		}

		if len(req.Tags) != 1 {
			t.Fatalf("Tags length = %d, want 1", len(req.Tags))
		}

		if req.Tags[0] != strings.TrimSpace(tag) {
			t.Fatalf("Tags[0] = %q, want %q", req.Tags[0], strings.TrimSpace(tag))
		}
	})
}

func FuzzValidateCreateNewPostReq(f *testing.F) {
	f.Add("hello lattice", "go")
	f.Add("", "")

	f.Fuzz(func(t *testing.T, content, tag string) {
		err := validateCreateNewPostReq(&models.CreateNewPostReq{
			Content: content,
			Tags:    []string{tag},
		})

		if err == nil {
			if len(content) == 0 || len(content) > maxPostContentLength {
				t.Fatalf("accepted content of length %d", len(content))
			}

			if len(tag) == 0 || len(tag) > maxPostTagLength {
				t.Fatalf("accepted tag %q", tag)
			}

			return
		}

		switch err.Error() {
		case "invalid_content", "invalid_tag":
		default:
			t.Fatalf("unknown error code %q", err.Error())
		}
	})
}
