package blockchain

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "time"
)

type Bloco struct {
    Index     int
    Timestamp time.Time
    Transacao string
    PrevHash  string
    Hash      string
    Nonce     int
}

var Blockchain []Bloco

func CriarBloco(transacao string) Bloco {
    prevHash := ""
    index := 0
    if len(Blockchain) > 0 {
        prevHash = Blockchain[len(Blockchain)-1].Hash
        index = Blockchain[len(Blockchain)-1].Index + 1
    }

    bloco := Bloco{
        Index:     index,
        Timestamp: time.Now(),
        Transacao: transacao,
        PrevHash:  prevHash,
    }

    bloco.Minar()
    return bloco
}

func (b *Bloco) Minar() {
    difficulty := 4
    prefix := ""
    for i := 0; i < difficulty; i++ { prefix += "0" }

    for {
        hash := sha256.Sum256([]byte(fmt.Sprintf("%d%s%s%d", b.Index, b.Timestamp, b.Transacao, b.Nonce)))
        b.Hash = hex.EncodeToString(hash[:])
        if b.Hash[:difficulty] == prefix { break }
        b.Nonce++
    }
    fmt.Printf("⛏️  Bloco minerado! Hash: %s\n", b.Hash)
}

func AdicionarBloco(bloco Bloco) { Blockchain = append(Blockchain, bloco) }
