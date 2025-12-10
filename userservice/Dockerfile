# -----------------------------
# 1) Build Stage
# -----------------------------
FROM golang:1.25.4-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

# Cache go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire project
COPY . .

# Build the final binary
RUN CGO_ENABLED=0 GOOS=linux go build -o userservice .

# -----------------------------
# 2) Runtime Stage
# -----------------------------
FROM alpine:3.19

WORKDIR /app

# Copy the compiled binary
COPY --from=builder /app/userservice .

# Expose Go service port
EXPOSE 8083

# Run your service
CMD ["./userservice"]
