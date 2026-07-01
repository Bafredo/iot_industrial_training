package mqtt

import (
	"encoding/json"
	"fmt"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"mqtt-infrastructure-demo/backend/internal/domain"
	"mqtt-infrastructure-demo/backend/internal/ports/inbound"
)

type SubscriberConfig struct {
	BrokerURL string
	ClientID   string
	Topic      string
}

type Subscriber struct {
	client paho.Client
}

func NewSubscriber(cfg SubscriberConfig, listener inbound.MessageListener) (*Subscriber, error) {
	opts := paho.NewClientOptions().
		AddBroker(cfg.BrokerURL).
		SetClientID(cfg.ClientID).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second)

	opts.OnConnect = func(c paho.Client) {
		token := c.Subscribe(cfg.Topic, 0, func(_ paho.Client, msg paho.Message) {
			var payload domain.NodeMessage
			if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
				return
			}
			payload.Topic = msg.Topic()
			_ = listener.HandleMessage(payload)
		})
		token.Wait()
	}

	client := paho.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("mqtt connect failed: %w", token.Error())
	}

	return &Subscriber{client: client}, nil
}

