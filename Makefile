.PHONY: all clean linux windows agent-all proxy-all

# Variables
BINARY_NAME=gotunnel
BUILD_DIR=build
LDFLAGS=-s -w -extldflags "-static"

all: proxy-all agent-all

# Proxy binaries
proxy-all: proxy-linux proxy-windows

proxy-linux:
	@echo "Building Linux proxy..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/proxy-linux-amd64 proxy.go

proxy-windows:
	@echo "Building Windows proxy..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/proxy-windows-amd64.exe proxy.go

# Agent binaries
agent-all: agent-linux-amd64 agent-linux-arm64 agent-linux-arm agent-windows-amd64 agent-windows-386

agent-linux-amd64:
	@echo "Building Linux agent (amd64)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/agent-linux-amd64 agent.go

agent-linux-arm64:
	@echo "Building Linux agent (arm64)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/agent-linux-arm64 agent.go

agent-linux-arm:
	@echo "Building Linux agent (arm)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=arm go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/agent-linux-arm agent.go

agent-windows-amd64:
	@echo "Building Windows agent (amd64)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/agent-windows-amd64.exe agent.go

agent-windows-386:
	@echo "Building Windows agent (386)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/agent-windows-386.exe agent.go

# Quick build for testing
quick:
	@echo "Building quick test binaries..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/proxy proxy.go
	CGO_ENABLED=0 go build -a -ldflags '$(LDFLAGS)' -o $(BUILD_DIR)/agent agent.go

clean:
	@echo "Cleaning build directory..."
	@rm -rf $(BUILD_DIR)

help:
	@echo "GoTunnel Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  all          - Build all binaries (default)"
	@echo "  proxy-all    - Build all proxy binaries"
	@echo "  agent-all    - Build all agent binaries"
	@echo "  quick        - Build native binaries for testing"
	@echo "  clean        - Remove build directory"
	@echo ""
	@echo "Individual targets:"
	@echo "  proxy-linux, proxy-windows"
	@echo "  agent-linux-amd64, agent-linux-arm64, agent-linux-arm"
	@echo "  agent-windows-amd64, agent-windows-386"
