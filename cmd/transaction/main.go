package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	// envia pedido para o node local (assume RPC em :8080)
	rpc := "http://127.0.0.1:8080/mine"
	if len(os.Args) > 1 {
		// permitir enviar dados via argumentos
		rpc = fmt.Sprintf("%s?data=%s", rpc, os.Args[1])
	} else {
		rpc = rpc + "?data=Transacao+Exemplo"
	}
	resp, err := http.Get(rpc)
	if err != nil {
		fmt.Println("Erro ao chamar node RPC:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Resposta do node:", resp.Status)
}
