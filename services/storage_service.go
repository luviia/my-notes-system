package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type ObjectStorage interface {
	PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error
	GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error)
	DeleteObject(ctx context.Context, objectKey string) error
}

var storage ObjectStorage

func InitObjectStorage() error {
	backend := strings.ToLower(strings.TrimSpace(os.Getenv("STORAGE_BACKEND")))
	if backend == "" {
		if os.Getenv("MINIO_ENDPOINT") != "" {
			backend = "minio"
		} else {
			backend = "local"
		}
	}

	switch backend {
	case "minio", "s3":
		client, err := newMinIOStorage()
		if err != nil {
			return err
		}
		storage = client
	case "local":
		client, err := newLocalStorage()
		if err != nil {
			return err
		}
		storage = client
	default:
		return fmt.Errorf("unsupported storage backend: %s", backend)
	}

	return nil
}

func PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	if storage == nil {
		if err := InitObjectStorage(); err != nil {
			return err
		}
	}
	return storage.PutObject(ctx, objectKey, reader, size, contentType)
}

func GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	if storage == nil {
		if err := InitObjectStorage(); err != nil {
			return nil, err
		}
	}
	return storage.GetObject(ctx, objectKey)
}

func DeleteObject(ctx context.Context, objectKey string) error {
	if storage == nil {
		if err := InitObjectStorage(); err != nil {
			return err
		}
	}
	return storage.DeleteObject(ctx, objectKey)
}

type minIOStorage struct {
	client *minio.Client
	bucket string
}

func newMinIOStorage() (*minIOStorage, error) {
	endpoint := getenv("MINIO_ENDPOINT", "127.0.0.1:9000")
	accessKey := getenv("MINIO_ACCESS_KEY", "minioadmin")
	secretKey := getenv("MINIO_SECRET_KEY", "minioadmin")
	bucket := getenv("MINIO_BUCKET", "my-notes-assets")
	useSSL, err := strconv.ParseBool(getenv("MINIO_USE_SSL", "false"))
	if err != nil {
		return nil, fmt.Errorf("invalid MINIO_USE_SSL: %w", err)
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, err
		}
	}

	return &minIOStorage{client: client, bucket: bucket}, nil
}

func (s *minIOStorage) PutObject(ctx context.Context, objectKey string, reader io.Reader, size int64, contentType string) error {
	_, err := s.client.PutObject(ctx, s.bucket, objectKey, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (s *minIOStorage) GetObject(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	if _, err := object.Stat(); err != nil {
		_ = object.Close()
		return nil, err
	}
	return object, nil
}

func (s *minIOStorage) DeleteObject(ctx context.Context, objectKey string) error {
	return s.client.RemoveObject(ctx, s.bucket, objectKey, minio.RemoveObjectOptions{})
}

type localStorage struct {
	root string
}

func newLocalStorage() (*localStorage, error) {
	root := getenv("LOCAL_STORAGE_ROOT", "uploads/assets")
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	return &localStorage{root: root}, nil
}

func (s *localStorage) PutObject(_ context.Context, objectKey string, reader io.Reader, _ int64, _ string) error {
	target, err := s.safePath(objectKey)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return err
	}

	file, err := os.Create(target)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, reader)
	return err
}

func (s *localStorage) GetObject(_ context.Context, objectKey string) (io.ReadCloser, error) {
	target, err := s.safePath(objectKey)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

func (s *localStorage) DeleteObject(_ context.Context, objectKey string) error {
	target, err := s.safePath(objectKey)
	if err != nil {
		return err
	}
	err = os.Remove(target)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *localStorage) safePath(objectKey string) (string, error) {
	cleanKey := strings.TrimPrefix(path.Clean("/"+objectKey), "/")
	if cleanKey == "." || cleanKey == "" {
		return "", fmt.Errorf("invalid object key")
	}

	rootAbs, err := filepath.Abs(s.root)
	if err != nil {
		return "", err
	}
	targetAbs, err := filepath.Abs(filepath.Join(rootAbs, filepath.FromSlash(cleanKey)))
	if err != nil {
		return "", err
	}

	if targetAbs != rootAbs && !strings.HasPrefix(targetAbs, rootAbs+string(os.PathSeparator)) {
		return "", fmt.Errorf("invalid object key")
	}

	return targetAbs, nil
}

func getenv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
