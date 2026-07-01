package main

import (
	"log"
	"os"

	"mqtt-infrastructure-demo/backend/internal/app"
)

func main() {
	cfg := app.Config{
		HTTPAddr:        getenv("HTTP_ADDR", ":8080"),
		MQTTBrokerURL:   getenv("MQTT_BROKER_URL", "tcp://localhost:1883"),
		MQTTClientID:    getenv("MQTT_CLIENT_ID", "mqtt-bridge"),
		MQTTTopic:       getenv("MQTT_TOPIC", "nodes/#"),
		DefaultPasscode: getenv("DEFAULT_GROUP_PASSCODE", "123456"),
		GroupPasscodes:  getenv("GROUP_PASSCODES", ""),
		WSAllowedOrigin: getenv("WS_ALLOWED_ORIGIN", "http://localhost:5173"),
	}

	bootstrap, err := app.NewBootstrap(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := bootstrap.Run(); err != nil {
		log.Fatal(err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
