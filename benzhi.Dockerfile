FROM golang:1.23.0-bookworm

ENV GOTOOLCHAIN=local
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends nodejs npm \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod ./
RUN go mod download

COPY . .
RUN cd frontend && npm install && npm run build
RUN go build ./...

CMD ["bash"]
