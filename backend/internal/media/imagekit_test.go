package media

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewImageKit(t *testing.T) {
	// t.Setenv keeps this test sequential: it mutates process environment.
	t.Setenv("IMAGE_KIT_SECRET_KEY", "test-private-key")

	kit, err := NewImageKit()

	require.NoError(t, err)
	require.NotNil(t, kit)
	assert.Equal(t, "test-private-key", kit.privateKey)
	assert.Equal(t, 30*time.Second, kit.client.Timeout)
}

func TestNewImageKit_MissingKey(t *testing.T) {
	t.Setenv("IMAGE_KIT_SECRET_KEY", "")

	kit, err := NewImageKit()

	assert.Nil(t, kit)
	require.Error(t, err)
	assert.Equal(t, "media: IMAGE_KIT_SECRET_KEY is not set", err.Error())
}

func TestSnippet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want string
	}{
		{"empty body stays empty", "", ""},
		{"short body is returned as is", "imagekit said no", "imagekit said no"},
		{
			name: "body at the limit is returned as is",
			body: strings.Repeat("x", maxErrorBodyBytes),
			want: strings.Repeat("x", maxErrorBodyBytes),
		},
		{
			name: "body past the limit is truncated",
			body: strings.Repeat("x", maxErrorBodyBytes+1),
			want: strings.Repeat("x", maxErrorBodyBytes),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, snippet([]byte(tt.body)))
		})
	}
}
