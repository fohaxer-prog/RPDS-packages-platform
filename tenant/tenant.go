// Package tenant provides tenant context primitives for SaaS readiness.
package tenant

import (
	"context"
	"net/http"
	"regexp"
	"strings"
)

const (
	HeaderTenantID   = "X-Tenant-Id"
	DefaultTenantID  = "default"
	HeaderTenantMode = "X-Tenant-Mode"
)

type contextKey string

const tenantKey contextKey = "tenant_id"

var tenantIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{1,62}$`)

// ResolveTenantID returns tenant id from request header, falling back to default.
func ResolveTenantID(r *http.Request) (tenantID string, explicit bool) {
	value := strings.TrimSpace(r.Header.Get(HeaderTenantID))
	if value == "" {
		return DefaultTenantID, false
	}
	return value, true
}

// IsValidID verifies tenant id format for header and routing safety.
func IsValidID(tenantID string) bool {
	value := strings.TrimSpace(tenantID)
	if value == "" {
		return false
	}
	return tenantIDPattern.MatchString(value)
}

// IntoContext stores tenant id in context for service/repository access.
func IntoContext(ctx context.Context, tenantID string) context.Context {
	if strings.TrimSpace(tenantID) == "" {
		tenantID = DefaultTenantID
	}
	return context.WithValue(ctx, tenantKey, tenantID)
}

// FromContext retrieves tenant id from context.
func FromContext(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(tenantKey).(string)
	if !ok || strings.TrimSpace(value) == "" {
		return "", false
	}
	return value, true
}
