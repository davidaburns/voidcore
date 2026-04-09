FROM golang:1.26.0-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata
RUN adduser -D -g '' appuser

WORKDIR /build

COPY go.mod go.sum ./

RUN go mod download
RUN go mod verify

COPY . .

ARG BUILD_IMPORT=unknown
ARG BUILD_NAME=unknown
ARG BUILD_VERSION=unknown
ARG BUILD_NUMBER=unknown
ARG BUILD_COMMIT=unknown
ARG BUILD_TIME=unknown

RUN cp ./conf/${BUILD_NAME}.conf.toml /build/
ARG BUILD_LDFLAGS="-w -s -X $(BUILD_IMPORT)/internal/config.Version=$(BUILD_VERSION) \
           -X $(BUILD_IMPORT)/internal/config.BuildNumber=$(BUILD_NUMBER) \
           -X $(BUILD_IMPORT)/internal/config.Commit=$(BUILD_COMMIT) \
           -X $(BUILD_IMPORT)/internal/config.BuildTime=$(BUILD_TIME)"

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="${BUILD_LDFLAGS}" \
    -a -installsuffix cgo \
    -o app ./cmd/${BUILD_NAME}

FROM scratch

ARG BUILD_NAME=unknown

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /build/app /app
COPY --from=builder /build/${BUILD_NAME}.conf.toml /${BUILD_NAME}.conf.toml

USER appuser

EXPOSE 3724
EXPOSE 8085
EXPOSE 8080

ENTRYPOINT ["/app"]
