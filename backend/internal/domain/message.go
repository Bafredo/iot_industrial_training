package domain

import "encoding/json"

type NodeMessage struct {
	GroupName string          `json:"groupName"`
	Passcode  string          `json:"passcode"`
	Data      json.RawMessage `json:"data"`
	Topic     string          `json:"topic,omitempty"`
}

