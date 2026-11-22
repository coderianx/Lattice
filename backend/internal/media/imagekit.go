// Package media stores and manages user files on ImageKit.io through its
// REST API, authenticated with the private API key from the environment.
package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"time"
)

const (
	imageKitUploadURL = "https://upload.imagekit.io/api/v1/files/upload"
	imageKitFilesURL  = "https://api.imagekit.io/v1/files/"

	avatarFolder = "/avatars"

	maxErrorBodyBytes = 300
)

// ImageKit uploads files to ImageKit.io using the private API key.
type ImageKit struct {
	privateKey string
	client     *http.Client
}

// UploadResult holds the fields of an ImageKit upload response that the API
// stores and returns to clients.
type UploadResult struct {
	// FileID is the ImageKit identifier of the stored file; keep it to
	// address the file for later deletion.
	FileID string
	// URL is the public delivery URL of the stored file.
	URL string
}

// NewImageKit builds a client from IMAGE_KIT_SECRET_KEY.
func NewImageKit() (*ImageKit, error) {
	privateKey := os.Getenv("IMAGE_KIT_SECRET_KEY")

	if len(privateKey) == 0 {
		return nil, errors.New("media: IMAGE_KIT_SECRET_KEY is not set")
	}

	return &ImageKit{
		privateKey: privateKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// UploadAvatar stores data in the avatars folder and returns its ImageKit id
// and public URL.
func (k *ImageKit) UploadAvatar(
	ctx context.Context,
	fileName string,
	data []byte,
) (UploadResult, error) {
	var body bytes.Buffer

	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", fileName)

	if err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: build imagekit upload form error: %w",
			err,
		)
	}

	if _, err := part.Write(data); err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: write imagekit upload body error: %w",
			err,
		)
	}

	if err := writer.WriteField("fileName", fileName); err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: write imagekit file name error: %w",
			err,
		)
	}

	if err := writer.WriteField("folder", avatarFolder); err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: write imagekit folder error: %w",
			err,
		)
	}

	if err := writer.WriteField("useUniqueFileName", "true"); err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: write imagekit unique flag error: %w",
			err,
		)
	}

	if err := writer.Close(); err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: close imagekit upload form error: %w",
			err,
		)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		imageKitUploadURL,
		&body,
	)

	if err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: build imagekit upload request error: %w",
			err,
		)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.SetBasicAuth(k.privateKey, "")

	resp, err := k.do(req)

	if err != nil {
		return UploadResult{}, err
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	if err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: read imagekit upload response error: %w",
			err,
		)
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return UploadResult{}, fmt.Errorf(
			"media: imagekit upload failed: status=%d body=%s",
			resp.StatusCode,
			snippet(respBody),
		)
	}

	var parsed struct {
		FileID string `json:"fileId"`
		URL    string `json:"url"`
	}

	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return UploadResult{}, fmt.Errorf(
			"media: decode imagekit upload response error: %w",
			err,
		)
	}

	if len(parsed.FileID) == 0 || len(parsed.URL) == 0 {
		return UploadResult{}, errors.New(
			"media: imagekit upload response missing fileId or url",
		)
	}

	return UploadResult{
		FileID: parsed.FileID,
		URL:    parsed.URL,
	}, nil
}

// DeleteFile removes a file from ImageKit. A missing file counts as deleted.
func (k *ImageKit) DeleteFile(
	ctx context.Context,
	fileID string,
) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		imageKitFilesURL+url.PathEscape(fileID),
		nil,
	)

	if err != nil {
		return fmt.Errorf(
			"media: build imagekit delete request error: %w",
			err,
		)
	}

	req.SetBasicAuth(k.privateKey, "")

	resp, err := k.do(req)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

		return fmt.Errorf(
			"media: imagekit delete failed: status=%d body=%s",
			resp.StatusCode,
			snippet(respBody),
		)
	}

	return nil
}

func (k *ImageKit) do(req *http.Request) (*http.Response, error) {
	resp, err := k.client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("media: imagekit request error: %w", err)
	}

	return resp, nil
}

func snippet(body []byte) string {
	if len(body) > maxErrorBodyBytes {
		return string(body[:maxErrorBodyBytes])
	}

	return string(body)
}
