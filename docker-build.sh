#!/bin/bash

echo "Building GoTunnel using Docker..."

# Build Docker image with all binaries
docker build -t gotunnel-builder .

# Create a temporary container
container_id=$(docker create gotunnel-builder)

# Create output directory
mkdir -p build

# Extract binaries from container
echo "Extracting binaries..."
docker cp $container_id:/proxy-linux-amd64 build/
docker cp $container_id:/agent-linux-amd64 build/
docker cp $container_id:/agent-linux-arm64 build/
docker cp $container_id:/agent-linux-arm build/
docker cp $container_id:/proxy-windows-amd64.exe build/
docker cp $container_id:/agent-windows-amd64.exe build/
docker cp $container_id:/agent-windows-386.exe build/

# Cleanup
docker rm $container_id

echo ""
echo "Build complete! Binaries are in the build/ directory:"
ls -lh build/

echo ""
echo "All binaries are statically compiled."
