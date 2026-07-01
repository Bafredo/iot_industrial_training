package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type payload struct {
	GroupName string      `json:"groupName"`
	Passcode  string      `json:"passcode"`
	Data      interface{} `json:"data"`
}

func main() {
	var (
		broker      = flag.String("broker", getenv("MQTT_BROKER_URL", "tcp://localhost:1883"), "MQTT broker URL")
		topic       = flag.String("topic", getenv("MQTT_TOPIC", "nodes/demo"), "MQTT topic")
		group       = flag.String("group", getenv("MQTT_GROUP", "greenhouse-a"), "group name")
		passcode    = flag.String("passcode", getenv("MQTT_PASSCODE", "123456"), "group passcode")
		mode        = flag.String("mode", getenv("MQTT_MODE", "env"), "payload mode: env or distance")
		temperature = flag.Float64("temperature", 24.8, "temperature value")
		humidity    = flag.Float64("humidity", 61.2, "humidity value")
		distance    = flag.Float64("distance", 87.4, "distance value")
		battery     = flag.Int("battery", 87, "battery percentage")
	)
	flag.Parse()

	var data map[string]any
	switch *mode {
	case "distance":
		data = map[string]any{
			"distance":  *distance,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}
	default:
		data = map[string]any{
			"temperature": *temperature,
			"humidity":    *humidity,
			"battery":     *battery,
			"timestamp":   time.Now().UTC().Format(time.RFC3339),
		}
	}

	doc := payload{
		GroupName: *group,
		Passcode:  *passcode,
		Data:      data,
	}

	body, err := json.Marshal(doc)
	if err != nil {
		log.Fatal(err)
	}

	opts := paho.NewClientOptions().
		AddBroker(*broker).
		SetClientID(fmt.Sprintf("mqttpub-%d", time.Now().UnixNano())).
		SetAutoReconnect(false)

	client := paho.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}

	token := client.Publish(*topic, 0, false, body)
	token.Wait()
	if token.Error() != nil {
		log.Fatal(token.Error())
	}

	fmt.Printf("published to %s: %s\n", *topic, string(body))
	client.Disconnect(250)
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
