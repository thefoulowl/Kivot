## Build the binaries

```
chmod +x build.sh && ./build.sh
```

## Run proxy on VPS

```
./proxy-linux-amd64 -listen 0.0.0.0:8080 -password MySecurePass
```

## Run agent on target

```
./agent-linux-amd64 -proxy VPS_IP:8080 -password MySecurePass
```

## Use SOCKS5 proxy

```
curl --socks5 127.0.0.1:1080 http://internal-target
```
