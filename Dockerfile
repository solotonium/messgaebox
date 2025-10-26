# syntax=docker/dockerfile:1.7

FROM golang:1.25.2 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/app ./cmd/app

FROM gcr.io/distroless/base-debian12 AS final

WORKDIR /app

COPY --from=builder /out/app /app/app

ENV SERVICE_ADDRESS=:7700
EXPOSE 7700

ENTRYPOINT ["/app/app"]
