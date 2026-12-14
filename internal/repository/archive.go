package repository

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// ArchiveBucket holds deprecated artifact exports before PG purge (ADR-008).
const ArchiveBucket = "aes-archives"

// ArchiveExport is the JSON payload written to object storage.
type ArchiveExport struct {
	Artifact  Artifact          `json:"artifact"`
	Versions  []ArtifactVersion `json:"versions"`
	ArchivedAt time.Time        `json:"archived_at"`
}

// ArchiveStore exports deprecated artifacts to MinIO/S3.
type ArchiveStore struct {
	client *minio.Client
}

// NewArchiveStore connects to MinIO/S3 and ensures the bucket exists.
func NewArchiveStore(ctx context.Context, endpoint, accessKey, secretKey string, useSSL bool) (*ArchiveStore, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client: %w", err)
	}

	exists, err := client.BucketExists(ctx, ArchiveBucket)
	if err != nil {
		return nil, fmt.Errorf("check archive bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, ArchiveBucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create archive bucket: %w", err)
		}
	}
	return &ArchiveStore{client: client}, nil
}

// Export writes artifact JSON + versions + provenance to
// aes-archives/{artifact_id}/{timestamp}.json.
func (a *ArchiveStore) Export(ctx context.Context, store *Store, artifactID string) (string, error) {
	if a == nil || a.client == nil {
		return "", fmt.Errorf("archive store not configured")
	}
	artifact, err := store.Get(ctx, artifactID)
	if err != nil {
		return "", err
	}
	versions, err := store.VersionHistory(ctx, artifactID)
	if err != nil {
		return "", err
	}
	payload := ArchiveExport{
		Artifact:   artifact,
		Versions:   versions,
		ArchivedAt: time.Now().UTC(),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal archive export: %w", err)
	}
	ts := payload.ArchivedAt.Format("20060102T150405Z")
	key := fmt.Sprintf("%s/%s.json", artifactID, ts)
	_, err = a.client.PutObject(ctx, ArchiveBucket, key,
		bytes.NewReader(data), int64(len(data)),
		minio.PutObjectOptions{ContentType: "application/json"})
	if err != nil {
		return "", fmt.Errorf("put archive export: %w", err)
	}
	return key, nil
}

// ListKeys returns object keys under a prefix (test helper).
func (a *ArchiveStore) ListKeys(ctx context.Context, prefix string) ([]string, error) {
	ch := a.client.ListObjects(ctx, ArchiveBucket, minio.ListObjectsOptions{
		Prefix: prefix, Recursive: true,
	})
	var keys []string
	for obj := range ch {
		if obj.Err != nil {
			return nil, obj.Err
		}
		keys = append(keys, obj.Key)
	}
	return keys, nil
}

// Retrieve loads an archived export by object key (test helper).
func (a *ArchiveStore) Retrieve(ctx context.Context, key string) ([]byte, error) {
	obj, err := a.client.GetObject(ctx, ArchiveBucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get archive export: %w", err)
	}
	defer func() { _ = obj.Close() }()
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(obj); err != nil {
		return nil, fmt.Errorf("read archive export: %w", err)
	}
	return buf.Bytes(), nil
}
