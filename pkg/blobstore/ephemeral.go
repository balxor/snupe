package blobstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// ephemeral stores blobs as files under a local directory (pod emptyDir).
type ephemeral struct {
	dir string
	max int64
}

func newEphemeral(cfg Config) (*ephemeral, error) {
	if cfg.Dir == "" {
		return nil, errors.New("blobstore: SNUPE_BLOBSTORE_DIR is empty")
	}
	if err := os.MkdirAll(cfg.Dir, 0o700); err != nil {
		return nil, fmt.Errorf("blobstore: %w", err)
	}
	return &ephemeral{dir: cfg.Dir, max: cfg.MaxBytes}, nil
}

// path maps a validated key to a file below dir.
func (e *ephemeral) path(key string) string {
	return filepath.Join(e.dir, filepath.FromSlash(key))
}

func (e *ephemeral) Put(ctx context.Context, key string, r io.Reader) (Object, error) {
	if err := authorize(ctx, key); err != nil {
		return Object{}, err
	}
	p := e.path(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".put-*")
	if err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	done := false
	defer func() {
		if !done {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), &limitReader{r: r, max: e.max})
	if err != nil {
		if errors.Is(err, ErrTooLarge) {
			return Object{}, ErrTooLarge
		}
		return Object{}, fmt.Errorf("blobstore: write %s: %w", key, err)
	}
	if err := tmp.Close(); err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	if err := os.Rename(tmp.Name(), p); err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	done = true
	sum := hex.EncodeToString(h.Sum(nil))
	// The digest is kept next to the file so Stat does not reread the blob.
	if err := os.WriteFile(p+".sha256", []byte(sum), 0o600); err != nil {
		_ = os.Remove(p)
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	return Object{Key: key, Size: n, SHA256: sum}, nil
}

func (e *ephemeral) Stat(ctx context.Context, key string) (Object, error) {
	if err := authorize(ctx, key); err != nil {
		return Object{}, err
	}
	p := e.path(key)
	fi, err := os.Stat(p)
	if errors.Is(err, fs.ErrNotExist) {
		return Object{}, ErrNotFound
	}
	if err != nil {
		return Object{}, fmt.Errorf("blobstore: %w", err)
	}
	sum, _ := os.ReadFile(p + ".sha256") //nolint:gosec // G304: path built from a validated key
	return Object{Key: key, Size: fi.Size(), SHA256: string(sum)}, nil
}

func (e *ephemeral) Get(ctx context.Context, key string) (io.ReadCloser, Object, error) {
	obj, err := e.Stat(ctx, key)
	if err != nil {
		return nil, Object{}, err
	}
	f, err := os.Open(e.path(key))
	if err != nil {
		return nil, Object{}, fmt.Errorf("blobstore: %w", err)
	}
	return f, obj, nil
}

func (e *ephemeral) Delete(ctx context.Context, key string) error {
	if err := authorize(ctx, key); err != nil {
		return err
	}
	p := e.path(key)
	for _, f := range []string{p, p + ".sha256"} {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("blobstore: %w", err)
		}
	}
	return nil
}

func (e *ephemeral) PresignPut(ctx context.Context, key string, _ time.Duration) (string, error) {
	if err := authorize(ctx, key); err != nil {
		return "", err
	}
	return "", ErrNotSupported
}
