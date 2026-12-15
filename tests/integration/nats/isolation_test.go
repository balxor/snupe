// Integration tests for NATS accounts and streams (T-1.1.03).
// Run against the local stack:
//
//	make dev-up && eval "$(scripts/dev-env.sh)"
//	go test ./tests/integration/nats/...
package nats_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/balxor/snupe/pkg/natsx"
)

func env(t *testing.T, name string) string {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		t.Skipf("%s not set; run eval \"$(scripts/dev-env.sh)\" after make dev-up", name)
	}
	return v
}

func connect(t *testing.T, url string, opts ...nats.Option) *nats.Conn {
	t.Helper()
	nc, err := nats.Connect(url, opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	return nc
}

func platformJS(t *testing.T) jetstream.JetStream {
	t.Helper()
	js, err := jetstream.New(connect(t, env(t, "SNUPE_NATS_URL")))
	if err != nil {
		t.Fatal(err)
	}
	_, file, _, _ := runtime.Caller(0)
	f, err := os.Open(filepath.Join(filepath.Dir(file), "../../../deploy/nats/streams.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	defs, err := natsx.LoadStreams(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := natsx.EnsureStreams(context.Background(), js, defs, 1); err != nil {
		t.Fatal(err)
	}
	return js
}

// AC4: a client of tenant A cannot subscribe to, or publish on, tenant B subjects.
func TestTenantCannotReachOtherTenant(t *testing.T) {
	b := uuid.MustParse(env(t, "SNUPE_DEV_TENANT_B"))
	errs := make(chan error, 4)
	nc := connect(t, env(t, "SNUPE_DEV_TENANT_A_NATS_URL"),
		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) { errs <- err }))

	if _, err := nc.SubscribeSync("t." + hex(b) + ".>"); err != nil {
		t.Fatal(err)
	}
	if err := nc.Publish(natsx.Subject(b, "scan.requested"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	_ = nc.Flush()

	got := map[string]bool{}
	timeout := time.After(3 * time.Second)
	for len(got) < 2 {
		select {
		case err := <-errs:
			if errors.Is(err, nats.ErrPermissionViolation) {
				got[err.Error()] = true
			}
		case <-timeout:
			t.Fatalf("expected subscribe and publish permission violations, got %v", got)
		}
	}
}

// A tenant's wildcard subscription in its own account sees nothing of tenant B,
// even when the platform publishes to B.
func TestTenantDoesNotSeeOtherTenantTraffic(t *testing.T) {
	a := uuid.MustParse(env(t, "SNUPE_DEV_TENANT_A"))
	b := uuid.MustParse(env(t, "SNUPE_DEV_TENANT_B"))
	ncA := connect(t, env(t, "SNUPE_DEV_TENANT_A_NATS_URL"))
	sub, err := ncA.SubscribeSync("t." + hex(a) + ".>")
	if err != nil {
		t.Fatal(err)
	}
	ncB := connect(t, env(t, "SNUPE_DEV_TENANT_B_NATS_URL"))
	if err := ncB.Publish(natsx.Subject(b, "probe"), []byte("x")); err != nil {
		t.Fatal(err)
	}
	_ = ncB.Flush()
	if m, err := sub.NextMsg(500 * time.Millisecond); err == nil {
		t.Fatalf("tenant A received %s", m.Subject)
	}
}

// Tenant accounts export nothing: whatever a tenant client publishes under its
// own prefix never reaches a platform stream.
func TestTenantCannotPublishIntoPlatformStreams(t *testing.T) {
	js := platformJS(t)
	a := uuid.MustParse(env(t, "SNUPE_DEV_TENANT_A"))
	ctx := context.Background()
	ncA := connect(t, env(t, "SNUPE_DEV_TENANT_A_NATS_URL"))
	streams := map[string]string{
		"scan.requested": "SCAN", "scan.completed": "SCAN_EVENTS", "analyzer.job": "ANALYZER",
		"sarif.uploaded": "INGEST", "findings.updated": "FINDINGS", "dlq": "DLQ",
	}
	// Start from empty subjects so leftovers of earlier runs do not count.
	for ev, name := range streams {
		s, err := js.Stream(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Purge(ctx, jetstream.WithPurgeSubject(natsx.Subject(a, ev))); err != nil {
			t.Fatal(err)
		}
	}
	for ev := range streams {
		if err := ncA.Publish(natsx.Subject(a, ev), []byte(`{"forged":true}`)); err != nil {
			t.Fatal(err)
		}
	}
	if err := ncA.Flush(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	for ev, name := range streams {
		s, err := js.Stream(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetLastMsgForSubject(ctx, natsx.Subject(a, ev)); !errors.Is(err, jetstream.ErrMsgNotFound) {
			t.Errorf("%s: tenant message reached stream %s (err=%v)", ev, name, err)
		}
	}
}

func hex(id uuid.UUID) string {
	s := id.String()
	return s[0:8] + s[9:13] + s[14:18] + s[19:23] + s[24:]
}
