BINARY := vanity-address

.PHONY: build test fmt vet clean

build:
	go build -o bin/$(BINARY) .

test:
	go test ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

clean:
	rm -rf bin dist
