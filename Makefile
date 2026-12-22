BINARY := my_app_installer
VERSION ?= 0.1.0

.PHONY: build run dry-run test vet fmt check clean

build:
	go build -ldflags "-X main.version=$(VERSION)" -o $(BINARY) .

run: build
	./$(BINARY)

dry-run: build
	./$(BINARY) --dry-run

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

check: fmt vet test

clean:
	rm -f $(BINARY)
