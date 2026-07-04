package blip

import "encoding/json"

type command struct {
	ID       string          `json:"id"`
	Method   string          `json:"method"`
	URI      string          `json:"uri"`
	Type     string          `json:"type,omitempty"`
	Resource json.RawMessage `json:"resource,omitempty"`
}

type envelope struct {
	Status   string          `json:"status"`
	Reason   *reason         `json:"reason,omitempty"`
	Resource json.RawMessage `json:"resource,omitempty"`
}

type reason struct {
	Code        int    `json:"code"`
	Description string `json:"description"`
}
