#include <Arduino.h>
#include <WiFi.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>

static const char* WIFI_SSID = "YOUR_WIFI_SSID";
static const char* WIFI_PASSWORD = "YOUR_WIFI_PASSWORD";
static const char* MQTT_BROKER = "159.223.107.60";
static const uint16_t MQTT_PORT = 1884;
static const char* MQTT_TOPIC = "nodes/esp32-001";
static const char* GROUP_NAME = "greenhouse-a";
static const char* PASSCODE = "123456";

WiFiClient wifiClient;
PubSubClient mqttClient(wifiClient);


unsigned long lastPublish = 0;

void connectWifi() {
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  while (WiFi.status() != WL_CONNECTED) {
    delay(200);
  }
}

void connectMqtt() {
  mqttClient.setServer(MQTT_BROKER, MQTT_PORT);
  while (!mqttClient.connected()) {
    String clientId = "esp32-" + String((uint32_t)ESP.getEfuseMac(), HEX);
    mqttClient.connect(clientId.c_str());
    if (!mqttClient.connected()) {
      delay(1000);
    }
  }
}

void publishTelemetry() {
  StaticJsonDocument<256> doc;
  doc["groupName"] = GROUP_NAME;
  doc["passcode"] = PASSCODE;

  JsonObject data = doc.createNestedObject("data");
  data["temperature"] = 24.8;
  data["humidity"] = 61.2;
  data["battery"] = 87;

  char payload[256];
  size_t len = serializeJson(doc, payload);
  mqttClient.publish(MQTT_TOPIC, payload, len);
}

void setup() {
  Serial.begin(115200);
  connectWifi();
  connectMqtt();
}

void loop() {
  if (!mqttClient.connected()) {
    connectMqtt();
  }
  mqttClient.loop();

  if (millis() - lastPublish > 5000) {
    lastPublish = millis();
    publishTelemetry();
  }
}

