// Package storage membungkus akses object storage (SeaweedFS) lewat API S3.
package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/KrizaFauzi/sentimen-property/backend/internal/config"
)

// Client adalah klien S3 untuk SeaweedFS.
type Client struct {
	s3 *s3.Client
}

// New membuat klien S3 dengan path-style addressing ke endpoint dari config.
func New(_ context.Context, cfg config.Config) (*Client, error) {
	client := s3.New(s3.Options{
		Region:       cfg.S3Region,
		BaseEndpoint: aws.String(cfg.S3Endpoint),
		UsePathStyle: true,
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.S3AccessKey, cfg.S3SecretKey, ""),
	})
	return &Client{s3: client}, nil
}

// EnsureBuckets membuat bucket yang belum ada; bucket yang sudah ada diabaikan.
func (c *Client) EnsureBuckets(ctx context.Context, names ...string) error {
	for _, name := range names {
		_, err := c.s3.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(name)})
		var owned *types.BucketAlreadyOwnedByYou
		var exists *types.BucketAlreadyExists
		if err != nil && !errors.As(err, &owned) && !errors.As(err, &exists) {
			return fmt.Errorf("create bucket %q: %w", name, err)
		}
	}
	return nil
}

// Ping memastikan storage bisa dijangkau dan kredensial valid.
func (c *Client) Ping(ctx context.Context) error {
	_, err := c.s3.ListBuckets(ctx, &s3.ListBucketsInput{})
	return err
}
