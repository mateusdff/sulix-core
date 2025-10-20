package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func main() {
	priv := make([]byte, 32)
	_, _ = rand.Read(priv)
	pub := make([]byte, 64)
	_, _ = rand.Read(pub)
	end := fmt.Sprintf("SLX%s", hex.EncodeToString(priv)[:10])

	fmt.Println("🔐 Carteira Sulix criada!")
	fmt.Println("Endereço:", end)
	fmt.Println("Chave pública:", hex.EncodeToString(pub))
	fmt.Println("Chave privada:", hex.EncodeToString(priv))
}
