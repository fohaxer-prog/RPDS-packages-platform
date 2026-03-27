// Package audit provides structured audit logging for compliance and operational tracking.
package audit

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// Event represents an auditableproduction event with full context.
type Event struct {
	Timestamp time.Time   `json:"timestamp"`       // RFC3339 timestamp
	EventType string      `json:"eventType"`       // e.g., "batch.event.start", "batch.delivery"
	Service   string      `json:"service"`         // "production", "inventory"
	TenantID  string      `json:"tenantId"`        // Tenant context
	Actor     string      `json:"actor"`           // User/system initiating the action
	Resource  string      `json:"resource"`        // e.g., batchId, trolleyId
	Action    string      `json:"action"`          // e.g., "start", "confirm_nfc", "deliver"
	Status    string      `json:"status"`          // "success" or "failure"
	Details   interface{} `json:"details"`         // Operation-specific data
	Error     string      `json:"error,omitempty"` // Error message if failed
}

// Logger provides audit logging for write operations.
type Logger struct {
	service string // service name embedded in every event
}

// New creates an audit logger for the named service.
func New(service string) *Logger {
	return &Logger{service: service}
}

// LogProduction logs a production operation (events, delivery, notes).
func (l *Logger) LogProduction(ctx context.Context, eventType, action, batchID, tenantID, actor string, details interface{}, err error) {
	l.log(ctx, eventType, l.service, tenantID, actor, batchID, action, details, err)
}

// LogInventory logs an inventory operation (trolley create, location update, etc.).
func (l *Logger) LogInventory(ctx context.Context, eventType, action, resourceID, tenantID, actor string, details interface{}, err error) {
	l.log(ctx, eventType, l.service, tenantID, actor, resourceID, action, details, err)
}

// log is the shared internal logging implementation.
func (l *Logger) log(_ context.Context, eventType, service, tenantID, actor, resource, action string, details interface{}, err error) {
	event := Event{
		Timestamp: time.Now().UTC(),
		EventType: eventType,
		Service:   service,
		TenantID:  tenantID,
		Actor:     actor,
		Resource:  resource,
		Action:    action,
		Status:    "success",
		Details:   details,
	}
	if err != nil {
		event.Status = "failure"
		event.Error = err.Error()
	}
	l.write(event)
}

// write outputs the audit event in structured JSON format.
func (l *Logger) write(event Event) {
	data, _ := json.Marshal(event)
	// In production, this would write to an audit log file or external service
	// For now, use the standard logger with a prefix
	log.Printf("[AUDIT] %s", string(data))
}

// ExtractActor extracts the actor from the request headers.
// It checks X-Actor, X-User-Id, and falls back to "system".
func ExtractActor(r *http.Request) string {
	if v := r.Header.Get("X-Actor"); v != "" {
		return v
	}
	if v := r.Header.Get("X-User-Id"); v != "" {
		return v
	}
	return "system"
}

// ExtractTenant extracts the tenant ID from request context.
// In production, this would parse the X-Tenant-Id header.
func ExtractTenant(ctx context.Context, header string) string {
	if header != "" {
		return header
	}
	return "default"
}
