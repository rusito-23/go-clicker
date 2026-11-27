FROM golang:1.16-alpine

# Setup files
WORKDIR /app

# Build without cgo, the image has no C compiler
ENV CGO_ENABLED=0
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download
RUN go get github.com/githubnemo/CompileDaemon@v1.4.0

# Expose port
EXPOSE 8080

# Entry point specification
ENTRYPOINT CompileDaemon \
--build="go build -o /go-clicker" \
--command=/go-clicker
