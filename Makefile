.PHONY: deps fmt check check-local
deps:
	go mod download
fmt:
	gofmt -w health logging metrics
check-local:
	test -z "$$(gofmt -l health logging metrics)"
	go vet ./...
	go test -race ./...
check: check-local
	go mod verify
	go mod tidy -diff
