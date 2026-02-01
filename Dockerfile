FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy source files
COPY proxy.go agent.go go.mod ./

# Build all binaries
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o proxy-linux-amd64 proxy.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o agent-linux-amd64 agent.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -a -ldflags '-s -w -extldflags "-static"' -o agent-linux-arm64 agent.go && \
    CGO_ENABLED=0 GOOS=linux GOARCH=arm go build -a -ldflags '-s -w -extldflags "-static"' -o agent-linux-arm agent.go && \
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o proxy-windows-amd64.exe proxy.go && \
    CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -a -ldflags '-s -w -extldflags "-static"' -o agent-windows-amd64.exe agent.go && \
    CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -a -ldflags '-s -w -extldflags "-static"' -o agent-windows-386.exe agent.go

# Final stage - just copy binaries
FROM scratch
COPY --from=builder /build/proxy-linux-amd64 /
COPY --from=builder /build/agent-linux-amd64 /
COPY --from=builder /build/agent-linux-arm64 /
COPY --from=builder /build/agent-linux-arm /
COPY --from=builder /build/proxy-windows-amd64.exe /
COPY --from=builder /build/agent-windows-amd64.exe /
COPY --from=builder /build/agent-windows-386.exe /
