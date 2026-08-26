FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/dengta-field ./cmd/server

FROM alpine:3.22
RUN addgroup -S dengta && adduser -S -G dengta dengta
WORKDIR /app
COPY --from=build /out/dengta-field /usr/local/bin/dengta-field
RUN mkdir -p /app/data && chown -R dengta:dengta /app
USER dengta
EXPOSE 8080
ENV DENGTA_ADDR=0.0.0.0:8080 DENGTA_DATA_PATH=/app/data/dengta.json
ENTRYPOINT ["dengta-field"]
