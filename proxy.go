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
	// Protocol messages
	MSG_CONNECT    = 0x01
	MSG_DATA       = 0x02
	MSG_CLOSE      = 0x03
	MSG_HEARTBEAT  = 0x04
	
	BUFFER_SIZE = 32768
)

type ProxyServer struct {
	listenAddr string
	password   string
	gcm        cipher.AEAD
	tunnels    map[uint32]*TunnelConn
	tunnelLock sync.RWMutex
	nextID     uint32
	idLock     sync.Mutex
}

type TunnelConn struct {
	id         uint32
	targetConn net.Conn
	agentConn  net.Conn
	closeChan  chan struct{}
}

func main() {
	listen := flag.String("listen", "0.0.0.0:8080", "Proxy listen address")
	password := flag.String("password", "changeme", "Authentication password")
	flag.Parse()

	proxy := &ProxyServer{
		listenAddr: *listen,
		password:   *password,
		tunnels:    make(map[uint32]*TunnelConn),
	}

	// Initialize encryption
	key := sha256.Sum256([]byte(proxy.password))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		log.Fatalf("Failed to create cipher: %v", err)
	}
	
	proxy.gcm, err = cipher.NewGCM(block)
	if err != nil {
		log.Fatalf("Failed to create GCM: %v", err)
	}

	log.Printf("Proxy server starting on %s", proxy.listenAddr)
	listener, err := net.Listen("tcp", proxy.listenAddr)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}
		go proxy.handleAgent(conn)
	}
}

func (p *ProxyServer) handleAgent(conn net.Conn) {
	defer conn.Close()
	log.Printf("Agent connected from %s", conn.RemoteAddr())

	// Read and verify authentication
	authBuf := make([]byte, 32)
	if _, err := io.ReadFull(conn, authBuf); err != nil {
		log.Printf("Auth read error: %v", err)
		return
	}

	expectedAuth := sha256.Sum256([]byte(p.password))
	if string(authBuf) != string(expectedAuth[:]) {
		log.Printf("Authentication failed from %s", conn.RemoteAddr())
		return
	}

	// Send auth OK
	conn.Write([]byte{0x01})
	log.Printf("Agent authenticated: %s", conn.RemoteAddr())

	// Handle messages from agent
	for {
		msgType, tunnelID, data, err := p.readMessage(conn)
		if err != nil {
			if err != io.EOF {
				log.Printf("Read error: %v", err)
			}
			break
		}

		switch msgType {
		case MSG_CONNECT:
			go p.handleConnect(conn, tunnelID, string(data))
		case MSG_DATA:
			p.handleData(tunnelID, data)
		case MSG_CLOSE:
			p.handleClose(tunnelID)
		case MSG_HEARTBEAT:
			// Respond to heartbeat
			p.sendMessage(conn, MSG_HEARTBEAT, 0, nil)
		}
	}

	// Cleanup all tunnels for this agent
	p.tunnelLock.Lock()
	for id, tunnel := range p.tunnels {
		if tunnel.agentConn == conn {
			if tunnel.targetConn != nil {
				tunnel.targetConn.Close()
			}
			close(tunnel.closeChan)
			delete(p.tunnels, id)
		}
	}
	p.tunnelLock.Unlock()
}

func (p *ProxyServer) handleConnect(agentConn net.Conn, tunnelID uint32, target string) {
	log.Printf("SOCKS request to %s (tunnel %d)", target, tunnelID)

	// Connect to target
	targetConn, err := net.DialTimeout("tcp", target, 10*time.Second)
	if err != nil {
		log.Printf("Failed to connect to %s: %v", target, err)
		p.sendMessage(agentConn, MSG_CLOSE, tunnelID, nil)
		return
	}

	tunnel := &TunnelConn{
		id:         tunnelID,
		targetConn: targetConn,
		agentConn:  agentConn,
		closeChan:  make(chan struct{}),
	}

	p.tunnelLock.Lock()
	p.tunnels[tunnelID] = tunnel
	p.tunnelLock.Unlock()

	// Send connect success
	p.sendMessage(agentConn, MSG_CONNECT, tunnelID, []byte{0x01})

	// Relay data from target to agent
	go func() {
		defer func() {
			p.handleClose(tunnelID)
		}()

		buf := make([]byte, BUFFER_SIZE)
		for {
			n, err := targetConn.Read(buf)
			if err != nil {
				return
			}
			if n > 0 {
				p.sendMessage(agentConn, MSG_DATA, tunnelID, buf[:n])
			}
		}
	}()
}

func (p *ProxyServer) handleData(tunnelID uint32, data []byte) {
	p.tunnelLock.RLock()
	tunnel, exists := p.tunnels[tunnelID]
	p.tunnelLock.RUnlock()

	if !exists || tunnel.targetConn == nil {
		return
	}

	tunnel.targetConn.Write(data)
}

func (p *ProxyServer) handleClose(tunnelID uint32) {
	p.tunnelLock.Lock()
	tunnel, exists := p.tunnels[tunnelID]
	if exists {
		if tunnel.targetConn != nil {
			tunnel.targetConn.Close()
		}
		select {
		case <-tunnel.closeChan:
		default:
			close(tunnel.closeChan)
		}
		delete(p.tunnels, tunnelID)
	}
	p.tunnelLock.Unlock()
}

func (p *ProxyServer) readMessage(conn net.Conn) (byte, uint32, []byte, error) {
	header := make([]byte, 9) // 1 byte type + 4 bytes ID + 4 bytes length
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, 0, nil, err
	}

	msgType := header[0]
	tunnelID := binary.BigEndian.Uint32(header[1:5])
	dataLen := binary.BigEndian.Uint32(header[5:9])

	var data []byte
	if dataLen > 0 {
		if dataLen > 10*1024*1024 { // 10MB max
			return 0, 0, nil, fmt.Errorf("message too large: %d", dataLen)
		}
		data = make([]byte, dataLen)
		if _, err := io.ReadFull(conn, data); err != nil {
			return 0, 0, nil, err
		}
	}

	return msgType, tunnelID, data, nil
}

func (p *ProxyServer) sendMessage(conn net.Conn, msgType byte, tunnelID uint32, data []byte) error {
	header := make([]byte, 9)
	header[0] = msgType
	binary.BigEndian.PutUint32(header[1:5], tunnelID)
	binary.BigEndian.PutUint32(header[5:9], uint32(len(data)))

	if _, err := conn.Write(header); err != nil {
		return err
	}
	if len(data) > 0 {
		if _, err := conn.Write(data); err != nil {
			return err
		}
	}
	return nil
}
