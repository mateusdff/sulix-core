package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

type Bloco struct {
	Index        int
	Timestamp    string
	Dados        string
	HashAnterior string
	Hash         string
	Nonce        int
}

type Blockchain struct {
	Blocos           []Bloco
	Dificuldade      int
	Recompensa       float64
	BlocosHalving    int
	TotalMoedas      float64
	MaxSupply        float64
}

func calcularHash(bloco Bloco) string {
	dados := strconv.Itoa(bloco.Index) + bloco.Timestamp + bloco.Dados + bloco.HashAnterior + strconv.Itoa(bloco.Nonce)
	hash := sha256.Sum256([]byte(dados))
	return hex.EncodeToString(hash[:])
}

func criarBlocoAnterior(hashAnterior string, dados string, index int, dificuldade int) Bloco {
	bloco := Bloco{Index: index, Timestamp: time.Now().String(), Dados: dados, HashAnterior: hashAnterior, Nonce: 0}
	for {
		hash := calcularHash(bloco)
		if hash[:dificuldade] == gerarPrefixo(dificuldade) {
			bloco.Hash = hash
			break
		}
		bloco.Nonce++
	}
	return bloco
}

func gerarPrefixo(dificuldade int) string {
	prefixo := ""
	for i := 0; i < dificuldade; i++ {
		prefixo += "0"
	}
	return prefixo
}

func CriarBlockchainInicial() *Blockchain {
	// Genesis block
	genesis := Bloco{0, time.Now().String(), "Sulix Genesis Block", "", "", 0}
	genesis.Hash = calcularHash(genesis)

	return &Blockchain{
		Blocos:        []Bloco{genesis},
		Dificuldade:   4,
		Recompensa:    50,
		BlocosHalving: 210000,
		TotalMoedas:   0,
		MaxSupply:     52000000,
	}
}

func (bc *Blockchain) AdicionarBloco(dados string) {
	ultimo := bc.Blocos[len(bc.Blocos)-1]
	novo := criarBlocoAnterior(ultimo.Hash, dados, ultimo.Index+1, bc.Dificuldade)
	bc.Blocos = append(bc.Blocos, novo)

	// Recompensa de mineração
	if bc.TotalMoedas < bc.MaxSupply {
		bc.TotalMoedas += bc.Recompensa
	}

	// Halving a cada 210.000 blocos
	if len(bc.Blocos)%bc.BlocosHalving == 0 {
		bc.Recompensa /= 2
	}

	fmt.Printf("⛏️  Bloco minerado! Hash: %s | Recompensa atual: %.2f SULIX | Total: %.0f\n", novo.Hash, bc.Recompensa, bc.TotalMoedas)
}
