package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"time"
)

const (
	MSG_CONNECT   = 0x01
	MSG_DATA      = 0x02
	MSG_CLOSE     = 0x03
	MSG_HEARTBEAT = 0x04

	BUFFER_SIZE = 32768
)

type Agent struct {
	proxyAddr  string
	socksAddr  string
	password   string
	proxyConn  net.Conn
	gcm        cipher.AEAD
	tunnels    map[uint32]*Tunnel
	tunnelLock sync.RWMutex
	nextID     uint32
	idLock     sync.Mutex
	reconnect  bool
}

type Tunnel struct {
	id        uint32
	conn      net.Conn
	closeChan chan struct{}
}

func main() {
	proxy := flag.String("proxy", "", "Proxy server address (e.g., 10.0.0.1:8080)")
	socks := flag.String("socks", "127.0.0.1:1080", "Local SOCKS5 server address")
	password := flag.String("password", "changeme", "Authentication password")
	reconnect := flag.Bool("reconnect", true, "Auto-reconnect on connection loss")
	flag.Parse()

	if *proxy == "" {
		log.Fatal("Proxy address is required (-proxy)")
	}

	agent := &Agent{
		proxyAddr: *proxy,
		socksAddr: *socks,
		password:  *password,
		tunnels:   make(map[uint32]*Tunnel),
		reconnect: *reconnect,
	}

	// Initialize encryption
	key := sha256.Sum256([]byte(agent.password))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		log.Fatalf("Failed to create cipher: %v", err)
	}

	agent.gcm, err = cipher.NewGCM(block)
	if err != nil {
		log.Fatalf("Failed to create GCM: %v", err)
	}

	for {
		if err := agent.run(); err != nil {
			log.Printf("Connection error: %v", err)
			if !agent.reconnect {
				break
			}
			log.Printf("Reconnecting in 5 seconds...")
			time.Sleep(5 * time.Second)
		} else {
			break
		}
	}
}

func (a *Agent) run() error {
	// Connect to proxy server
	log.Printf("Connecting to proxy server at %s", a.proxyAddr)
	conn, err := net.Dial("tcp", a.proxyAddr)
	if err != nil {
		return fmt.Errorf("failed to connect: %v", err)
	}
	defer conn.Close()
	a.proxyConn = conn

	// Send authentication
	authHash := sha256.Sum256([]byte(a.password))
	if _, err := conn.Write(authHash[:]); err != nil {
		return fmt.Errorf("failed to send auth: %v", err)
	}

	// Wait for auth response
	authResp := make([]byte, 1)
	if _, err := io.ReadFull(conn, authResp); err != nil {
		return fmt.Errorf("failed to read auth response: %v", err)
	}

	if authResp[0] != 0x01 {
		return fmt.Errorf("authentication failed")
	}

	log.Printf("Connected to proxy server")

	// Start SOCKS5 server
	go a.startSOCKS5Server()

	// Start heartbeat
	go a.heartbeat()

	// Handle messages from proxy
	for {
		msgType, tunnelID, data, err := a.readMessage(conn)
		if err != nil {
			return err
		}

		switch msgType {
		case MSG_CONNECT:
			// Connect response from proxy
			if len(data) > 0 && data[0] == 0x01 {
				log.Printf("Tunnel %d established", tunnelID)
			}
		case MSG_DATA:
			a.handleData(tunnelID, data)
		case MSG_CLOSE:
			a.handleClose(tunnelID)
		case MSG_HEARTBEAT:
			// Heartbeat response
		}
	}
}

func (a *Agent) startSOCKS5Server() {
	listener, err := net.Listen("tcp", a.socksAddr)
	if err != nil {
		log.Fatalf("Failed to start SOCKS5 server: %v", err)
	}
	defer listener.Close()

	log.Printf("SOCKS5 server listening on %s", a.socksAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go a.handleSOCKS5(conn)
	}
}

