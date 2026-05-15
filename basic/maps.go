package basic

import "fmt"

// ExemploMaps demonstra a criação e manipulação de mapas (estruturas chave-valor).
func ExemploMaps() {
	// Inicialização de um map literal
	profissoes := map[string]string{
		"Luca": "BackEnd",
	}

	// Adicionando novos elementos
	profissoes["Pedro"] = "FrontEnd"

	// Acessando valores
	fmt.Printf("Profissão do Luca: %s\n", profissoes["Luca"])
	fmt.Printf("Profissão do Pedro: %s\n", profissoes["Pedro"])
}
