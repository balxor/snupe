package telemetry

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
)

func TestSetupWithoutExporter(t *testing.T) {
	shutdown, err := Setup(context.Background(), Options{Service: "test", SampleRatio: 5})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = shutdown(context.Background()) }()
	_, span := otel.Tracer("test").Start(context.Background(), "op")
	defer span.End()
	if !span.SpanContext().HasTraceID() {
		t.Fatal("span has no trace ID")
	}
}

func TestSetupWithExporter(t *testing.T) {
	shutdown, err := Setup(context.Background(), Options{Service: "test", Endpoint: "127.0.0.1:1", Insecure: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_ = shutdown(ctx)
}

func TestSetupNeedsService(t *testing.T) {
	if _, err := Setup(context.Background(), Options{}); err == nil {
		t.Fatal("want error")
	}
}
