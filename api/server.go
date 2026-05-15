package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Mensagem struct {
	Status string `json:"status"`
	Texto  string `json:"texto"`
}

// ExemploAPI inicia um servidor web básico na porta 8080.
func ExemploAPI() {
	// Rota básica (texto puro)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Olá! Bem-vindo à sua primeira API em Go!")
	})

	http.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		resposta := Mensagem{
			Status: "sucesso",
			Texto:  "Você acabou de consumir um JSON em Go!",
		}

		json.NewEncoder(w).Encode(resposta)
	})

	porta := ":8080"
	fmt.Printf("\nIniciando Servidor API na porta %s...\n", porta)
	fmt.Println("Rota Texto: http://localhost:8080")
	fmt.Println("Rota JSON : http://localhost:8080/json")
	fmt.Println("Pressione CTRL+C para encerrar o servidor e o programa.")
	
	if err := http.ListenAndServe(porta, nil); err != nil {
		fmt.Printf("Erro ao iniciar o servidor: %s\n", err)
	}
}
