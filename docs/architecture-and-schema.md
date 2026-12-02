# SentinelAI — Core Architecture, Schema & Ingestion Contract

## 1. Service Flow (v1 Core)
Synthetic Event Generator (Python)
  -> POST /api/v1/events -> ingest-go (Validate, Normalise, Persist)
  -> PostgreSQL (security_events)
  -> detection-go (Rule-based threat detection) + ml-engine (Isolation Forest)
  -> PostgreSQL (alerts, alert_events)
  -> React Dashboard (Analyst triage & audit_logs)

## 2. Ingestion API Contract

### Endpoint
`POST /api/v1/events`

### Headers
- `Content-Type: application/json`
- `X-API-Key: <ingest-key>` (for event producers)

### Request Body (Max size: 1 MB)
```json
{
  "event_type": "login_failed",
  "username": "alice",
  "source_ip": "192.0.2.10",
  "timestamp": "2026-12-02T10:00:00Z",
  "metadata": {
    "user_agent": "Mozilla/5.0",
    "service": "vpn-gateway"
  }
}