// Package blobstore is the only way Snupe services read and write blobs
// (ADR-0009). Two drivers, selected by SNUPE_BLOBSTORE_MODE:
//
//   - ephemeral: files in a local directory (a pod emptyDir); nothing outlives
//     the pod. Current deployment.
//   - dcloud: S3-compatible DCloud object storage. Target production.
//
// Keys are always tenants/<tenant>/<kind>/<id>/<name>. They are built from
// the tenant in the context (pkg/platform/tenant); callers never pass a
// tenant ID, and a store refuses keys of a tenant other than the caller's.
package blobstore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/balxor/snupe/pkg/platform/config"
	"github.com/balxor/snupe/pkg/platform/tenant"
)

// Errors returned by every driver.
var (
	ErrNotFound     = errors.New("blobstore: object not found")
	ErrTooLarge     = errors.New("blobstore: object exceeds maximum size")
	ErrForbidden    = errors.New("blobstore: key belongs to another tenant")
	ErrBadKey       = errors.New("blobstore: invalid key")
	ErrNotSupported = errors.New("blobstore: not supported in this mode")
)

// Modes.
const (
	ModeEphemeral = "ephemeral"
	ModeDCloud    = "dcloud"
)

// Kind is the first path element under the tenant (storage-and-queue.md).
type Kind string

// Kinds of blob.
const (
	KindScans   Kind = "scans"
	KindSBOM    Kind = "sbom"
	KindReports Kind = "reports"
	KindCPG     Kind = "cpg"
)

// MaxPresignTTL is the longest validity of a pre-signed URL.
const MaxPresignTTL = 30 * time.Minute

// Object describes a stored blob.
type Object struct {
	Key    string
	Size   int64
	SHA256 string // hex
}

// Store is implemented by both drivers.
type Store interface {
	// Put streams r into key. The write is all or nothing: on error,
	// including ErrTooLarge, no object remains.
	Put(ctx context.Context, key string, r io.Reader) (Object, error)
	// Get opens key for reading. The caller closes the reader.
	Get(ctx context.Context, key string) (io.ReadCloser, Object, error)
	// Stat returns metadata of key.
	Stat(ctx context.Context, key string) (Object, error)
	// Delete removes key. Deleting a missing key is not an error.
	Delete(ctx context.Context, key string) error
	// PresignPut returns a URL that accepts one PUT of key until ttl expires
	// (at most MaxPresignTTL). ErrNotSupported in ephemeral mode.
	PresignPut(ctx context.Context, key string, ttl time.Duration) (string, error)
}

// Config is read from the environment with config.Load.
type Config struct {
	Mode string `env:"SNUPE_BLOBSTORE_MODE" default:"ephemeral"`
	// Maximum object size in bytes (default 200 MB, the SARIF upload limit).
	MaxBytes int64 `env:"SNUPE_BLOBSTORE_MAX_BYTES" default:"209715200"`
	// ephemeral: directory of the pod emptyDir.
	Dir string `env:"SNUPE_BLOBSTORE_DIR" default:"/tmp/snupe-blobs"`
	// dcloud: S3-compatible endpoint, bucket and credentials.
	Endpoint  string `env:"SNUPE_S3_ENDPOINT"`
	Region    string `env:"SNUPE_S3_REGION" default:"us-east-1"`
	Bucket    string `env:"SNUPE_S3_BUCKET"`
	AccessKey string `env:"SNUPE_S3_ACCESS_KEY"`
	SecretKey string `env:"SNUPE_S3_SECRET_KEY"`
}

// LoadConfig reads Config from the environment.
func LoadConfig() (Config, error) {
	var c Config
	err := config.Load(&c)
	return c, err
}

// New returns the driver for cfg.Mode.
func New(ctx context.Context, cfg Config) (Store, error) {
	if cfg.MaxBytes <= 0 {
		cfg.MaxBytes = 200 << 20
	}
	switch cfg.Mode {
	case ModeEphemeral:
		return newEphemeral(cfg)
	case ModeDCloud:
		return newDCloud(ctx, cfg)
	default:
		return nil, fmt.Errorf("blobstore: unknown mode %q (want %s or %s)", cfg.Mode, ModeEphemeral, ModeDCloud)
	}
}

// Key builds tenants/<tenant>/<kind>/<id>/<name> for the tenant in ctx.
// name may contain "/" for nested files (for example "src/app/main.go").
func Key(ctx context.Context, kind Kind, id, name string) (string, error) {
	t, err := tenant.FromContext(ctx)
	if err != nil {
		return "", err
	}
	switch kind {
	case KindScans, KindSBOM, KindReports, KindCPG:
	default:
		return "", fmt.Errorf("%w: kind %q", ErrBadKey, kind)
	}
	if err := validSegment(id); err != nil || strings.Contains(id, "/") {
		return "", fmt.Errorf("%w: id %q", ErrBadKey, id)
	}
	if err := validName(name); err != nil {
		return "", err
	}
	return "tenants/" + t.String() + "/" + string(kind) + "/" + id + "/" + name, nil
}

// authorize checks that key is well formed and belongs to the tenant in ctx.
func authorize(ctx context.Context, key string) error {
	t, err := tenant.FromContext(ctx)
	if err != nil {
		return err
	}
	parts := strings.SplitN(key, "/", 5)
	if len(parts) != 5 || parts[0] != "tenants" {
		return fmt.Errorf("%w: %q", ErrBadKey, key)
	}
	if parts[1] != t.String() {
		return ErrForbidden
	}
	if _, err := Key(ctx, Kind(parts[2]), parts[3], parts[4]); err != nil {
		return err
	}
	return nil
}

func validName(name string) error {
	if name == "" || strings.HasPrefix(name, "/") || strings.HasSuffix(name, "/") || strings.Contains(name, "//") {
		return fmt.Errorf("%w: name %q", ErrBadKey, name)
	}
	for _, seg := range strings.Split(name, "/") {
		if err := validSegment(seg); err != nil {
			return fmt.Errorf("%w: name %q", ErrBadKey, name)
		}
	}
	return nil
}

func validSegment(s string) error {
	if s == "" || s == "." || s == ".." || len(s) > 255 {
		return ErrBadKey
	}
	for _, r := range s {
		if r == '\\' || unicode.IsControl(r) {
			return ErrBadKey
		}
	}
	return nil
}

// limitReader returns ErrTooLarge once more than max bytes are read.
type limitReader struct {
	r   io.Reader
	n   int64
	max int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	l.n += int64(n)
	if l.n > l.max {
		return n, ErrTooLarge
	}
	return n, err
}
