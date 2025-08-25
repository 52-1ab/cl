.PHONY: build run clean

build:
	GOOS=js GOARCH=wasm go build -o commonlibrary.wasm ../../cmd/wasm/wasm.go

run:
	node example.js

clean:
	rm commonlibrary.wasm
