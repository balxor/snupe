package natsx

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// ErrTenantMismatch is returned when payload tenant_id differs from the
// subject tenant.
var ErrTenantMismatch = errors.New("natsx: payload tenant_id does not match subject tenant")

// Publisher is the part of jetstream.JetStream used for publishing.
type Publisher interface {
	PublishMsg(ctx context.Context, msg *nats.Msg, opts ...jetstream.PublishOpt) (*jetstream.PubAck, error)
}

// Publish validates payload against the AsyncAPI schema of event, checks that
// its tenant_id matches tenantID, and publishes it to t.<tenant>.<event>.
// event_id becomes the Nats-Msg-Id header, so JetStream drops duplicates
// inside the stream's duplicate window.
func Publish(ctx context.Context, js Publisher, tenantID uuid.UUID, event string, payload []byte) (*jetstream.PubAck, error) {
	env, err := Validate(event, payload)
	if err != nil {
		return nil, err
	}
	if pid, err := uuid.Parse(env.TenantID); err != nil || pid != tenantID {
		return nil, ErrTenantMismatch
	}
	msg := nats.NewMsg(Subject(tenantID, event))
	msg.Data = payload
	msg.Header.Set(jetstream.MsgIDHeader, env.EventID)
	if env.TraceID != "" {
		msg.Header.Set("Snupe-Trace-Id", env.TraceID)
	}
	ack, err := js.PublishMsg(ctx, msg)
	if err != nil {
		return nil, fmt.Errorf("natsx: publish %s: %w", msg.Subject, err)
	}
	return ack, nil
}
