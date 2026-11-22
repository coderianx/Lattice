package users

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteUploadError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		err         error
		wantErrCode string
	}{
		{
			name:        "body over the limit reports file_too_large",
			err:         &http.MaxBytesError{Limit: maxAvatarBytes},
			wantErrCode: "file_too_large",
		},
		{
			name:        "any other form error reports invalid_file",
			err:         errors.New("http: no such file"),
			wantErrCode: "invalid_file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()

			writeUploadError(rec, tt.err)

			assert.Equal(t, 400, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

			var body map[string]any

			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantErrCode, body["error"])
		})
	}
}

func TestIsAllowedImage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		data  []byte
		allow bool
	}{
		{
			name:  "jpeg signature",
			data:  append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 16)...),
			allow: true,
		},
		{
			name:  "png signature",
			data:  append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 16)...),
			allow: true,
		},
		{
			name:  "webp signature",
			data:  append([]byte("RIFF\x00\x00\x00\x00WEBP"), make([]byte, 16)...),
			allow: true,
		},
		{
			name:  "gif is not accepted",
			data:  append([]byte("GIF89a"), make([]byte, 16)...),
			allow: false,
		},
		{
			name:  "plain text is not an image",
			data:  []byte("definitely not an image"),
			allow: false,
		},
		{
			name:  "empty data is not an image",
			data:  []byte{},
			allow: false,
		},
		{
			name:  "binary garbage is not an image",
			data:  []byte{0x00, 0x01, 0x02, 0x03},
			allow: false,
		},
		{
			name:  "image header in a large payload is sniffed from the first bytes",
			data:  append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 1024)...),
			allow: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.allow, isAllowedImage(tt.data))
		})
	}
}
