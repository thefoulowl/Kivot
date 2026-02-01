#!/bin/bash

echo "Building static binaries for GoTunnel..."

# Create output directory
mkdir -p build

# Build proxy binaries
echo "Building proxy binaries..."

# Linux proxy (static)
echo "  - Linux proxy (amd64)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o build/proxy-linux-amd64 proxy.go

# Windows proxy (static)
echo "  - Windows proxy (amd64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o build/proxy-windows-amd64.exe proxy.go

# Build agent binaries
echo "Building agent binaries..."

# Linux agent (static)
echo "  - Linux agent (amd64)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o build/agent-linux-amd64 agent.go

# Windows agent (static)
echo "  - Windows agent (amd64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o build/agent-windows-amd64.exe agent.go

# Additional architectures for flexibility

# Linux ARM64
echo "  - Linux agent (arm64)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -a -ldflags '-s -w -extldflags "-static"' -o build/agent-linux-arm64 agent.go

# Linux ARM
echo "  - Linux agent (arm)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm go build -a -ldflags '-s -w -extldflags "-static"' -o build/agent-linux-arm agent.go

# Windows 386
echo "  - Windows agent (386)..."
CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -a -ldflags '-s -w -extldflags "-static"' -o build/agent-windows-386.exe agent.go

echo ""
echo "Build complete! Binaries are in the build/ directory:"
ls -lh build/

echo ""
echo "All binaries are statically compiled and don't require libc."
