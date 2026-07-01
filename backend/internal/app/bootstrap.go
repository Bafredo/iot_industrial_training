package app

import (
	"net/http"
	"strings"
	"time"

	"mqtt-infrastructure-demo/backend/internal/application"
	"mqtt-infrastructure-demo/backend/internal/infra/mqtt"
	"mqtt-infrastructure-demo/backend/internal/infra/memory"
	"mqtt-infrastructure-demo/backend/internal/infra/web"
)

type Config = application.Config

type Bootstrap struct {
	server *http.Server
	mqtt   *mqtt.Subscriber
}

type messagePublisher struct {
	hub *web.Hub
}

func (p messagePublisher) Broadcast(payload []byte) error {
	return p.hub.Broadcast(payload)
}

func NewBootstrap(cfg Config) (*Bootstrap, error) {
	hub := web.NewHub()
	groups := memory.NewGroupStore(parseGroupPasscodes(cfg))
	broadcaster := messagePublisher{hub: hub}
	service := application.NewService(groups, broadcaster)

	mqttAdapter, err := mqtt.NewSubscriber(mqtt.SubscriberConfig{
		BrokerURL: cfg.MQTTBrokerURL,
		ClientID:   cfg.MQTTClientID,
		Topic:      cfg.MQTTTopic,
	}, service)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle("/ws", web.NewWSHandler(hub, cfg.WSAllowedOrigin))
	mux.Handle("/healthz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           web.CORS(mux, cfg.WSAllowedOrigin),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Bootstrap{
		server: server,
		mqtt:   mqttAdapter,
	}, nil
}

func parseGroupPasscodes(cfg Config) map[string]string {
	result := map[string]string{}
	if strings.TrimSpace(cfg.GroupPasscodes) == "" {
		result["default"] = cfg.DefaultPasscode
		return result
	}

	for _, entry := range strings.Split(cfg.GroupPasscodes, ",") {
		parts := strings.SplitN(strings.TrimSpace(entry), ":", 2)
		if len(parts) != 2 {
			continue
		}
		group := strings.TrimSpace(parts[0])
		passcode := strings.TrimSpace(parts[1])
		if group != "" && passcode != "" {
			result[group] = passcode
		}
	}

	if len(result) == 0 {
		result["default"] = cfg.DefaultPasscode
	}

	return result
}

func (b *Bootstrap) Run() error {
	return b.server.ListenAndServe()
}
