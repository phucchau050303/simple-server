# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.26.8-alpine AS builder

#Set destination for COPY
WORKDIR /app

#Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

#Build the docker image
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/temporal-worker

# Runtime stage
FROM gcr.io/distroless/static-debian12:nonroot


COPY --from=builder /app/server /app/server

USER nonroot:nonroot

ENTRYPOINT ["/app/server"]
