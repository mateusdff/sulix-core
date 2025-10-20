package rpc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sulix/core/blockchain"
)

// Start inicia server RPC em rpcAddr (ex: ":8080")
func Start(rpcAddr string) {
	http.HandleFunc("/chain", handlerChain)
	http.HandleFunc("/mine", handlerMine)
	http.HandleFunc("/peers", handlerPeers)
	http.HandleFunc("/status", handlerStatus)
	fmt.Printf("RPC: ouvindo em %s\n", rpcAddr)
	go http.ListenAndServe(rpcAddr, nil)
}

func handlerChain(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(blockchain.Blockchain)
}

func handlerMine(w http.ResponseWriter, r *http.Request) {
	// exemplo: ?data=...&difficulty=4
	data := r.URL.Query().Get("data")
	if data == "" {
		data = "miner reward"
	}
	difficulty := 4
	if v := r.URL.Query().Get("difficulty"); v != "" {
		_, _ = fmt.Sscanf(v, "%d", &difficulty)
	}
	bloco := blockchain.CriarBloco(data, difficulty)
	_ = blockchain.AdicionarBloco(bloco)
	_ = json.NewEncoder(w).Encode(struct {
		Hash string `json:"hash"`
	}{Hash: bloco.Hash})
}

func handlerPeers(w http.ResponseWriter, r *http.Request) {
	// We keep it minimal. In a full node you'd return actual peers.
	_ = json.NewEncoder(w).Encode(struct {
		Note string `json:"note"`
	}{Note: "peers via P2P tcp; use /chain to sync"})
}

func handlerStatus(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(struct {
		Blocks int `json:"blocks"`
	}{
		Blocks: len(blockchain.Blockchain),
	})
}

