package wallet

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"os"
)

func CriarCarteira() {
	privKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	privBytes, _ := x509.MarshalECPrivateKey(privKey)
	pubBytes, _ := x509.MarshalPKIXPublicKey(&privKey.PublicKey)

	privHex := hex.EncodeToString(privBytes)
	pubHex := hex.EncodeToString(pubBytes)

	os.WriteFile("wallet.txt", []byte(fmt.Sprintf("PRIVATE_KEY=%s\nPUBLIC_KEY=%s", privHex, pubHex)), 0600)

	fmt.Println("🔐 Carteira criada com sucesso!")
	fmt.Println("📄 Chave privada e pública salvas em wallet.txt")
}
