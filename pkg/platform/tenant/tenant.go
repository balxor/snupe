// Package tenant carries the authenticated tenant ID in a context.
//
// The tenant ID must come from a verified token (see
// docs/05-security/identity-and-access.md). This package deliberately has
// no helper that reads a tenant from an HTTP request, header or query
// parameter.
package tenant

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// ErrNoTenant is returned when the context carries no tenant.
var ErrNoTenant = errors.New("tenant: no tenant in context")

type ctxKey struct{}

// WithID returns a copy of ctx that carries id.
func WithID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// FromContext returns the tenant ID in ctx, or ErrNoTenant.
func FromContext(ctx context.Context) (uuid.UUID, error) {
	id, ok := ctx.Value(ctxKey{}).(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, ErrNoTenant
	}
	return id, nil
}

// Parse validates a tenant ID taken from a verified token claim.
func Parse(claim string) (uuid.UUID, error) {
	id, err := uuid.Parse(claim)
	if err != nil {
		return uuid.Nil, fmt.Errorf("tenant: invalid id: %w", err)
	}
	if id == uuid.Nil {
		return uuid.Nil, ErrNoTenant
	}
	return id, nil
}