func (a *Agent) handleSOCKS5(conn net.Conn) {
	defer conn.Close()

	// SOCKS5 handshake
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}

	// Version check
	if n < 2 || buf[0] != 0x05 {
		return
	}

	// No authentication required
	conn.Write([]byte{0x05, 0x00})

	// Read request
	n, err = conn.Read(buf)
	if err != nil {
		return
	}

	if n < 10 || buf[0] != 0x05 || buf[1] != 0x01 {
		return
	}

	// Parse address
	var target string
	addrType := buf[3]

	switch addrType {
	case 0x01: // IPv4
		if n < 10 {
			return
		}
		target = fmt.Sprintf("%d.%d.%d.%d:%d",
			buf[4], buf[5], buf[6], buf[7],
			binary.BigEndian.Uint16(buf[8:10]))
	case 0x03: // Domain
		if n < 5 {
			return
		}
		domainLen := int(buf[4])
		if n < 5+domainLen+2 {
			return
		}
		domain := string(buf[5 : 5+domainLen])
		port := binary.BigEndian.Uint16(buf[5+domainLen : 7+domainLen])
		target = fmt.Sprintf("%s:%d", domain, port)
	case 0x04: // IPv6
		if n < 22 {
			return
		}
		target = fmt.Sprintf("[%x:%x:%x:%x:%x:%x:%x:%x]:%d",
			binary.BigEndian.Uint16(buf[4:6]),
			binary.BigEndian.Uint16(buf[6:8]),
			binary.BigEndian.Uint16(buf[8:10]),
			binary.BigEndian.Uint16(buf[10:12]),
			binary.BigEndian.Uint16(buf[12:14]),
			binary.BigEndian.Uint16(buf[14:16]),
			binary.BigEndian.Uint16(buf[16:18]),
			binary.BigEndian.Uint16(buf[18:20]),
			binary.BigEndian.Uint16(buf[20:22]))
	default:
		conn.Write([]byte{0x05, 0x08, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		return
	}

	// Get tunnel ID
	a.idLock.Lock()
	a.nextID++
	tunnelID := a.nextID
	a.idLock.Unlock()

	// Create tunnel
	tunnel := &Tunnel{
		id:        tunnelID,
		conn:      conn,
		closeChan: make(chan struct{}),
	}

	a.tunnelLock.Lock()
	a.tunnels[tunnelID] = tunnel
	a.tunnelLock.Unlock()

	// Send connect request to proxy
	if err := a.sendMessage(MSG_CONNECT, tunnelID, []byte(target)); err != nil {
		conn.Write([]byte{0x05, 0x01, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
		a.handleClose(tunnelID)
		return
	}

	// Send SOCKS5 success response
	conn.Write([]byte{0x05, 0x00, 0x00, 0x01, 0, 0, 0, 0, 0, 0})

	// Relay data from SOCKS client to proxy
	go func() {
		defer a.handleClose(tunnelID)

		buf := make([]byte, BUFFER_SIZE)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			if n > 0 {
				if err := a.sendMessage(MSG_DATA, tunnelID, buf[:n]); err != nil {
					return
				}
			}
		}
	}()
}

func (a *Agent) handleData(tunnelID uint32, data []byte) {
	a.tunnelLock.RLock()
	tunnel, exists := a.tunnels[tunnelID]
	a.tunnelLock.RUnlock()

	if !exists || tunnel.conn == nil {
		return
	}

	tunnel.conn.Write(data)
}

func (a *Agent) handleClose(tunnelID uint32) {
	a.tunnelLock.Lock()
	tunnel, exists := a.tunnels[tunnelID]
	if exists {
		if tunnel.conn != nil {
			tunnel.conn.Close()
		}
		select {
		case <-tunnel.closeChan:
		default:
			close(tunnel.closeChan)
		}
		delete(a.tunnels, tunnelID)
	}
	a.tunnelLock.Unlock()

	// Notify proxy
	a.sendMessage(MSG_CLOSE, tunnelID, nil)
}

func (a *Agent) heartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if a.proxyConn != nil {
			a.sendMessage(MSG_HEARTBEAT, 0, nil)
		}
	}
}

func (a *Agent) readMessage(conn net.Conn) (byte, uint32, []byte, error) {
	header := make([]byte, 9)
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, 0, nil, err
	}

	msgType := header[0]
	tunnelID := binary.BigEndian.Uint32(header[1:5])
	dataLen := binary.BigEndian.Uint32(header[5:9])

	var data []byte
	if dataLen > 0 {
		if dataLen > 10*1024*1024 {
			return 0, 0, nil, fmt.Errorf("message too large: %d", dataLen)
		}
		data = make([]byte, dataLen)
		if _, err := io.ReadFull(conn, data); err != nil {
			return 0, 0, nil, err
		}
	}

	return msgType, tunnelID, data, nil
}

func (a *Agent) sendMessage(msgType byte, tunnelID uint32, data []byte) error {
	if a.proxyConn == nil {
		return fmt.Errorf("not connected")
	}

	header := make([]byte, 9)
	header[0] = msgType
	binary.BigEndian.PutUint32(header[1:5], tunnelID)
	binary.BigEndian.PutUint32(header[5:9], uint32(len(data)))

	if _, err := a.proxyConn.Write(header); err != nil {
		return err
	}
	if len(data) > 0 {
		if _, err := a.proxyConn.Write(data); err != nil {
			return err
		}
	}
	return nil
}
