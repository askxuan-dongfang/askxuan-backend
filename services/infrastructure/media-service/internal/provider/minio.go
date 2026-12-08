package provider

import (
	"context"
	"io"
	"strings"

	"github.com/askxuan/media-service/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIOProvider struct {
	client *minio.Client
	bucket string
}

func NewMinIOProvider(c config.MinIOConf) (*MinIOProvider, error) {
	region := c.Region
	if region == "" {
		region = "us-east-1"
	}
	client, err := minio.New(c.Endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""), Secure: c.UseSSL, Region: region,
	})
	if err != nil {
		return nil, err
	}
	p := &MinIOProvider{client: client, bucket: c.Bucket}
	for _, bucket := range []string{c.Bucket, c.Bucket + "-private"} {
		if err := p.ensureBucket(context.Background(), bucket); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// Older releases can reinstate their bucket's public policy during rollback.
func (p *MinIOProvider) bucketFor(key string) string {
	if strings.HasPrefix(strings.TrimPrefix(key, "incoming/"), "private/") {
		return p.bucket + "-private"
	}
	return p.bucket
}

func (p *MinIOProvider) Name() string { return "local_minio" }

func (p *MinIOProvider) Put(ctx context.Context, key string, r io.Reader, size int64, mime string) error {
	_, err := p.client.PutObject(ctx, p.bucketFor(key), key, r, size, minio.PutObjectOptions{ContentType: mime})
	return err
}
func (p *MinIOProvider) Open(ctx context.Context, key, etag string) (io.ReadSeekCloser, error) {
	opts := minio.GetObjectOptions{}
	if etag != "" {
		if err := opts.SetMatchETag(etag); err != nil {
			return nil, err
		}
	}
	return p.client.GetObject(ctx, p.bucketFor(key), key, opts)
}
func (p *MinIOProvider) Copy(ctx context.Context, src, dst, etag string) error {
	_, err := p.client.CopyObject(ctx, minio.CopyDestOptions{Bucket: p.bucketFor(dst), Object: dst}, minio.CopySrcOptions{Bucket: p.bucketFor(src), Object: src, MatchETag: etag})
	return err
}
func (p *MinIOProvider) Remove(ctx context.Context, key string) error {
	return p.client.RemoveObject(ctx, p.bucketFor(key), key, minio.RemoveObjectOptions{})
}

func (p *MinIOProvider) Stat(ctx context.Context, objectName string) (ObjectInfo, error) {
	info, err := p.client.StatObject(ctx, p.bucketFor(objectName), objectName, minio.StatObjectOptions{})
	if err != nil {
		return ObjectInfo{}, err
	}
	return ObjectInfo{Size: info.Size, ContentType: info.ContentType, ETag: info.ETag}, nil
}

func (p *MinIOProvider) ensureBucket(ctx context.Context, bucket string) error {
	exists, err := p.client.BucketExists(ctx, bucket)
	if err != nil {
		return err
	}
	if !exists {
		if err := p.client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return err
		}
	}
	return p.client.SetBucketPolicy(ctx, bucket, "")
}
