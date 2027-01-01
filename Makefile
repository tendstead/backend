.PHONY: deps fmt check check-local
deps:
	go mod download
fmt:
	gofmt -w health logging metrics httpserver
check-local:
	test -z "$$(gofmt -l health logging metrics httpserver)"
	go vet ./...
	go test -race ./...
check: check-local
	go mod verify
	go mod tidy -diff
