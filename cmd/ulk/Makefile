BIN      = ../../bin/ulk
MODULE   = github.com/izo/ulk
LDFLAGS  = -s -w

.PHONY: build clean cross install

build:
	go build -ldflags "$(LDFLAGS)" -o $(BIN) .

install: build
	cp $(BIN) /usr/local/bin/ulk

clean:
	rm -f $(BIN) ../../bin/ulk-*

# Cross-compilation pour GitHub Releases
cross:
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o ../../bin/ulk-darwin-arm64 .
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o ../../bin/ulk-darwin-amd64 .
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o ../../bin/ulk-linux-amd64 .
	GOOS=linux   GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o ../../bin/ulk-linux-arm64 .
