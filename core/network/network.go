package network

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"time"
)

// Message simples para P2P
type Message struct {
	Type string          `json:"type"` // "getchain", "chain", "newblock", "getpeers", "peers"
	Data json.RawMessage `json:"data"`
}

// PeerManager mantém lista de peers
type PeerManager struct {
	Peers map[string]time.Time
}

func NewPeerManager() *PeerManager {
	return &PeerManager{Peers: make(map[string]time.Time)}
}

func (pm *PeerManager) Add(peer string) {
	pm.Peers[peer] = time.Now()
}

func (pm *PeerManager) List() []string {
	res := []string{}
	for p := range pm.Peers {
		res = append(res, p)
	}
	return res
}

// StartServer inicia listener P2P
func StartServer(listenAddr string, onMessage func(addr string, msg Message)) error {
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	fmt.Printf("P2P: ouvindo em %s\n", listenAddr)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				continue
			}
			go handleConn(conn, onMessage)
		}
	}()
	return nil
}

func handleConn(conn net.Conn, onMessage func(addr string, msg Message)) {
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		var msg Message
		if err := json.Unmarshal([]byte(line), &msg); err == nil {
			onMessage(addr, msg)
		}
	}
}

// SendMessage envia JSON + newline para peer (conecta tcp)
func SendMessage(peer string, msg Message) error {
	conn, err := net.DialTimeout("tcp", peer, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	b, _ := json.Marshal(msg)
	_, err = conn.Write(append(b, '\n'))
	return err
}
