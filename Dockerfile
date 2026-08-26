# syntax=docker/dockerfile:1

ARG GO_IMAGE=golang:1.27-alpine
ARG RUNTIME_IMAGE=alpine:3.22

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS build
ARG TARGETOS
ARG TARGETARCH
ARG GOPROXY=https://proxy.golang.org,direct
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 \
    GOOS=${TARGETOS:-linux} \
    GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    GOPROXY=${GOPROXY} \
    go build -trimpath -ldflags="-s -w" -o /out/dengta-field ./cmd/server

FROM ${RUNTIME_IMAGE}
RUN addgroup -S dengta && adduser -S -G dengta dengta
WORKDIR /app
COPY --from=build /out/dengta-field /usr/local/bin/dengta-field
RUN mkdir -p /app/data && chown -R dengta:dengta /app
USER dengta
EXPOSE 8080
ENV DENGTA_ADDR=0.0.0.0:8080 DENGTA_DATA_PATH=/app/data/dengta.json
ENTRYPOINT ["dengta-field"]
