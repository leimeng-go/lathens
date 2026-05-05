# Build variables
BINARY_NAME=proxy
BUILD_DIR=build
DIST_DIR=athens/cmd/proxy/dist
ATHENS_DIR=athens
CMD_DIR=cmd/$(BINARY_NAME)
MAIN_GO=$(CMD_DIR)/main.go

# Go variables
GO?=go
GOENV=CGO_ENABLED=0
GOFLAGS_PROD?=-v -tags prod
GOFLAGS_DEV?=-v

# Version
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GIT_COMMIT=$(shell git rev-parse --short=8 HEAD 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date +%FT%T%z)
GO_VERSION=$(shell go version 2>/dev/null | awk '{print $$3}' || echo "unknown")
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.gitCommit=$(GIT_COMMIT) -X main.buildTime=$(BUILD_TIME) -X main.goVersion=$(GO_VERSION)"

# OS detection 
UNAME_S:=$(shell uname -s)
UNAME_M:=$(shell uname -m)

# Platform-specific settings
ifeq ($(UNAME_S),Linux)
	PLATFORM=linux
	ifeq ($(UNAME_M),x86_64)
		ARCH=amd64
	else ifeq ($(UNAME_M),aarch64)
		ARCH=arm64
	else ifeq ($(UNAME_M),loongarch64)
		ARCH=loong64
	else ifeq ($(UNAME_M),riscv64)
		ARCH=riscv64
	else
		ARCH=$(UNAME_M)
	endif
else ifeq ($(UNAME_S),Darwin)
	PLATFORM=darwin
	ifeq ($(UNAME_M),x86_64)
		ARCH=amd64
	else ifeq ($(UNAME_M),arm64)
		ARCH=arm64
	else
		ARCH=$(UNAME_M)
	endif
else
	PLATFORM=$(UNAME_S)
	ARCH=$(UNAME_M)
endif
    
BINARY_PATH=$(BUILD_DIR)/$(BINARY_NAME)-$(PLATFORM)-$(ARCH)

build: build-ui
	@echo "Building $(BINARY_NAME) for $(PLATFORM)/$(ARCH) (production mode)..."
	@mkdir -p $(BUILD_DIR)
	cd $(ATHENS_DIR) && $(GOENV) $(GO) build $(GOFLAGS_PROD) $(LDFLAGS) -o ../$(BINARY_PATH) ./$(CMD_DIR)
	@echo "Build complete: $(BINARY_PATH)"
	@ln -sf $(BINARY_NAME)-$(PLATFORM)-$(ARCH) $(BUILD_DIR)/$(BINARY_NAME)

build-ui: udeps
	@echo "Building UI..."
	@cd ui && pnpm run build
	@echo "UI build complete."

dev:
	@echo "Starting development server (with frontend proxy)..."
	@echo "Please ensure frontend dev server is running: cd ui && pnpm run dev"
	@cd $(ATHENS_DIR) && $(GO) run $(GOFLAGS_DEV) ./$(CMD_DIR)

dev-ui:
	@echo "Starting frontend dev server..."
	@cd ui && pnpm run dev

clean: clean_build clean_deps

clean_build: 
	@echo "Cleaning build directory..."
	@rm -rf $(BUILD_DIR)
	@rm -rf $(DIST_DIR)
	@echo "Cleaning complete."
	
clean_deps:
	@echo "Cleaning dependencies..."
	@rm -rf ui/node_modules
	@rm -rf ui/pnpm-lock.yaml
	@echo "Dependencies cleaned."

deps: gdeps udeps

gdeps:
	@echo "Installing go dependencies..."
	@cd $(ATHENS_DIR) && go mod tidy

udeps:
	@echo "Installing react dependencies..."
	@cd ui && pnpm install