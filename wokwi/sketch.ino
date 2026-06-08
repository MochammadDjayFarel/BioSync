/*
 * sketch.ino - Simulasi ESP32 BioSync untuk Wokwi
 * Membaca potentiometer (MQ-7, MQ-135, pH) via ADC lalu kirim ke MQTT broker
 * Tanpa library eksternal — hanya WiFi bawaan ESP32
 *
 * Diagram: pin D34 (MQ-7), D35 (MQ-135), D32 (pH)
 */

#include <WiFi.h>
#include <time.h>

// 1 = HiveMQ Cloud (sama dengan backend/.env), 0 = broker publik testing
#ifndef MQTT_USE_TLS
#define MQTT_USE_TLS 1
#endif

#if MQTT_USE_TLS
#include <WiFiClientSecure.h>
#else
#include <WiFiClient.h>
#endif

// ============================================================
// KONFIGURASI
// ============================================================

const char* WIFI_SSID     = "Wokwi-GUEST";
const char* WIFI_PASSWORD = "";

#if MQTT_USE_TLS
// Harus sama persis dengan MQTT_BROKER di backend/.env
const char* MQTT_HOST     = "fbf4856b5e324a748c21f2e925428c1d.s1.eu.hivemq.cloud";
const int   MQTT_PORT     = 8883;
const char* MQTT_USER     = "biosync";
const char* MQTT_PASSWORD = "BioSync567";
#else
const char* MQTT_HOST     = "broker.hivemq.com";
const int   MQTT_PORT     = 1883;
const char* MQTT_USER     = "";
const char* MQTT_PASSWORD = "";
#endif

const char* MQTT_CLIENT_ID = "biosync-esp32-wokwi-001";
// UUID device dari database — ganti sesuai device kamu (satu pasang tanda kutip saja)
const char* DEVICE_ID      = "cdf4fc07-7b4c-46e0-a9de-4bf5dddef243";

const uint8_t PIN_MQ7   = 34;
const uint8_t PIN_MQ135 = 35;
const uint8_t PIN_PH    = 32;

const unsigned long SEND_INTERVAL    = 30000;
const unsigned long MQTT_RETRY_DELAY = 5000;
const uint8_t       ADC_SAMPLES      = 8;

// ============================================================
// VARIABEL GLOBAL
// ============================================================

#if MQTT_USE_TLS
WiFiClientSecure mqttClient;
#else
WiFiClient mqttClient;
#endif

bool mqttConnected          = false;
unsigned long lastSendTime  = 0;
unsigned long lastMqttAttempt = 0;
int readingCount            = 0;

// ============================================================
// MQTT PROTOKOL (tanpa PubSubClient)
// ============================================================

int mqttEncodeLength(uint8_t* buf, int length) {
  int i = 0;
  do {
    uint8_t encoded = length % 128;
    length /= 128;
    if (length > 0) {
      encoded |= 0x80;
    }
    buf[i++] = encoded;
  } while (length > 0);
  return i;
}

void mqttWriteByte(uint8_t value) {
  mqttClient.write(value);
}

void mqttWriteString(const char* value) {
  uint16_t len = strlen(value);
  mqttWriteByte((uint8_t)(len >> 8));
  mqttWriteByte((uint8_t)(len & 0xFF));
  mqttClient.write((const uint8_t*)value, len);
}

bool mqttWaitConnack(unsigned long timeoutMs) {
  unsigned long start = millis();
  while (mqttClient.available() < 4 && millis() - start < timeoutMs) {
    delay(10);
  }
  if (mqttClient.available() < 4) {
    return false;
  }

  uint8_t response[4];
  mqttClient.readBytes(response, 4);
  return response[0] == 0x20 && response[3] == 0x00;
}

