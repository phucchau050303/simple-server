# syntax=docker/dockerfile:1

FROM golang:1.26.8-alpine AS builder

# Set destination for COPY
WORKDIR /app

# Download Go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

#Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/registration-server

# Runtime stage
FROM alpine:3.22

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/server /app/server


# Optional:
# To bind to a TCP port, runtime parameters must be supplied to the docker command.
# But we can document in the Dockerfile what ports
# the application is going to listen on by default.
# https://docs.docker.com/reference/dockerfile/#expose
EXPOSE 8080

ENTRYPOINT ["/app/server"]

#RUN
CMD ["/app/server"]

