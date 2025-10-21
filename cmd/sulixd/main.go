package main

import (
	"fmt"
	"time"

	"sulix/core/blockchain"
	"sulix/core/wallet"
)

func main() {
	fmt.Println("🚀 Iniciando Node Sulix...")
	wallet.CriarCarteira()

	bc := blockchain.CriarBlockchainInicial()

	for i := 1; i <= 10; i++ {
		bc.AdicionarBloco(fmt.Sprintf("Transação %d", i))
		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n📜 Blockchain Sulix:")
	for _, bloco := range bc.Blocos {
		fmt.Printf("Bloco %d | Hash: %s | Dados: %s\n", bloco.Index, bloco.Hash[:12], bloco.Dados)
	}
}
