package natsx

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

var tenantA = uuid.MustParse("0a000000-0000-4000-8000-00000000000a")

func startServer(t *testing.T) jetstream.JetStream {
	t.Helper()
	s, err := server.NewServer(&server.Options{
		Host: "127.0.0.1", Port: -1, JetStream: true, StoreDir: t.TempDir(), NoLog: true, NoSigs: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	if !s.ReadyForConnections(5 * time.Second) {
		t.Fatal("nats not ready")
	}
	t.Cleanup(s.Shutdown)
	nc, err := nats.Connect(s.ClientURL())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(nc.Close)
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("../../deploy/nats/streams.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	defs, err := LoadStreams(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := EnsureStreams(context.Background(), js, defs, 1); err != nil {
		t.Fatal(err)
	}
	return js
}

func scanRequested(tenant uuid.UUID) map[string]any {
	return map[string]any{
		"schema_version": 1, "event_id": uuid.NewString(), "tenant_id": tenant.String(),
		"occurred_at": "2026-12-15T02:00:00Z", "scan_id": uuid.NewString(), "project_id": uuid.NewString(),
		"type": "diff", "head_sha": "abc123", "trigger": "webhook",
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// AC5
func TestSubject(t *testing.T) {
	got := Subject(tenantA, "scan.requested")
	if got != "t.0a00000000004000800000000000000a.scan.requested" {
		t.Fatalf("Subject = %s", got)
	}
	id, ev, err := ParseSubject(got)
	if err != nil || id != tenantA || ev != "scan.requested" {
		t.Fatalf("ParseSubject = %v %q %v", id, ev, err)
	}
	for _, bad := range []string{"x.y", "t.short.scan", "t.zz00000000004000800000000000000a.scan", "t.0a00000000004000800000000000000a."} {
		if _, _, err := ParseSubject(bad); !errors.Is(err, ErrBadSubject) {
			t.Errorf("ParseSubject(%q) err = %v", bad, err)
		}
	}
}

func TestSchemaCopyInSync(t *testing.T) {
	spec, err := os.ReadFile("../../specs/events/asyncapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(spec, asyncAPI) {
		t.Fatal("pkg/natsx/asyncapi.yaml differs from specs/events/asyncapi.yaml; copy it")
	}
}

func TestEveryChannelHasSchema(t *testing.T) {
	r, err := loadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range []string{"scan.requested", "analyzer.job", "sarif.uploaded", "findings.updated", "scan.completed", "fix.requested"} {
		if r.schemas[ev] == nil {
			t.Errorf("no schema for %s", ev)
		}
	}
}

// AC2
func TestPublishValidates(t *testing.T) {
	js := startServer(t)
	ctx := context.Background()

	if _, err := Publish(ctx, js, tenantA, "scan.requested", mustJSON(t, scanRequested(tenantA))); err != nil {
		t.Fatalf("valid payload rejected: %v", err)
	}

	cases := map[string]func(m map[string]any){
		"missing scan_id":   func(m map[string]any) { delete(m, "scan_id") },
		"bad enum":          func(m map[string]any) { m["type"] = "partial" },
		"bad uuid":          func(m map[string]any) { m["event_id"] = "not-a-uuid" },
		"bad date":          func(m map[string]any) { m["occurred_at"] = "yesterday" },
		"wrong version":     func(m map[string]any) { m["schema_version"] = 2 },
		"missing tenant_id": func(m map[string]any) { delete(m, "tenant_id") },
	}
	for name, mut := range cases {
		m := scanRequested(tenantA)
		mut(m)
		if _, err := Publish(ctx, js, tenantA, "scan.requested", mustJSON(t, m)); !errors.Is(err, ErrInvalidPayload) {
			t.Errorf("%s: err = %v, want ErrInvalidPayload", name, err)
		}
	}
	if _, err := Publish(ctx, js, tenantA, "scan.requested", []byte("{")); !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("broken JSON: err = %v", err)
	}
	if _, err := Publish(ctx, js, tenantA, "scan.exploded", mustJSON(t, scanRequested(tenantA))); !errors.Is(err, ErrUnknownEvent) {
		t.Errorf("unknown event: err = %v", err)
	}
	other := uuid.New()
	if _, err := Publish(ctx, js, tenantA, "scan.requested", mustJSON(t, scanRequested(other))); !errors.Is(err, ErrTenantMismatch) {
		t.Errorf("tenant mismatch: err = %v", err)
	}
}

func TestPublishDeduplicatesByEventID(t *testing.T) {
	js := startServer(t)
	payload := mustJSON(t, scanRequested(tenantA))
	a1, err := Publish(context.Background(), js, tenantA, "scan.requested", payload)
	if err != nil {
		t.Fatal(err)
	}
	a2, err := Publish(context.Background(), js, tenantA, "scan.requested", payload)
	if err != nil {
		t.Fatal(err)
	}
	if !a2.Duplicate || a1.Sequence != a2.Sequence {
		t.Fatalf("second publish not marked duplicate: %+v", a2)
	}
}

// AC1
func TestStreamsMatchSpec(t *testing.T) {
	js := startServer(t)
	want := map[string]struct {
		subj string
		ret  jetstream.RetentionPolicy
	}{
		"SCAN":        {"t.*.scan.requested", jetstream.WorkQueuePolicy},
		"SCAN_EVENTS": {"t.*.scan.completed", jetstream.InterestPolicy},
		"ANALYZER":    {"t.*.analyzer.job", jetstream.WorkQueuePolicy},
		"INGEST":      {"t.*.sarif.uploaded", jetstream.WorkQueuePolicy},
		"FINDINGS":    {"t.*.findings.updated", jetstream.InterestPolicy},
		"DLQ":         {"t.*.dlq", jetstream.LimitsPolicy},
	}
	for name, w := range want {
		s, err := js.Stream(context.Background(), name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		c := s.CachedInfo().Config
		if len(c.Subjects) != 1 || c.Subjects[0] != w.subj || c.Retention != w.ret || c.Storage != jetstream.FileStorage {
			t.Errorf("%s config = %v %v %v", name, c.Subjects, c.Retention, c.Storage)
		}
		if name == "DLQ" && c.MaxAge != 14*24*time.Hour {
			t.Errorf("DLQ max age = %v", c.MaxAge)
		}
	}
}

// AC3
func TestFailedMessageGoesToDLQ(t *testing.T) {
	js := startServer(t)
	ctx := context.Background()
	var calls atomic.Int32
	cc, err := Consume(ctx, js, ConsumeOptions{
		Stream: "SCAN", Durable: "orchestrator", FilterSubject: "t.*.scan.requested",
		AckWait: 2 * time.Second,
	}, func(context.Context, Message) error {
		calls.Add(1)
		return errors.New("planner failed")
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cc.Stop()

	payload := mustJSON(t, scanRequested(tenantA))
	if _, err := Publish(ctx, js, tenantA, "scan.requested", payload); err != nil {
		t.Fatal(err)
	}
	dlq, err := js.Stream(ctx, "DLQ")
	if err != nil {
		t.Fatal(err)
	}
	var raw *jetstream.RawStreamMsg
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if raw, err = dlq.GetLastMsgForSubject(ctx, DLQSubject(tenantA)); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if raw == nil {
		t.Fatalf("no DLQ message after %d deliveries", calls.Load())
	}
	if calls.Load() != DefaultMaxDeliver {
		t.Errorf("handler called %d times, want %d", calls.Load(), DefaultMaxDeliver)
	}
	if !bytes.Equal(raw.Data, payload) ||
		raw.Header.Get(HeaderOriginalSubject) != Subject(tenantA, "scan.requested") ||
		raw.Header.Get(HeaderOriginalStream) != "SCAN" ||
		raw.Header.Get(HeaderDeliveries) != "5" ||
		!strings.Contains(raw.Header.Get(HeaderError), "planner failed") {
		t.Errorf("DLQ message = %q %v", raw.Data, raw.Header)
	}
	// The work-queue stream no longer holds the message.
	scan, _ := js.Stream(ctx, "SCAN")
	if info, _ := scan.Info(ctx); info.State.Msgs != 0 {
		t.Errorf("SCAN still holds %d messages", info.State.Msgs)
	}
}

func TestConsumeAcksOnSuccess(t *testing.T) {
	js := startServer(t)
	ctx := context.Background()
	got := make(chan Message, 1)
	cc, err := Consume(ctx, js, ConsumeOptions{Stream: "INGEST", Durable: "ingestor", AckWait: 10 * time.Minute},
		func(_ context.Context, m Message) error { got <- m; return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer cc.Stop()
	p := map[string]any{
		"schema_version": 1, "event_id": uuid.NewString(), "tenant_id": tenantA.String(),
		"occurred_at": "2026-12-15T02:00:00Z", "scan_id": uuid.NewString(), "job_id": uuid.NewString(),
		"analyzer": "opengrep", "object_key": "sarif/x.json", "sha256": "ab", "trace_id": "4bf92f35",
	}
	if _, err := Publish(ctx, js, tenantA, "sarif.uploaded", mustJSON(t, p)); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-got:
		if m.TenantID != tenantA || m.Event != "sarif.uploaded" || m.NumDelivered != 1 {
			t.Errorf("message = %+v", m)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no delivery")
	}
	cons, _ := js.Consumer(ctx, "INGEST", "ingestor")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if info, _ := cons.Info(ctx); info.NumAckPending == 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Error("message not acked")
}

func TestConsumeOptionsRequired(t *testing.T) {
	if _, err := Consume(context.Background(), nil, ConsumeOptions{}, nil); err == nil {
		t.Fatal("want error")
	}
}

func TestLoadStreamsErrors(t *testing.T) {
	for name, in := range map[string]string{
		"empty":     "streams: []",
		"unknown":   "streams: [{name: X, subjects: [a], retention: forever}]",
		"bad age":   "streams: [{name: X, subjects: [a], retention: limits, max_age: soon}]",
		"bad field": "streams: [{name: X, replicas: 3}]",
	} {
		defs, err := LoadStreams(strings.NewReader(in))
		if err == nil {
			err = EnsureStreams(context.Background(), nil, defs, 1)
		}
		if err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestBuildRegistryErrors(t *testing.T) {
	for name, spec := range map[string]string{
		"yaml":     "a: [",
		"address":  "channels: {x: {address: foo, messages: {A: {}}}}",
		"messages": "channels: {x: {address: t.{tenant}.a, messages: {}}}",
		"missing":  "channels: {x: {address: t.{tenant}.a, messages: {A: {}}}}",
	} {
		if _, err := buildRegistry([]byte(spec)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

// scan.completed has two consumers; both must receive every event.
func TestScanCompletedFanOut(t *testing.T) {
	js := startServer(t)
	ctx := context.Background()
	got := map[string]chan struct{}{"scm-notifier": make(chan struct{}, 1), "report-service": make(chan struct{}, 1)}
	for name, ch := range got {
		ch := ch
		cc, err := Consume(ctx, js, ConsumeOptions{Stream: "SCAN_EVENTS", Durable: name, FilterSubject: "t.*.scan.completed"},
			func(context.Context, Message) error { ch <- struct{}{}; return nil })
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		defer cc.Stop()
	}
	p := map[string]any{
		"schema_version": 1, "event_id": uuid.NewString(), "tenant_id": tenantA.String(),
		"occurred_at": "2026-12-15T02:00:00Z", "scan_id": uuid.NewString(), "status": "completed",
	}
	if _, err := Publish(ctx, js, tenantA, "scan.completed", mustJSON(t, p)); err != nil {
		t.Fatal(err)
	}
	for name, ch := range got {
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
			t.Errorf("%s did not receive scan.completed", name)
		}
	}
}

// Messages that bypass natsx.Publish are validated on consume and never reach
// the handler.
func TestConsumeRejectsInvalidPayload(t *testing.T) {
	js := startServer(t)
	ctx := context.Background()
	var calls atomic.Int32
	cc, err := Consume(ctx, js, ConsumeOptions{Stream: "INGEST", Durable: "ingestor"},
		func(context.Context, Message) error { calls.Add(1); return nil })
	if err != nil {
		t.Fatal(err)
	}
	defer cc.Stop()
	other := uuid.New()
	cases := map[string][]byte{
		"forged": []byte(`{"object_key":"tenants/other/secret.sarif"}`),
		"wrong tenant": mustJSON(t, map[string]any{
			"schema_version": 1, "event_id": uuid.NewString(), "tenant_id": other.String(),
			"occurred_at": "2026-12-15T02:00:00Z", "scan_id": uuid.NewString(), "job_id": uuid.NewString(),
			"analyzer": "opengrep", "object_key": "k", "sha256": "ab",
		}),
	}
	dlq, _ := js.Stream(ctx, "DLQ")
	for name, data := range cases {
		if _, err := js.Publish(ctx, Subject(tenantA, "sarif.uploaded"), data); err != nil {
			t.Fatal(err)
		}
		var raw *jetstream.RawStreamMsg
		for i := 0; i < 100 && raw == nil; i++ {
			raw, _ = dlq.GetLastMsgForSubject(ctx, DLQSubject(tenantA))
			if raw != nil && !bytes.Equal(raw.Data, data) {
				raw = nil
			}
			time.Sleep(20 * time.Millisecond)
		}
		if raw == nil {
			t.Fatalf("%s: not dead-lettered", name)
		}
		if raw.Header.Get(HeaderDeliveries) != "1" {
			t.Errorf("%s: dead-lettered after %s deliveries, want 1", name, raw.Header.Get(HeaderDeliveries))
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("handler called %d times for invalid messages", calls.Load())
	}
}
