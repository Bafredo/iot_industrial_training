package application

type Config struct {
	HTTPAddr         string
	MQTTBrokerURL    string
	MQTTClientID     string
	MQTTTopic        string
	DefaultPasscode  string
	GroupPasscodes   string
	WSAllowedOrigin  string
}
