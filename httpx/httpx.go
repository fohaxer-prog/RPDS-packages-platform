// Package httpx provides shared HTTP response and query parsing helpers.
package httpx

import (
	"encoding/json"
	"net/http"
	"strconv"

	"pdserver.local/go-platform/packages/platform/brand"
	"pdserver.local/go-platform/packages/platform/tenant"
)

const (
	headerSystemCode = "X-System-Code"
	headerSystemName = "X-System-Name"
	headerAPIVersion = "X-API-Version"
)

// SetStandardHeaders writes API/system metadata headers for observability.
func SetStandardHeaders(w http.ResponseWriter, apiVersion string) {
	w.Header().Set(headerSystemCode, brand.ShortName)
	w.Header().Set(headerSystemName, brand.ProductName)
	if apiVersion != "" {
		w.Header().Set(headerAPIVersion, apiVersion)
	}
}

// SetTenantHeaders exposes tenant id and mode for debugging and observability.
func SetTenantHeaders(w http.ResponseWriter, tenantID string, explicit bool) {
	if tenantID == "" {
		tenantID = tenant.DefaultTenantID
	}
	w.Header().Set(tenant.HeaderTenantID, tenantID)
	if explicit {
		w.Header().Set(tenant.HeaderTenantMode, "explicit")
		return
	}
	w.Header().Set(tenant.HeaderTenantMode, "default")
}

// WriteJSON standardizes JSON responses across services.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// ParseLimit extracts a bounded `limit` query value with sane defaults.
func ParseLimit(r *http.Request, fallback, max int) int {
	if fallback <= 0 {
		fallback = 100
	}
	if max <= 0 {
		max = 1000
	}

	limitRaw := r.URL.Query().Get("limit")
	if limitRaw == "" {
		return fallback
	}
	limit, err := strconv.Atoi(limitRaw)
	if err != nil || limit <= 0 {
		return fallback
	}
	if limit > max {
		return max
	}
	return limit
}
