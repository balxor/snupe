package natsx

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"gopkg.in/yaml.v3"
)

// StreamDef is one entry of deploy/nats/streams.yaml.
type StreamDef struct {
	Name      string   `yaml:"name"`
	Subjects  []string `yaml:"subjects"`
	Retention string   `yaml:"retention"` // workqueue, interest, limits
	MaxAge    string   `yaml:"max_age"`   // Go duration, empty = no limit
}

// LoadStreams reads stream definitions.
func LoadStreams(r io.Reader) ([]StreamDef, error) {
	var f struct {
		Streams []StreamDef `yaml:"streams"`
	}
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("natsx: streams: %w", err)
	}
	if len(f.Streams) == 0 {
		return nil, fmt.Errorf("natsx: streams: none defined")
	}
	return f.Streams, nil
}

// Config converts a definition into a JetStream file-storage stream config.
func (d StreamDef) Config(replicas int) (jetstream.StreamConfig, error) {
	cfg := jetstream.StreamConfig{
		Name:     d.Name,
		Subjects: d.Subjects,
		Storage:  jetstream.FileStorage,
		Replicas: replicas,
	}
	switch d.Retention {
	case "workqueue":
		cfg.Retention = jetstream.WorkQueuePolicy
	case "interest":
		cfg.Retention = jetstream.InterestPolicy
	case "limits":
		cfg.Retention = jetstream.LimitsPolicy
	default:
		return cfg, fmt.Errorf("natsx: stream %s: unknown retention %q", d.Name, d.Retention)
	}
	if d.MaxAge != "" {
		age, err := time.ParseDuration(d.MaxAge)
		if err != nil {
			return cfg, fmt.Errorf("natsx: stream %s: max_age: %w", d.Name, err)
		}
		cfg.MaxAge = age
	}
	return cfg, nil
}

// StreamManager is the part of jetstream.JetStream used by EnsureStreams.
type StreamManager interface {
	CreateOrUpdateStream(ctx context.Context, cfg jetstream.StreamConfig) (jetstream.Stream, error)
}

// EnsureStreams creates missing streams and updates existing ones. Services
// call it at startup; it is idempotent.
func EnsureStreams(ctx context.Context, js StreamManager, defs []StreamDef, replicas int) error {
	if replicas <= 0 {
		replicas = 3
	}
	for _, d := range defs {
		cfg, err := d.Config(replicas)
		if err != nil {
			return err
		}
		if _, err := js.CreateOrUpdateStream(ctx, cfg); err != nil {
			return fmt.Errorf("natsx: stream %s: %w", d.Name, err)
		}
	}
	return nil
}
