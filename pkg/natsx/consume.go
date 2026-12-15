package natsx

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// DLQ headers set on dead-lettered messages.
const (
	HeaderOriginalSubject = "Snupe-Original-Subject"
	HeaderOriginalStream  = "Snupe-Original-Stream"
	HeaderError           = "Snupe-Error"
	HeaderDeliveries      = "Snupe-Deliveries"
)

// DefaultMaxDeliver is the delivery limit from storage-and-queue.md.
const DefaultMaxDeliver = 5

// Message is one delivered event.
type Message struct {
	Subject      string
	TenantID     uuid.UUID
	Event        string
	Data         []byte
	NumDelivered uint64
}

// Handler processes one message. Returning nil acks it; an error redelivers
// it until MaxDeliver, after which it goes to t.<tenant>.dlq.
type Handler func(ctx context.Context, m Message) error

// ConsumeOptions configures a durable pull consumer.
type ConsumeOptions struct {
	Stream        string
	Durable       string
	FilterSubject string
	AckWait       time.Duration // default 30s; ingest uses 10m
	MaxDeliver    int           // default 5
	NakDelay      time.Duration // delay before redelivery after an error
}

// JetStream is the part of jetstream.JetStream used by Consume.
type JetStream interface {
	Publisher
	CreateOrUpdateConsumer(ctx context.Context, stream string, cfg jetstream.ConsumerConfig) (jetstream.Consumer, error)
}

// Consume creates or updates the durable consumer and starts delivering
// messages to h. Stop it with the returned ConsumeContext.
func Consume(ctx context.Context, js JetStream, o ConsumeOptions, h Handler) (jetstream.ConsumeContext, error) {
	if o.Stream == "" || o.Durable == "" {
		return nil, errors.New("natsx: stream and durable are required")
	}
	if o.MaxDeliver <= 0 {
		o.MaxDeliver = DefaultMaxDeliver
	}
	if o.AckWait <= 0 {
		o.AckWait = 30 * time.Second
	}
	cons, err := js.CreateOrUpdateConsumer(ctx, o.Stream, jetstream.ConsumerConfig{
		Durable:       o.Durable,
		FilterSubject: o.FilterSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       o.AckWait,
		MaxDeliver:    o.MaxDeliver,
	})
	if err != nil {
		return nil, fmt.Errorf("natsx: consumer %s/%s: %w", o.Stream, o.Durable, err)
	}
	return cons.Consume(func(msg jetstream.Msg) {
		handle(ctx, js, o, h, msg)
	})
}

func handle(ctx context.Context, js Publisher, o ConsumeOptions, h Handler, msg jetstream.Msg) {
	md, err := msg.Metadata()
	if err != nil {
		_ = msg.Term()
		return
	}
	tenantID, event, perr := ParseSubject(msg.Subject())
	if perr != nil {
		// No tenant to route a DLQ message to; drop it.
		_ = msg.Term()
		return
	}
	herr := h(ctx, Message{
		Subject: msg.Subject(), TenantID: tenantID, Event: event,
		Data: msg.Data(), NumDelivered: md.NumDelivered,
	})
	if herr == nil {
		_ = msg.Ack()
		return
	}
	if md.NumDelivered < uint64(o.MaxDeliver) { //nolint:gosec // G115: MaxDeliver is positive (set above)
		_ = msg.NakWithDelay(o.NakDelay)
		return
	}
	dl := nats.NewMsg(DLQSubject(tenantID))
	dl.Data = msg.Data()
	dl.Header.Set(HeaderOriginalSubject, msg.Subject())
	dl.Header.Set(HeaderOriginalStream, md.Stream)
	dl.Header.Set(HeaderError, herr.Error())
	dl.Header.Set(HeaderDeliveries, fmt.Sprint(md.NumDelivered))
	for attempt := 0; attempt < 3; attempt++ {
		if _, err = js.PublishMsg(ctx, dl); err == nil {
			_ = msg.Term()
			return
		}
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}
	// DLQ write failed and MaxDeliver is reached: leave the message unacked.
	// It stays in the stream and the server emits a max-deliveries advisory.
}
