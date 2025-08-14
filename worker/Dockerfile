# This Dockerfile creates a minimal, production-ready container for the database worker.
# --- Build Stage ---
# Use the official Go image to build the application binary.
FROM golang:1.25-alpine AS builder

# Install git, which is needed to fetch Go modules.
RUN apk add --no-cache git

# Set the working directory inside the container.
WORKDIR /app

# Copy Go module files and download dependencies.
COPY go.mod ./
COPY go.sum ./
RUN go mod download

# Copy the rest of the application source code.
COPY *.go ./

# Build the Go application. CGO_ENABLED=0 is important for a static binary.
# -ldflags="-w -s" strips debug information, reducing the binary size.
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-w -s" -o /main .

# --- Final Stage ---
# Use a minimal base image for the final container.
# We need `ca-certificates` for secure connections if required.
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /

# Copy the built binary from the 'builder' stage.
COPY --from=builder /main /main

# This is the command that will be run when the container starts.
ENTRYPOINT ["/main"]
