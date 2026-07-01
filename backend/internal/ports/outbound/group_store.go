package outbound

type GroupStore interface {
	PasscodeFor(groupName string) (string, bool)
}

