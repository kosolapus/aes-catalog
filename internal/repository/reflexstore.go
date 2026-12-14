package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// ReflexBucket holds compiled reflex code, keyed by content hash (ADR-005).
const ReflexBucket = "aes-reflexes"

// ErrReflexNotFound is returned when no object exists for a hash.
var ErrReflexNotFound = errors.New("reflex code not found")

// ReflexStore keeps reflex source code in S3-compatible object storage.
type ReflexStore struct {
	client *minio.Client
}

// NewReflexStore connects to MinIO/S3 and ensures the bucket exists.
func NewReflexStore(ctx context.Context, endpoint, accessKey, secretKey string, useSSL bool) (*ReflexStore, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	exists, err := client.BucketExists(ctx, ReflexBucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, ReflexBucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket: %w", err)
		}
	}
	return &ReflexStore{client: client}, nil
}

// Store saves code under its content hash and returns the object key.
func (r *ReflexStore) Store(ctx context.Context, contentHash string, code []byte) (string, error) {
	key := contentHash + ".tar.gz"
	_, err := r.client.PutObject(ctx, ReflexBucket, key,
		bytes.NewReader(code), int64(len(code)),
		minio.PutObjectOptions{ContentType: "application/gzip"})
	if err != nil {
		return "", fmt.Errorf("put reflex code: %w", err)
	}
	return key, nil
}

// Retrieve loads code by content hash.
func (r *ReflexStore) Retrieve(ctx context.Context, contentHash string) ([]byte, error) {
	key := contentHash + ".tar.gz"
	obj, err := r.client.GetObject(ctx, ReflexBucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get reflex code: %w", err)
	}
	defer func() { _ = obj.Close() }()

	data, err := io.ReadAll(obj)
	if err != nil {
		var mErr minio.ErrorResponse
		if errors.As(err, &mErr) && mErr.Code == "NoSuchKey" {
			return nil, ErrReflexNotFound
		}
		return nil, fmt.Errorf("read reflex code: %w", err)
	}
	return data, nil
}
