package media

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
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

func TestUploadAvatar(t *testing.T) {
	t.Parallel()

	t.Run("uploads the file and decodes the identifiers", func(t *testing.T) {
		t.Parallel()

		var (
			captured     *http.Request
			capturedBody []byte
		)

		kit := newTestImageKit(roundTripFunc(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)

			captured = req
			capturedBody = body

			return newJSONResponse(
				http.StatusOK,
				`{"fileId":"file_123","url":"https://ik.imagekit.io/demo/avatars/ada.png"}`,
			), nil
		}))

		result, err := kit.UploadAvatar(t.Context(), "ada.png", []byte("png-bytes"))

		require.NoError(t, err)
		assert.Equal(t, UploadResult{
			FileID: "file_123",
			URL:    "https://ik.imagekit.io/demo/avatars/ada.png",
		}, result)

		require.NotNil(t, captured)
		assert.Equal(t, http.MethodPost, captured.Method)
		assert.Equal(t, imageKitUploadURL, captured.URL.String())

		user, password, ok := captured.BasicAuth()
		require.True(t, ok)
		assert.Equal(t, "test-private-key", user)
		assert.Empty(t, password)

		mediaType, params, err := mime.ParseMediaType(captured.Header.Get("Content-Type"))
		require.NoError(t, err)
		assert.Equal(t, "multipart/form-data", mediaType)

		form, err := multipart.NewReader(bytes.NewReader(capturedBody), params["boundary"]).
			ReadForm(1 << 20)
		require.NoError(t, err)

		t.Cleanup(func() { _ = form.RemoveAll() })

		assert.Equal(t, []string{"ada.png"}, form.Value["fileName"])
		assert.Equal(t, []string{avatarFolder}, form.Value["folder"])
		assert.Equal(t, []string{"true"}, form.Value["useUniqueFileName"])

		files := form.File["file"]
		require.Len(t, files, 1)
		assert.Equal(t, "ada.png", files[0].Filename)

		file, err := files[0].Open()
		require.NoError(t, err)

		defer file.Close()

		fileBody, err := io.ReadAll(file)
		require.NoError(t, err)
		assert.Equal(t, []byte("png-bytes"), fileBody)
	})

	t.Run("non-2xx response reports status and body", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return newJSONResponse(413, "quota exceeded"), nil
		}))

		_, err := kit.UploadAvatar(t.Context(), "ada.png", []byte("png-bytes"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "imagekit upload failed")
		assert.Contains(t, err.Error(), "status=413")
		assert.Contains(t, err.Error(), "quota exceeded")
	})

	t.Run("malformed JSON response is an error", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return newJSONResponse(http.StatusOK, "{not-json"), nil
		}))

		_, err := kit.UploadAvatar(t.Context(), "ada.png", []byte("png-bytes"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "decode imagekit upload response")
	})

	t.Run("response without identifiers is an error", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return newJSONResponse(http.StatusOK, `{"fileId":"file_123"}`), nil
		}))

		_, err := kit.UploadAvatar(t.Context(), "ada.png", []byte("png-bytes"))

		require.Error(t, err)
		assert.Equal(t, "media: imagekit upload response missing fileId or url", err.Error())
	})

	t.Run("transport failure is wrapped", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("network down")
		}))

		_, err := kit.UploadAvatar(t.Context(), "ada.png", []byte("png-bytes"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "imagekit request error")
		assert.Contains(t, err.Error(), "network down")
	})

	t.Run("body read failure is reported", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       failingReadCloser{},
			}, nil
		}))

		_, err := kit.UploadAvatar(t.Context(), "ada.png", []byte("png-bytes"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "read imagekit upload response error")
	})
}

func TestDeleteFile(t *testing.T) {
	t.Parallel()

	t.Run("sends an authenticated DELETE", func(t *testing.T) {
		t.Parallel()

		var captured *http.Request

		kit := newTestImageKit(roundTripFunc(func(req *http.Request) (*http.Response, error) {
			captured = req

			return newJSONResponse(http.StatusNoContent, ""), nil
		}))

		fileID := "file id/with?chars"

		require.NoError(t, kit.DeleteFile(t.Context(), fileID))

		require.NotNil(t, captured)
		assert.Equal(t, http.MethodDelete, captured.Method)
		assert.Equal(t, imageKitFilesURL+url.PathEscape(fileID), captured.URL.String())

		user, password, ok := captured.BasicAuth()
		require.True(t, ok)
		assert.Equal(t, "test-private-key", user)
		assert.Empty(t, password)
	})

	t.Run("missing file counts as deleted", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return newJSONResponse(http.StatusNotFound, "not found"), nil
		}))

		require.NoError(t, kit.DeleteFile(t.Context(), "file_404"))
	})

	t.Run("non-2xx response is an error", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return newJSONResponse(http.StatusInternalServerError, "storage down"), nil
		}))

		err := kit.DeleteFile(t.Context(), "file_500")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "imagekit delete failed")
		assert.Contains(t, err.Error(), "status=500")
		assert.Contains(t, err.Error(), "storage down")
	})

	t.Run("transport failure is wrapped", func(t *testing.T) {
		t.Parallel()

		kit := newTestImageKit(roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("network down")
		}))

		err := kit.DeleteFile(t.Context(), "file_1")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "imagekit request error")
		assert.Contains(t, err.Error(), "network down")
	})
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

// roundTripFunc lets a test intercept the ImageKit call without sockets.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestImageKit(transport http.RoundTripper) *ImageKit {
	return &ImageKit{
		privateKey: "test-private-key",
		client:     &http.Client{Transport: transport},
	}
}

func newJSONResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// failingReadCloser simulates a response body that dies mid-read.
type failingReadCloser struct{}

func (failingReadCloser) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}

func (failingReadCloser) Close() error {
	return nil
}
