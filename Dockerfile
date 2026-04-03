# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
# If go.sum exists, you can add it here too: COPY go.sum ./
# RUN go mod download 

COPY main.go ./

# Build the Go app statically
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o myproxy .

# Final stage
FROM alpine:latest

WORKDIR /root/

# Copy the Pre-built binary file from the previous stage
COPY --from=builder /app/myproxy .

# Command to run the executable
ENTRYPOINT ["./myproxy"]
