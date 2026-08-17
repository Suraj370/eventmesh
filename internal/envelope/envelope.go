package envelope

import (
	"encoding/json"
	"time"
)

// Event is the wire format every service in the mesh publishes and consumes.
// Payload is kept as raw JSON (not a flat string) so the schema registry can
// validate structure, and so consumers can decode it into a typed struct.
type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	Source    string          `json:"source"`
	Payload   json.RawMessage `json:"payload"`
	Timestamp time.Time       `json:"timestamp"`
}
