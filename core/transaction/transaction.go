package transaction

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type Transaction struct {
	Sender    string
	Receiver  string
	Amount    float64
	Hash      string
}

func NewTransaction(sender, receiver string, amount float64) *Transaction {
	data := fmt.Sprintf("%s%s%f", sender, receiver, amount)
	hash := sha256.Sum256([]byte(data))

	return &Transaction{
		Sender:   sender,
		Receiver: receiver,
		Amount:   amount,
		Hash:     hex.EncodeToString(hash[:]),
	}
}

func (tx *Transaction) Print() {
	fmt.Printf("💸 Transação SLX\nDe: %s\nPara: %s\nValor: %.2f SLX\nHash: %s\n", tx.Sender, tx.Receiver, tx.Amount, tx.Hash)
}
