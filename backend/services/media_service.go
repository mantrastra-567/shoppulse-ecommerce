package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/mantrastra-567/shoppulse-ecommerce/config"
)

type UploadOptions struct {
	Folder string
	Width  int
	Height int
}

type UploadResult struct {
	URL      string `json:"url"`
	Provider string `json:"provider"`
}

type MediaAdapter interface {
	Name() string
	Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader, opts UploadOptions) (*UploadResult, error)
}

var allowedMimeTypes = map[string]string{
	"image/jpeg":    ".jpg",
	"image/png":     ".png",
	"image/webp":    ".webp",
	"image/svg+xml": ".svg",
}

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type ConfigError struct {
	Message string
}

func (e *ConfigError) Error() string { return e.Message }

func ValidateImageUpload(file multipart.File, header *multipart.FileHeader) (string, error) {
	if file == nil || header == nil {
		return "", &ValidationError{Message: "Invalid upload payload"}
	}
	if header.Size > 10<<20 {
		return "", &ValidationError{Message: "Image exceeds 10MB limit"}
	}
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	_, _ = file.Seek(0, io.SeekStart)
	detected := http.DetectContentType(buf[:n])
	if ext, ok := allowedMimeTypes[detected]; ok {
		return ext, nil
	}
	if strings.HasSuffix(strings.ToLower(header.Filename), ".svg") && strings.Contains(string(buf[:n]), "<svg") {
		return ".svg", nil
	}
	return "", &ValidationError{Message: "Unsupported file type; allowed: JPEG, PNG, WebP, SVG"}
}

type LocalMediaAdapter struct {
	UploadDir string
	BaseURL   string
}

func (a *LocalMediaAdapter) Name() string { return "local" }

func (a *LocalMediaAdapter) Upload(_ context.Context, file multipart.File, header *multipart.FileHeader, _ UploadOptions) (*UploadResult, error) {
	ext, err := ValidateImageUpload(file, header)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(a.UploadDir, 0755); err != nil {
		return nil, err
	}
	_, _ = file.Seek(0, io.SeekStart)
	var b [8]byte
	_, _ = rand.Read(b[:])
	filename := fmt.Sprintf("%d-%s%s", time.Now().UnixMilli(), hex.EncodeToString(b[:]), ext)
	destPath := filepath.Join(a.UploadDir, filename)
	dst, err := os.Create(destPath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		return nil, err
	}
	return &UploadResult{
		URL:      strings.TrimRight(a.BaseURL, "/") + "/uploads/" + filename,
		Provider: "local",
	}, nil
}

type CloudinaryMediaAdapter struct {
	CloudName string
	APIKey    string
	APISecret string
}

func (a *CloudinaryMediaAdapter) Name() string { return "cloudinary" }

func (a *CloudinaryMediaAdapter) Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader, opts UploadOptions) (*UploadResult, error) {
	if _, err := ValidateImageUpload(file, header); err != nil {
		return nil, err
	}
	if a.CloudName == "" || a.APIKey == "" || a.APISecret == "" || strings.HasPrefix(a.CloudName, "your_") {
		return nil, &ConfigError{Message: "Cloudinary credentials are not configured. Set MEDIA_PROVIDER=local or supply sandbox credentials in backend/.env"}
	}
	cld, err := cloudinary.NewFromParams(a.CloudName, a.APIKey, a.APISecret)
	if err != nil {
		return nil, err
	}
	folder := opts.Folder
	if folder == "" {
		folder = "shoppulse-ecommerce"
	}
	params := uploader.UploadParams{Folder: folder}
	if opts.Width > 0 && opts.Height > 0 {
		params.Transformation = fmt.Sprintf("w_%d,h_%d,c_fill,q_auto", opts.Width, opts.Height)
	}
	_, _ = file.Seek(0, io.SeekStart)
	res, err := cld.Upload.Upload(ctx, file, params)
	if err != nil {
		return nil, err
	}
	return &UploadResult{URL: res.SecureURL, Provider: "cloudinary"}, nil
}

func NewMediaAdapter() MediaAdapter {
	cfg := config.AppConfig
	if cfg.MediaProvider == "cloudinary" {
		return &CloudinaryMediaAdapter{
			CloudName: cfg.CloudinaryName,
			APIKey:    cfg.CloudinaryKey,
			APISecret: cfg.CloudinarySecret,
		}
	}
	return &LocalMediaAdapter{
		UploadDir: "uploads",
		BaseURL:   cfg.PublicBaseURL,
	}
}