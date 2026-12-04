GO ?= go
BIN := cmd/void_cascador
export CGO_ENABLED := 1

.PHONY: build run test vet clean
build:
	mkdir -p $(dir $(BIN))
	$(GO) build -trimpath -o $(BIN) .

run: build
	./$(BIN) $(ARGS)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

clean:
	rm -f $(BIN)
