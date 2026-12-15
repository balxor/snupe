package blobstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/balxor/snupe/pkg/platform/tenant"
)

type driver struct {
	name string
	new  func(t *testing.T, maxBytes int64) Store
}

func ephemeralDriver(t *testing.T, maxBytes int64) Store {
	t.Helper()
	s, err := New(context.Background(), Config{Mode: ModeEphemeral, Dir: t.TempDir(), MaxBytes: maxBytes})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// dcloudDriver uses the local S3 profile (deploy/local, SeaweedFS).
func dcloudDriver(t *testing.T, maxBytes int64) Store {
	t.Helper()
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Endpoint == "" {
		t.Skip("SNUPE_S3_ENDPOINT not set; start the s3 profile and eval \"$(scripts/dev-env.sh)\"")
	}
	cfg.Mode, cfg.MaxBytes = ModeDCloud, maxBytes
	s, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

var drivers = []driver{{"ephemeral", ephemeralDriver}, {"dcloud", dcloudDriver}}

func tenantCtx() (context.Context, uuid.UUID) {
	id := uuid.New()
	return tenant.WithID(context.Background(), id), id
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// AC4: conformance suite for both drivers.
func TestConformance(t *testing.T) {
	for _, d := range drivers {
		t.Run(d.name, func(t *testing.T) {
			s := d.new(t, 1024)
			ctx, _ := tenantCtx()
			key, err := Key(ctx, KindScans, uuid.NewString(), "opengrep/result.sarif")
			if err != nil {
				t.Fatal(err)
			}
			body := []byte(`{"version":"2.1.0"}`)

			obj, err := s.Put(ctx, key, bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			if obj.Size != int64(len(body)) || obj.SHA256 != sum(body) {
				t.Fatalf("Put = %+v", obj)
			}
			st, err := s.Stat(ctx, key)
			if err != nil || st.Size != obj.Size || st.SHA256 != obj.SHA256 {
				t.Fatalf("Stat = %+v, %v", st, err)
			}
			rc, got, err := s.Get(ctx, key)
			if err != nil {
				t.Fatal(err)
			}
			data, _ := io.ReadAll(rc)
			_ = rc.Close()
			if !bytes.Equal(data, body) || got.SHA256 != obj.SHA256 {
				t.Fatalf("Get = %q %+v", data, got)
			}

			// Overwrite replaces content.
			if _, err := s.Put(ctx, key, strings.NewReader("{}")); err != nil {
				t.Fatal(err)
			}
			if st, _ := s.Stat(ctx, key); st.Size != 2 {
				t.Fatalf("overwrite size = %d", st.Size)
			}

			if err := s.Delete(ctx, key); err != nil {
				t.Fatal(err)
			}
			if _, err := s.Stat(ctx, key); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Stat after delete: %v", err)
			}
			if _, _, err := s.Get(ctx, key); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Get after delete: %v", err)
			}
			if err := s.Delete(ctx, key); err != nil {
				t.Fatalf("delete missing: %v", err)
			}
		})
	}
}

// AC3: oversize writes fail and leave nothing behind.
func TestTooLarge(t *testing.T) {
	for _, d := range drivers {
		t.Run(d.name, func(t *testing.T) {
			s := d.new(t, 16)
			ctx, _ := tenantCtx()
			key, _ := Key(ctx, KindReports, "r1", "report.pdf")
			if _, err := s.Put(ctx, key, strings.NewReader(strings.Repeat("x", 17))); !errors.Is(err, ErrTooLarge) {
				t.Fatalf("err = %v, want ErrTooLarge", err)
			}
			if _, err := s.Stat(ctx, key); !errors.Is(err, ErrNotFound) {
				t.Fatalf("object left after oversize write: %v", err)
			}
			if _, err := s.Put(ctx, key, strings.NewReader(strings.Repeat("x", 16))); err != nil {
				t.Fatalf("exactly max bytes: %v", err)
			}
			_ = s.Delete(ctx, key)
		})
	}
}

// AC2: another tenant's key is refused by every operation.
func TestCrossTenant(t *testing.T) {
	for _, d := range drivers {
		t.Run(d.name, func(t *testing.T) {
			s := d.new(t, 1024)
			ctxA, _ := tenantCtx()
			ctxB, _ := tenantCtx()
			key, _ := Key(ctxA, KindSBOM, "p1", "sbom.json")
			if _, err := s.Put(ctxA, key, strings.NewReader("{}")); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = s.Delete(ctxA, key) }()
			if _, _, err := s.Get(ctxB, key); !errors.Is(err, ErrForbidden) {
				t.Errorf("Get: %v", err)
			}
			if _, err := s.Stat(ctxB, key); !errors.Is(err, ErrForbidden) {
				t.Errorf("Stat: %v", err)
			}
			if err := s.Delete(ctxB, key); !errors.Is(err, ErrForbidden) {
				t.Errorf("Delete: %v", err)
			}
			if _, err := s.Put(ctxB, key, strings.NewReader("x")); !errors.Is(err, ErrForbidden) {
				t.Errorf("Put: %v", err)
			}
			if _, err := s.PresignPut(ctxB, key, time.Minute); !errors.Is(err, ErrForbidden) {
				t.Errorf("PresignPut: %v", err)
			}
			if _, err := s.Stat(context.Background(), key); !errors.Is(err, tenant.ErrNoTenant) {
				t.Errorf("no tenant: %v", err)
			}
		})
	}
}

// AC5
func TestPresignPut(t *testing.T) {
	ctx, _ := tenantCtx()
	key, _ := Key(ctx, KindScans, "s1", "upload.sarif")
	if _, err := ephemeralDriver(t, 1024).PresignPut(ctx, key, time.Minute); !errors.Is(err, ErrNotSupported) {
		t.Fatalf("ephemeral: %v", err)
	}
	s := dcloudDriver(t, 1024)
	url, err := s.PresignPut(ctx, key, 2*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "X-Amz-Expires=1800") {
		t.Fatalf("TTL not capped at 30 minutes: %s", url)
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPut, url, strings.NewReader(`{"runs":[]}`))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT to pre-signed URL: %s", resp.Status)
	}
	if st, err := s.Stat(ctx, key); err != nil || st.Size != 11 {
		t.Fatalf("uploaded object: %+v %v", st, err)
	}
	_ = s.Delete(ctx, key)
}

