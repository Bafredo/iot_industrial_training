package inbound

import "mqtt-infrastructure-demo/backend/internal/domain"

type MessageListener interface {
	HandleMessage(domain.NodeMessage) error
}

