package application

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"mqtt-infrastructure-demo/backend/internal/domain"
	"mqtt-infrastructure-demo/backend/internal/ports/outbound"
)

var ErrUnauthorizedGroup = errors.New("invalid group passcode")

type Service struct {
	groups      outbound.GroupStore
	broadcaster outbound.Broadcaster
	mu          sync.Mutex
	state       map[string]domain.GroupSnapshot
}

func NewService(groups outbound.GroupStore, broadcaster outbound.Broadcaster) *Service {
	return &Service{
		groups:      groups,
		broadcaster: broadcaster,
		state:       map[string]domain.GroupSnapshot{},
	}
}

func (s *Service) HandleMessage(msg domain.NodeMessage) error {
	if msg.GroupName == "" {
		return fmt.Errorf("groupName is required")
	}

	expected, ok := s.groups.PasscodeFor(msg.GroupName)
	if !ok {
		return ErrUnauthorizedGroup
	}
	if expected != msg.Passcode {
		return ErrUnauthorizedGroup
	}

	if !json.Valid(msg.Data) {
		return fmt.Errorf("data must be valid JSON")
	}

	now := time.Now().UTC()

	s.mu.Lock()
	snapshot := domain.GroupSnapshot{
		GroupName:    msg.GroupName,
		Data:         msg.Data,
		Topic:        msg.Topic,
		MessageCount:  s.state[msg.GroupName].MessageCount + 1,
		LastSeen:      now.Format(time.RFC3339),
		ReceivedAtUTC: now.Format(time.RFC3339),
	}
	s.state[msg.GroupName] = snapshot
	payload, err := json.Marshal(s.snapshotListLocked())
	s.mu.Unlock()
	if err != nil {
		return err
	}

	return s.broadcaster.Broadcast(payload)
}

func (s *Service) snapshotListLocked() []domain.GroupSnapshot {
	items := make([]domain.GroupSnapshot, 0, len(s.state))
	for _, item := range s.state {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].LastSeen > items[j].LastSeen
	})
	return items
}

func (s *Service) Snapshot() []domain.GroupSnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotListLocked()
}
