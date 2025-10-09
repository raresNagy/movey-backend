FROM golang:1.25

WORKDIR /usr/src/app

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -v -o /usr/local/bin/app ./cmd/server/

# Expose the port the app listens on (for documentation; mapping is done in compose)
EXPOSE 8080

# Use the absolute path to the built binary to avoid PATH issues
CMD ["/usr/local/bin/app"]
