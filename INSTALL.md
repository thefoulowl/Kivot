# GoTunnel Installation & Setup Guide

## Quick Start (3 Steps)

### 1. Build the Binaries

Choose one of these methods:

#### Method A: Using Go (Recommended)
```bash
# Install Go if not already installed
# Ubuntu/Debian:
sudo apt-get install golang-go

# Or download from https://go.dev/dl/

# Build all binaries
./build.sh
```

#### Method B: Using Docker
```bash
# Build using Docker (no Go installation needed)
./docker-build.sh
```

#### Method C: Using Make
```bash
make all
```

### 2. Deploy the Proxy Server

Transfer `proxy-linux-amd64` to your public VPS and run:

```bash
# Make executable
chmod +x proxy-linux-amd64

# Run proxy
./proxy-linux-amd64 -listen 0.0.0.0:8080 -password YourStrongPassword123

# Or run in background
nohup ./proxy-linux-amd64 -listen 0.0.0.0:8080 -password YourStrongPassword123 &
```

### 3. Deploy the Agent

#### On Linux Target:
```bash
chmod +x agent-linux-amd64
./agent-linux-amd64 -proxy YOUR_VPS_IP:8080 -password YourStrongPassword123
```

#### On Windows Target:
```cmd
agent-windows-amd64.exe -proxy YOUR_VPS_IP:8080 -password YourStrongPassword123
```

## Detailed Setup

### Prerequisites

#### For Building:
- Go 1.21 or higher (OR Docker)
- Internet connection (for downloading dependencies)

#### For Running:
- **Nothing!** Binaries are completely static
- No libc, no runtime dependencies
- Works on any Linux 2.6+, Windows 7+

### Installing Go

#### Ubuntu/Debian:
```bash
sudo apt-get update
sudo apt-get install golang-go
```

#### CentOS/RHEL:
```bash
sudo yum install golang
```

#### Manual Installation:
```bash
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin
```

### Building from Source

```bash
# Clone or download the source
cd gotunnel

# Initialize Go module
go mod download

# Build for your current platform
CGO_ENABLED=0 go build -o proxy proxy.go
CGO_ENABLED=0 go build -o agent agent.go

# Build for specific platform
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o proxy-linux proxy.go
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o agent-windows.exe agent.go
```

### Transferring Binaries to Target

#### Using SCP:
```bash
scp build/agent-linux-amd64 user@target-host:/tmp/agent
```

#### Using HTTP:
```bash
# On your machine
cd build
python3 -m http.server 8000

# On target
wget http://YOUR_IP:8000/agent-linux-amd64
chmod +x agent-linux-amd64
```

#### Using Base64 (for restricted environments):
```bash
# Encode
base64 agent-linux-amd64 > agent.b64

# Copy the text and on target:
echo "BASE64_STRING_HERE" | base64 -d > agent
chmod +x agent
```

### Running as a Service

#### Linux (systemd):

Create `/etc/systemd/system/gotunnel-proxy.service`:
```ini
[Unit]
Description=GoTunnel Proxy Server
After=network.target

[Service]
Type=simple
User=nobody
ExecStart=/usr/local/bin/proxy-linux-amd64 -listen 0.0.0.0:8080 -password YOUR_PASSWORD
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl daemon-reload
sudo systemctl enable gotunnel-proxy
sudo systemctl start gotunnel-proxy
sudo systemctl status gotunnel-proxy
```

#### Windows (nssm):
```cmd
# Download nssm from https://nssm.cc/
nssm install GoTunnelAgent "C:\path\to\agent-windows-amd64.exe" "-proxy VPS_IP:8080 -password PASSWORD"
nssm start GoTunnelAgent
```

### Firewall Configuration

#### Open Port on VPS (Proxy Server):

**iptables:**
```bash
sudo iptables -A INPUT -p tcp --dport 8080 -j ACCEPT
sudo iptables-save
```

**ufw:**
```bash
sudo ufw allow 8080/tcp
```

**firewalld:**
```bash
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

### Security Hardening

#### 1. Use Strong Passwords
```bash
# Generate random password
openssl rand -base64 32
```

#### 2. Restrict Proxy Access by IP
```bash
# Only allow specific IPs to connect to proxy
sudo iptables -A INPUT -p tcp --dport 8080 -s ALLOWED_IP -j ACCEPT
sudo iptables -A INPUT -p tcp --dport 8080 -j DROP
```

#### 3. Run Behind Nginx with TLS
```nginx
stream {
    upstream gotunnel {
        server 127.0.0.1:8080;
    }

    server {
        listen 443 ssl;
        proxy_pass gotunnel;
        
        ssl_certificate /path/to/cert.pem;
        ssl_certificate_key /path/to/key.pem;
    }
}
```

#### 4. Use Non-Standard Ports
```bash
# Run on port 443 (HTTPS) to blend in
./proxy-linux-amd64 -listen 0.0.0.0:443 -password SECRET
```

### Testing the Connection

#### Test 1: Verify Proxy is Listening
```bash
netstat -tlnp | grep 8080
# Should show the proxy listening
```

#### Test 2: Check Agent Connection
```bash
# On proxy server, check connections
netstat -tn | grep 8080
# Should show agent's IP connected
```

#### Test 3: Test SOCKS5 Proxy
```bash
# Simple test
curl --socks5 127.0.0.1:1080 http://ifconfig.me

# Should return your VPS's IP (proving you're tunneling through it)
```

#### Test 4: Verify End-to-End Connectivity
```bash
# From your machine through SOCKS proxy
curl --socks5 127.0.0.1:1080 http://internal-target:80
```

### Troubleshooting

#### Agent Can't Connect
```bash
# Check firewall on proxy server
sudo iptables -L -n | grep 8080

# Check if proxy is running
ps aux | grep proxy

# Check proxy logs
journalctl -u gotunnel-proxy -f
```

#### SOCKS5 Connection Fails
```bash
# Check if agent is connected
netstat -tn | grep 1080

# Test locally first
curl --socks5 127.0.0.1:1080 http://google.com

# Enable verbose logging
curl -v --socks5 127.0.0.1:1080 http://target
```

#### Permission Denied on Linux
```bash
# Make executable
chmod +x agent-linux-amd64

# If still fails, check file system
mount | grep noexec
# Remount if needed: sudo mount -o remount,exec /tmp
```

#### High Latency / Slow Connections
- Check network between agent and proxy
- Consider using a VPS closer to target
- Reduce concurrent connections
- Check if firewall is doing deep packet inspection

### Uninstallation

```bash
# Stop services
sudo systemctl stop gotunnel-proxy
sudo systemctl disable gotunnel-proxy

# Remove files
sudo rm /usr/local/bin/proxy-linux-amd64
sudo rm /etc/systemd/system/gotunnel-proxy.service

# Reload systemd
sudo systemctl daemon-reload
```

### Performance Tuning

#### Increase File Descriptors (for many connections):
```bash
# Temporary
ulimit -n 65535

# Permanent: Add to /etc/security/limits.conf
* soft nofile 65535
* hard nofile 65535
```

#### Optimize TCP Settings:
```bash
# Add to /etc/sysctl.conf
net.core.rmem_max = 134217728
net.core.wmem_max = 134217728
net.ipv4.tcp_rmem = 4096 87380 67108864
net.ipv4.tcp_wmem = 4096 65536 67108864

# Apply
sudo sysctl -p
```

## Next Steps

1. Read EXAMPLES.sh for common usage scenarios
2. Configure your tools to use the SOCKS5 proxy
3. Set up monitoring and logging
4. Implement backup tunnels for redundancy

## Support

For issues, check the README.md and GitHub issues page.
