// Package natsx publishes and consumes Snupe events on NATS JetStream.
//
// Subjects follow t.<tenant>.<event>, where <tenant> is the tenant UUID
// without dashes (specs/events/asyncapi.yaml). Payloads are validated
// against the AsyncAPI message schema before publishing.
package natsx

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// ErrBadSubject is returned for subjects that are not t.<tenant>.<event>.
var ErrBadSubject = errors.New("natsx: subject is not t.<tenant>.<event>")

// Subject returns t.<tenant-without-dashes>.<event>.
func Subject(tenantID uuid.UUID, event string) string {
	return "t." + strings.ReplaceAll(tenantID.String(), "-", "") + "." + event
}

// DLQSubject returns the dead-letter subject of a tenant.
func DLQSubject(tenantID uuid.UUID) string { return Subject(tenantID, "dlq") }

// ParseSubject splits t.<tenant>.<event> into tenant ID and event.
func ParseSubject(subject string) (uuid.UUID, string, error) {
	parts := strings.SplitN(subject, ".", 3)
	if len(parts) != 3 || parts[0] != "t" || len(parts[1]) != 32 || parts[2] == "" {
		return uuid.Nil, "", fmt.Errorf("%w: %q", ErrBadSubject, subject)
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return uuid.Nil, "", fmt.Errorf("%w: %q", ErrBadSubject, subject)
	}
	return id, parts[2], nil
}