bool mqttConnect() {
  if (mqttClient.connected()) {
    mqttClient.stop();
  }

  Serial.printf("[MQTT] Menghubungkan ke %s:%d...", MQTT_HOST, MQTT_PORT);
  if (!mqttClient.connect(MQTT_HOST, MQTT_PORT)) {
    Serial.println(" gagal (TCP)");
    mqttConnected = false;
    return false;
  }

  const char* protocolName = "MQTT";
  uint8_t protocolLevel    = 4;
  uint8_t connectFlags     = 0x02; // clean session
  bool hasUser             = strlen(MQTT_USER) > 0;
  bool hasPass             = strlen(MQTT_PASSWORD) > 0;

  if (hasUser) connectFlags |= 0x80;
  if (hasPass) connectFlags |= 0x40;

  int remaining = 2 + strlen(protocolName) + 1 + 1 + 2
                + 2 + strlen(MQTT_CLIENT_ID);
  if (hasUser) remaining += 2 + strlen(MQTT_USER);
  if (hasPass) remaining += 2 + strlen(MQTT_PASSWORD);

  uint8_t header[6];
  header[0] = 0x10;
  int lenBytes = mqttEncodeLength(&header[1], remaining);
  mqttClient.write(header, 1 + lenBytes);

  mqttWriteString(protocolName);
  mqttWriteByte(protocolLevel);
  mqttWriteByte(connectFlags);
  mqttWriteByte(0x00);
  mqttWriteByte(60); // keepalive 60 detik
  mqttWriteString(MQTT_CLIENT_ID);

  if (hasUser) mqttWriteString(MQTT_USER);
  if (hasPass) mqttWriteString(MQTT_PASSWORD);

  if (!mqttWaitConnack(5000)) {
    Serial.println(" gagal (CONNACK)");
    mqttClient.stop();
    mqttConnected = false;
    return false;
  }

  Serial.println(" terhubung");
  mqttConnected = true;
  return true;
}

bool mqttPublish(const char* topic, const char* payload) {
  if (!mqttConnected || !mqttClient.connected()) {
    mqttConnected = false;
    return false;
  }

  int remaining = 2 + strlen(topic) + strlen(payload);

  uint8_t header[6];
  header[0] = 0x30; // PUBLISH QoS 0
  int lenBytes = mqttEncodeLength(&header[1], remaining);
  mqttClient.write(header, 1 + lenBytes);

  mqttWriteString(topic);
  mqttClient.write((const uint8_t*)payload, strlen(payload));
  return true;
}

void mqttDisconnect() {
  if (mqttClient.connected()) {
    uint8_t packet[] = {0xE0, 0x00};
    mqttClient.write(packet, 2);
    mqttClient.stop();
  }
  mqttConnected = false;
}

// ============================================================
// WIFI & SENSOR
// ============================================================

void connectWiFi() {
  if (WiFi.status() == WL_CONNECTED) {
    return;
  }

  Serial.printf("[WiFi] Menghubungkan ke %s", WIFI_SSID);
  WiFi.mode(WIFI_STA);
  WiFi.disconnect();
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);

  for (int i = 0; i < 30 && WiFi.status() != WL_CONNECTED; i++) {
    delay(500);
    Serial.print(".");
  }

  if (WiFi.status() == WL_CONNECTED) {
    Serial.printf("\n[WiFi] Terhubung — IP: %s\n", WiFi.localIP().toString().c_str());
  } else {
    Serial.println("\n[WiFi] Gagal, coba lagi...");
  }
}

uint16_t readADC(uint8_t pin) {
  uint32_t total = 0;
  for (uint8_t i = 0; i < ADC_SAMPLES; i++) {
    total += analogRead(pin);
    delayMicroseconds(200);
  }
  return total / ADC_SAMPLES;
}

float adcToSensor(uint16_t raw, float minVal, float maxVal) {
  return minVal + (raw / 4095.0f) * (maxVal - minVal);
}

String getTimestamp() {
  time_t now = time(nullptr);

  if (now < 1000000000) {
    unsigned long seconds = millis() / 1000;
    char buf[25];
    snprintf(buf, sizeof(buf), "2024-01-01T%02u:%02u:%02uZ",
             (unsigned)((seconds / 3600) % 24),
             (unsigned)((seconds / 60) % 60),
             (unsigned)(seconds % 60));
    return String(buf);
  }

  struct tm* timeInfo = gmtime(&now);
  char buf[25];
  strftime(buf, sizeof(buf), "%Y-%m-%dT%H:%M:%SZ", timeInfo);
  return String(buf);
}

// ============================================================
// KIRIM DATA
// ============================================================

