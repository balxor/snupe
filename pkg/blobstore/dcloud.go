package blobstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// metaSHA256 is the object metadata key holding the content digest.
const metaSHA256 = "sha256"

// dcloud stores blobs in an S3-compatible DCloud bucket.
type dcloud struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
	max     int64
}

func newDCloud(_ context.Context, cfg Config) (*dcloud, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, errors.New("blobstore: dcloud mode needs SNUPE_S3_ENDPOINT, SNUPE_S3_BUCKET, SNUPE_S3_ACCESS_KEY and SNUPE_S3_SECRET_KEY")
	}
	client := s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(cfg.Endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		UsePathStyle: true,
		// Checksums are computed by this package (SHA-256 metadata); do not
		// require trailing checksums the endpoint may not support.
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &dcloud{client: client, presign: s3.NewPresignClient(client), bucket: cfg.Bucket, max: cfg.MaxBytes}, nil
}

// Put spools the body to a temporary file first: the size limit and the
// SHA-256 are known before anything reaches the bucket, so a rejected write
// leaves no object behind.
func (d *dcloud) Put(ctx context.Context, key string, r io.Reader) (Object, error) {
	if err := authorize(ctx, key); err != nil {
		return Object{}, err
	}
	tmp, err := os.CreateTemp("", "blobstore-*")
	if err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	defer func() { _ = tmp.Close(); _ = os.Remove(tmp.Name()) }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), &limitReader{r: r, max: d.max})
	if err != nil {
		if errors.Is(err, ErrTooLarge) {
			return Object{}, ErrTooLarge
		}
		return Object{}, fmt.Errorf("blobstore: read body: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	_, err = d.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(d.bucket),
		Key:           aws.String(key),
		Body:          tmp,
		ContentLength: aws.Int64(n),
		Metadata:      map[string]string{metaSHA256: sum},
	})
	if err != nil {
		return Object{}, fmt.Errorf("blobstore: put %s: %w", key, err)
	}
	return Object{Key: key, Size: n, SHA256: sum}, nil
}

func (d *dcloud) Stat(ctx context.Context, key string) (Object, error) {
	if err := authorize(ctx, key); err != nil {
		return Object{}, err
	}
	out, err := d.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(d.bucket), Key: aws.String(key)})
	if err != nil {
		return Object{}, mapErr(key, err)
	}
	return Object{Key: key, Size: aws.ToInt64(out.ContentLength), SHA256: out.Metadata[metaSHA256]}, nil
}

func (d *dcloud) Get(ctx context.Context, key string) (io.ReadCloser, Object, error) {
	if err := authorize(ctx, key); err != nil {
		return nil, Object{}, err
	}
	out, err := d.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(d.bucket), Key: aws.String(key)})
	if err != nil {
		return nil, Object{}, mapErr(key, err)
	}
	return out.Body, Object{Key: key, Size: aws.ToInt64(out.ContentLength), SHA256: out.Metadata[metaSHA256]}, nil
}

func (d *dcloud) Delete(ctx context.Context, key string) error {
	if err := authorize(ctx, key); err != nil {
		return err
	}
	_, err := d.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(d.bucket), Key: aws.String(key)})
	if err != nil {
		if errors.Is(mapErr(key, err), ErrNotFound) {
			return nil
		}
		return fmt.Errorf("blobstore: delete %s: %w", key, err)
	}
	return nil
}

func (d *dcloud) PresignPut(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if err := authorize(ctx, key); err != nil {
		return "", err
	}
	if ttl <= 0 || ttl > MaxPresignTTL {
		ttl = MaxPresignTTL
	}
	req, err := d.presign.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(d.bucket), Key: aws.String(key)},
		s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("blobstore: presign %s: %w", key, err)
	}
	return req.URL, nil
}

func mapErr(key string, err error) error {
	var nsk *types.NoSuchKey
	var nf *types.NotFound
	if errors.As(err, &nsk) || errors.As(err, &nf) {
		return ErrNotFound
	}
	var api smithy.APIError
	if errors.As(err, &api) && (api.ErrorCode() == "NotFound" || api.ErrorCode() == "NoSuchKey") {
		return ErrNotFound
	}
	return fmt.Errorf("blobstore: %s: %w", key, err)
}