// AC2: key construction.
func TestKey(t *testing.T) {
	ctx, id := tenantCtx()
	k, err := Key(ctx, KindCPG, "proj-1", "cpg.bin")
	if err != nil || k != "tenants/"+id.String()+"/cpg/proj-1/cpg.bin" {
		t.Fatalf("Key = %q, %v", k, err)
	}
	bad := []struct {
		kind     Kind
		id, name string
	}{
		{"secrets", "x", "a"},
		{KindScans, "", "a"},
		{KindScans, "a/b", "c"},
		{KindScans, "..", "c"},
		{KindScans, "s", ""},
		{KindScans, "s", "../other"},
		{KindScans, "s", "a/../../b"},
		{KindScans, "s", "/etc/passwd"},
		{KindScans, "s", "a//b"},
		{KindScans, "s", "dir/"},
		{KindScans, "s", `a\b`},
		{KindScans, "s", "a\x00b"},
		{KindScans, "s", strings.Repeat("a", 256)},
	}
	for _, b := range bad {
		if _, err := Key(ctx, b.kind, b.id, b.name); !errors.Is(err, ErrBadKey) {
			t.Errorf("Key(%q, %q, %q) err = %v", b.kind, b.id, b.name, err)
		}
	}
	if _, err := Key(context.Background(), KindScans, "s", "a"); !errors.Is(err, tenant.ErrNoTenant) {
		t.Errorf("no tenant: %v", err)
	}
	s := ephemeralDriver(t, 10)
	for _, raw := range []string{"tenants/" + id.String(), "objects/x/scans/s/a", "tenants/" + id.String() + "/scans/s/../x"} {
		if _, err := s.Stat(ctx, raw); !errors.Is(err, ErrBadKey) {
			t.Errorf("Stat(%q) err = %v", raw, err)
		}
	}
}

// AC1
func TestNew(t *testing.T) {
	if _, err := New(context.Background(), Config{Mode: "s3"}); err == nil {
		t.Error("unknown mode accepted")
	}
	if _, err := New(context.Background(), Config{Mode: ModeEphemeral}); err == nil {
		t.Error("empty dir accepted")
	}
	if _, err := New(context.Background(), Config{Mode: ModeDCloud, Endpoint: "http://x"}); err == nil {
		t.Error("dcloud without bucket and credentials accepted")
	}
	f := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(f, nil, 0o600)
	if _, err := New(context.Background(), Config{Mode: ModeEphemeral, Dir: filepath.Join(f, "sub")}); err == nil {
		t.Error("dir under a file accepted")
	}
	s, err := New(context.Background(), Config{Mode: ModeEphemeral, Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if s.(*ephemeral).max != 200<<20 {
		t.Errorf("default max = %d", s.(*ephemeral).max)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	secret := filepath.Join(t.TempDir(), "secret")
	_ = os.WriteFile(secret, []byte("from-file\n"), 0o600)
	t.Setenv("SNUPE_BLOBSTORE_MODE", "dcloud")
	t.Setenv("SNUPE_S3_SECRET_KEY", "plain")
	t.Setenv("SNUPE_S3_SECRET_KEY_FILE", secret)
	c, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.Mode != ModeDCloud || c.SecretKey != "from-file" || c.MaxBytes != 200<<20 || c.Region == "" {
		t.Fatalf("config = %+v", c)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

func TestReadErrorLeavesNothing(t *testing.T) {
	for _, d := range drivers {
		t.Run(d.name, func(t *testing.T) {
			s := d.new(t, 1024)
			ctx, _ := tenantCtx()
			key, _ := Key(ctx, KindScans, "s", "broken.sarif")
			if _, err := s.Put(ctx, key, io.MultiReader(strings.NewReader("abc"), failingReader{})); err == nil {
				t.Fatal("want error")
			}
			if _, err := s.Stat(ctx, key); !errors.Is(err, ErrNotFound) {
				t.Fatalf("object left after failed read: %v", err)
			}
		})
	}
}
