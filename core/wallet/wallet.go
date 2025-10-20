package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Estrutura da carteira Sulix
type Wallet struct {
	PrivateKey *ecdsa.PrivateKey
	PublicKey  []byte
	Address    string
}

// Cria uma nova carteira
func NewWallet() *Wallet {
	private, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	pubKey := append(private.PublicKey.X.Bytes(), private.PublicKey.Y.Bytes()...)

	address := GenerateAddress(pubKey)

	return &Wallet{
		PrivateKey: private,
		PublicKey:  pubKey,
		Address:    address,
	}
}

// Gera o endereço Sulix (hash da chave pública)
func GenerateAddress(pubKey []byte) string {
	hash := sha256.Sum256(pubKey)
	return "SLX" + hex.EncodeToString(hash[:])[:30]
}

// Exibe informações da carteira
func (w *Wallet) Print() {
	fmt.Println("🔐 Carteira Sulix criada!")
	fmt.Printf("Endereço: %s\n", w.Address)
	fmt.Printf("Chave pública: %x\n", w.PublicKey)
	fmt.Printf("Chave privada: %x\n", w.PrivateKey.D.Bytes())
}
