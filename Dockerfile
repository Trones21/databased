# Builds the collector and API binaries into a small runtime image.
# The same image runs both via different commands (see docker-compose.yml).
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/databased-collector ./cmd/collector \
 && CGO_ENABLED=0 go build -o /out/databased-api ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/databased-collector /usr/local/bin/databased-collector
COPY --from=build /out/databased-api /usr/local/bin/databased-api
COPY examples /app/examples
WORKDIR /app
EXPOSE 8080
CMD ["databased-api"]
