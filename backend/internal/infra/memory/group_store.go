package memory

import "mqtt-infrastructure-demo/backend/internal/ports/outbound"

type GroupStore struct {
	passcodes map[string]string
}

var _ outbound.GroupStore = (*GroupStore)(nil)

func NewGroupStore(passcodes map[string]string) *GroupStore {
	if passcodes == nil {
		passcodes = map[string]string{}
	}
	return &GroupStore{passcodes: passcodes}
}

func (s *GroupStore) PasscodeFor(groupName string) (string, bool) {
	passcode, ok := s.passcodes[groupName]
	return passcode, ok
}

