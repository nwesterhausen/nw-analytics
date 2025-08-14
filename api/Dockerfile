# api/Dockerfile
# This Dockerfile creates a minimal, production-ready container for the API server.

# --- Build Stage ---
# Use the official Go image to build the application binary.
FROM golang:1.25-alpine AS builder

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
FROM alpine:latest

# Set the working directory.
WORKDIR /

# Copy the built binary from the 'builder' stage.
COPY --from=builder /main /main

# Expose the port the server will run on.
EXPOSE 8080

# This is the command that will be run when the container starts.
ENTRYPOINT ["/main"]
