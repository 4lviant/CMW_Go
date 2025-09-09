# Use the official Go image based on Debian Bullseye (amd64 architecture)
FROM golang:1.20 as builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files to the container
COPY go.mod go.sum ./

# Copy the .env file to the container
COPY .env .

# Download Go module dependencies
RUN go mod download

# Copy the rest of the application source code to the container
COPY . .

# Install Swag for Swagger documentation generation
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Generate Swagger documentation
RUN swag init -g main.go

# Build the application binary
RUN go build -o /smi-case-management-api

# Use Debian Bookworm slim image for the final runtime image
FROM debian:bookworm-slim

# Set Timezone Environment Variable
ENV TZ=Asia/Jakarta
# Install tzdata and set timezone
RUN apt-get update && apt-get install -y tzdata && \
    ln -sf /usr/share/zoneinfo/$TZ /etc/localtime && \
    echo $TZ > /etc/timezone && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

# Copy the built binary and Swagger docs from the builder stage to the runtime image
COPY --from=builder /smi-case-management-api /smi-case-management-api
COPY --from=builder /app/docs /app/docs
COPY --from=builder /app/.env .env

# Set the command to run when the container starts
ENTRYPOINT ["/smi-case-management-api"]
