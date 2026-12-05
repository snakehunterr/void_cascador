GO ?= go
BIN := cmd/void_cascador
WINDOWS_LDFLAGS := -ldflags=-H=windowsgui
ifeq ($(OS),Windows_NT)
BIN := cmd/void_cascador.exe
BUILD_FLAGS := $(WINDOWS_LDFLAGS)
export CGO_ENABLED := 0
else
export CGO_ENABLED := 1
endif
WINDOWS_ARCH ?= amd64

.PHONY: build run test vet clean
build:
	mkdir -p $(dir $(BIN))
	$(GO) build -trimpath $(BUILD_FLAGS) -o $(BIN) .

run: build
	./$(BIN) $(ARGS)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

clean:
	rm -f $(BIN)


.PHONY: windows
windows:
	mkdir -p cmd
	CGO_ENABLED=0 GOOS=windows GOARCH=$(WINDOWS_ARCH) $(GO) build -trimpath $(WINDOWS_LDFLAGS) -o cmd/void_cascador-windows-$(WINDOWS_ARCH).exe .

.PHONY: release release-files
export TAG
release release-files:
	@bash scripts/release.sh $@
