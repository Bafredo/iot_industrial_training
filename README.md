# MQTT Infrastructure Demonstration

Simple end-to-end scaffold for:

- `backend`: Go MQTT-to-WebSocket bridge using hexagonal architecture
- `frontend`: React + Vite + TypeScript + TailwindCSS single page
- `firmware`: ESP32 WROOM DevKit Arduino firmware stub

## Local compose stack

Run the whole demo with Docker:

```bash
docker compose up --build
```

- Frontend: http://localhost:3000
- Backend health: http://localhost:8080/healthz
- MQTT broker: `localhost:1884`

The frontend is built with `VITE_BACKEND_BASE_URL` and converts it to the WebSocket endpoint automatically.

## MQTT publisher tool

The backend image includes a small publisher CLI for repeatable tests:

```bash
docker compose run --rm backend mqttpub -group greenhouse-a -passcode 123456
```

You can also run it locally from the backend folder:

```bash
go run ./cmd/mqttpub -group greenhouse-a -passcode 123456
```

Distance mode:

```bash
go run ./cmd/mqttpub -mode distance -group parking-lot-a -passcode 123456 -distance 87.4
```

## Message contract

The MQTT payload expected by the backend is JSON:

```json
{
  "groupName": "greenhouse-a",
  "passcode": "123456",
  "data": {
    "temperature": 24.8,
    "humidity": 61.2
  }
}
```

The backend validates the group passcode, stores the latest payload per group, then broadcasts the full group snapshot list to connected WebSocket clients.

Each node can publish any valid JSON object under `data`, for example:

- temperature and humidity
- distance
- battery and signal status

Example distance payload:

```json
{
  "groupName": "parking-lot-a",
  "passcode": "123456",
  "data": {
    "distance": 87.4
  }
}
```

You can configure multiple groups with `GROUP_PASSCODES=greenhouse-a:123456,lab-2:abcdef`.

## Folders

- `backend`: Go backend
- `frontend`: React dashboard
- `firmware`: ESP32 firmware
