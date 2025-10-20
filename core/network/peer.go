package network

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// EnviarBloco envia POST /addblock para peer
func EnviarBloco(peer string, bloco interface{}) {
	url := "http://" + peer + "/addblock"
	data, _ := json.Marshal(bloco)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(data))
	if err != nil {
		fmt.Println("❌ Erro enviando bloco para", peer, ":", err)
		return
	}
	resp.Body.Close()
	fmt.Println("✅ Bloco enviado para peer", peer)
}

// BroadcastTx envia uma transação simples para todos os peers (opcional)
func BroadcastTx(peers []string, tx interface{}) {
	for _, p := range peers {
		go func(peer string) {
			url := "http://" + peer + "/tx"
			data, _ := json.Marshal(tx)
			client := &http.Client{Timeout: 5 * time.Second}
			_, _ = client.Post(url, "application/json", bytes.NewBuffer(data))
		}(p)
	}
}
