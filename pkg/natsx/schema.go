package natsx

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// asyncAPI is a copy of specs/events/asyncapi.yaml; TestSchemaCopyInSync keeps
// the two identical.
//
//go:embed asyncapi.yaml
var asyncAPI []byte

// ErrUnknownEvent is returned for an event with no AsyncAPI channel.
var ErrUnknownEvent = errors.New("natsx: unknown event")

// ErrInvalidPayload wraps schema validation failures.
var ErrInvalidPayload = errors.New("natsx: invalid payload")

type registry struct {
	schemas map[string]*jsonschema.Schema // event -> payload schema
}

var (
	regOnce sync.Once
	reg     *registry
	regErr  error
)

func loadRegistry() (*registry, error) {
	regOnce.Do(func() { reg, regErr = buildRegistry(asyncAPI) })
	return reg, regErr
}

func buildRegistry(spec []byte) (*registry, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		return nil, fmt.Errorf("natsx: parse asyncapi: %w", err)
	}
	// Round-trip through JSON so numbers and maps have JSON types.
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("natsx: asyncapi to json: %w", err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	const url = "mem://asyncapi.json"
	if err := c.AddResource(url, inst); err != nil {
		return nil, err
	}
	channels, _ := doc["channels"].(map[string]any)
	r := &registry{schemas: map[string]*jsonschema.Schema{}}
	for name, ch := range channels {
		m, _ := ch.(map[string]any)
		addr, _ := m["address"].(string)
		event, ok := strings.CutPrefix(addr, "t.{tenant}.")
		if !ok {
			return nil, fmt.Errorf("natsx: channel %s: address %q is not t.{tenant}.<event>", name, addr)
		}
		msgs, _ := m["messages"].(map[string]any)
		if len(msgs) != 1 {
			return nil, fmt.Errorf("natsx: channel %s: want exactly one message", name)
		}
		for msgName := range msgs {
			s, err := c.Compile(url + "#/components/messages/" + msgName + "/payload")
			if err != nil {
				return nil, fmt.Errorf("natsx: compile %s: %w", msgName, err)
			}
			r.schemas[event] = s
		}
	}
	return r, nil
}

// Validate checks payload against the schema of event and returns the
// decoded envelope fields.
func Validate(event string, payload []byte) (Envelope, error) {
	r, err := loadRegistry()
	if err != nil {
		return Envelope{}, err
	}
	s, ok := r.schemas[event]
	if !ok {
		return Envelope{}, fmt.Errorf("%w: %s", ErrUnknownEvent, event)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(payload))
	if err != nil {
		return Envelope{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}
	if err := s.Validate(inst); err != nil {
		return Envelope{}, fmt.Errorf("%w: %s: %w", ErrInvalidPayload, event, err)
	}
	var env Envelope
	_ = json.Unmarshal(payload, &env) // shape already validated
	return env, nil
}

// Envelope holds the fields every event carries.
type Envelope struct {
	SchemaVersion int    `json:"schema_version"`
	EventID       string `json:"event_id"`
	TenantID      string `json:"tenant_id"`
	OccurredAt    string `json:"occurred_at"`
	TraceID       string `json:"trace_id,omitempty"`
}
