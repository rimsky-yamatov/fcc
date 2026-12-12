.PHONY: all test clean

all: bin/fcc

bin/fcc:
	go build -o bin/fcc ./cmd/fcc

test:
	go test ./...

clean:
	rm -rf bin out
