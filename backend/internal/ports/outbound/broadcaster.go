package outbound

type Broadcaster interface {
	Broadcast([]byte) error
}
