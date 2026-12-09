package model
import "time"
var Allowedtypes = map[string]struct{}{
	"login_success": {},
	"login_failed": {},
	"password_changed": {},
	"account_locked": {},
	"suspicious_login": {},
}
type IngestEventRequest struct {
	EventType string         `json:"event_type"`
	Username string          `json:"username"`
	Sourceip string          `json:"source_ip"`
	Timestamp string         `json:"timestamp"`
	Metadata  map[string]any `json:"matadata,omitempty"`
}
 type Securityevent struct {
	Eventid  string          `json:"event_id"`
	EventType string         `json:"event_type"`
	Username string          `json:"username"`
	Sourceip string          `json:"source_ip"`
	OccurredAt time.Time     `json:"occurred_at"`
	Metadata  map[string]any `json:"matadata,omitempty"`
 }
