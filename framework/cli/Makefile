BINARY := ulk
BUILD_DIR := dist

.PHONY: build test release release-dry clean

build:
	go build -o $(BUILD_DIR)/$(BINARY) .

test:
	go test ./...

release:
	@[ -n "$(VERSION)" ] || (echo "Usage: make release VERSION=v6.1.0" >&2; exit 1)
	cd ../.. && scripts/release.sh $(VERSION)

release-dry:
	goreleaser build --snapshot --clean

clean:
	rm -rf $(BUILD_DIR)
