# syntax=docker/dockerfile:1.7

FROM golang:1.25.2 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p ./bin
RUN CGO_ENABLED=0 GOARCH=amd64 GOOS=linux go build -o ./bin/messagebox ./cmd/messagebox/.

FROM busybox:1.37.0-uclibc AS busybox

FROM gcr.io/distroless/base-debian12 AS release-stage

# Deploy the application binary into a lean image
WORKDIR /app

COPY --from=busybox /bin/sh /bin/sh
COPY --from=builder /app/bin/messagebox /app/messagebox
EXPOSE 7070

USER nonroot:nonroot

ENTRYPOINT ["/bin/sh", "-c", "/app/messagebox"]