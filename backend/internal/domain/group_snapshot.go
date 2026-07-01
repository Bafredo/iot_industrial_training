package domain

import "encoding/json"

type GroupSnapshot struct {
	GroupName    string          `json:"groupName"`
	Data         json.RawMessage `json:"data"`
	Topic        string          `json:"topic,omitempty"`
	MessageCount  int             `json:"messageCount"`
	LastSeen      string          `json:"lastSeen"`
	ReceivedAtUTC string          `json:"receivedAtUtc"`
}

