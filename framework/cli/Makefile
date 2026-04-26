BINARY := ulk
BUILD_DIR := dist

.PHONY: build test release-dry clean

build:
	go build -o $(BUILD_DIR)/$(BINARY) .

test:
	go test ./...

release-dry:
	goreleaser build --snapshot --clean

clean:
	rm -rf $(BUILD_DIR)
