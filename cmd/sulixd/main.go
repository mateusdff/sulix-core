package main

import (
    "fmt"
    "sulix/core/blockchain"
)

func main() {
    fmt.Println("🚀 Sulix Node iniciando...")

    // Gera bloco gênese
    genesis := blockchain.CriarBloco("Sulix Genesis Block")
    blockchain.AdicionarBloco(genesis)

    fmt.Println("⛓️  Bloco gênese criado:", genesis)

    // Simula mineração contínua
    for i := 1; ; i++ {
        bloco := blockchain.CriarBloco(fmt.Sprintf("Transação de exemplo %d", i))
        blockchain.AdicionarBloco(bloco)
    }
}