void sendSensorData() {
  if (!mqttConnected) {
    Serial.println("[MQTT] Belum terhubung, data tidak dikirim");
    return;
  }

  readingCount++;

  uint16_t rawMQ7   = readADC(PIN_MQ7);
  uint16_t rawMQ135 = readADC(PIN_MQ135);
  uint16_t rawPH    = readADC(PIN_PH);

  float mq7Value   = constrain(adcToSensor(rawMQ7, 1.0f, 1000.0f), 1.0f, 1000.0f);
  float mq135Value = constrain(adcToSensor(rawMQ135, 10.0f, 1000.0f), 10.0f, 1000.0f);
  float phValue    = constrain(adcToSensor(rawPH, 0.0f, 14.0f), 0.0f, 14.0f);

  char timestamp[25];
  strncpy(timestamp, getTimestamp().c_str(), sizeof(timestamp) - 1);
  timestamp[sizeof(timestamp) - 1] = '\0';

  char topic[80];
  snprintf(topic, sizeof(topic), "biosync/devices/%s/data", DEVICE_ID);

  char payload[256];
  snprintf(payload, sizeof(payload),
           "{\"device_id\":\"%s\",\"mq7_value\":%.2f,\"mq135_value\":%.2f,"
           "\"ph_value\":%.2f,\"recorded_at\":\"%s\"}",
           DEVICE_ID, mq7Value, mq135Value, phValue, timestamp);

  bool success = mqttPublish(topic, payload);

  Serial.println("-------------------------------------------");
  Serial.printf("[%d] %s\n", readingCount, success ? "Data terkirim" : "Gagal kirim");
  Serial.printf("  Topic  : %s\n", topic);
  Serial.printf("  MQ-7   : %.2f ppm  (pin %d, raw %u)\n", mq7Value, PIN_MQ7, rawMQ7);
  Serial.printf("  MQ-135 : %.2f ppm  (pin %d, raw %u)\n", mq135Value, PIN_MQ135, rawMQ135);
  Serial.printf("  pH     : %.2f      (pin %d, raw %u)\n", phValue, PIN_PH, rawPH);
  Serial.printf("  Waktu  : %s\n", timestamp);
  Serial.printf("  JSON   : %s\n", payload);
  Serial.println("-------------------------------------------");
}

// ============================================================
// SETUP & LOOP
// ============================================================

void setup() {
  Serial.begin(115200);
  delay(500);

  Serial.println();
  Serial.println("===========================================");
  Serial.println("  BioSync ESP32 Simulator - Wokwi");
  Serial.println("===========================================");

  analogReadResolution(12);
  analogSetPinAttenuation(PIN_MQ7, ADC_11db);
  analogSetPinAttenuation(PIN_MQ135, ADC_11db);
  analogSetPinAttenuation(PIN_PH, ADC_11db);

#if MQTT_USE_TLS
  mqttClient.setInsecure();
#endif

  connectWiFi();

  configTime(0, 0, "pool.ntp.org", "time.nist.gov");
  Serial.print("[NTP] Sinkronisasi waktu");
  for (int i = 0; i < 20 && time(nullptr) < 1000000000; i++) {
    delay(500);
    Serial.print(".");
  }
  Serial.println(time(nullptr) >= 1000000000 ? " OK" : " timeout (pakai fallback)");

  Serial.println("[SETUP] Selesai — putar potentiometer untuk ubah nilai sensor");
  Serial.printf("[SETUP] Pin ADC: MQ-7=%d, MQ-135=%d, pH=%d\n\n", PIN_MQ7, PIN_MQ135, PIN_PH);
}

void loop() {
  if (WiFi.status() != WL_CONNECTED) {
    mqttDisconnect();
    connectWiFi();
    return;
  }

  if (!mqttConnected || !mqttClient.connected()) {
    mqttConnected = false;
    unsigned long now = millis();
    if (now - lastMqttAttempt >= MQTT_RETRY_DELAY) {
      lastMqttAttempt = now;
      mqttConnect();
    }
    return;
  }

  unsigned long now = millis();
  if (lastSendTime == 0 || now - lastSendTime >= SEND_INTERVAL) {
    lastSendTime = now;
    sendSensorData();
  }
}
