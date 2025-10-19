run-server:
	go run cmd/main.go

run-client:
	go run internal/client/client.go

.PHONY: run-server run-client