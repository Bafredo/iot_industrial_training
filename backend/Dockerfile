FROM golang:1.22-alpine AS build

WORKDIR /app
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/backend ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/mqttpub ./cmd/mqttpub

FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=build /out/backend /usr/local/bin/backend
COPY --from=build /out/mqttpub /usr/local/bin/mqttpub

EXPOSE 8080

CMD ["backend"]
