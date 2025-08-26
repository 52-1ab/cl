.PHONY: so clean test

test:
	go test github.com/52-1ab/cl -v

# Linux .so
so:
	GOOS=linux GOARCH=amd64 go build -v -buildmode=c-shared -o ./dist/libcommonlibrary.so cmd/capi.go

wasm:
	GOOS=js GOARCH=wasm go build -o ./dist/commonlibrary.wasm ./cmd/wasm/wasm.go

clean:
	rm -rf ./dist
