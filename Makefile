build:
	go build -o goboxd ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./...

lint:
	go vet ./...
