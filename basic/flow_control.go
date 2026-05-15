package basic

import "fmt"

// ExemploFlowControl demonstra estruturas de controle de fluxo como if/else e loops.
func ExemploFlowControl() {
	cidade := "Itajaí"

	// Condicional If/Else
	if cidade == "Itajaí" {
		// Loop For
		for i := 0; i < 3; i++ {
			fmt.Printf("[%d] Você está em Santa Catarina!\n", i)
		}
	} else {
		fmt.Println("Você está em outro estado.")
	}

	fmt.Printf("Soma de 1 + 2 = %d\n", soma(1, 2))

	listarCidades(cidade)
}

// soma retorna a adição de dois números inteiros.
func soma(num1, num2 int) int {
	return num1 + num2
}

// listarCidades demonstra o uso de slices e iteração com range.
func listarCidades(cidade string) {
	// Slice de strings
	cidades := []string{"Florianópolis", "Blumenau", "Joinville"}

	// Adicionando um novo elemento ao slice
	cidades = append(cidades, cidade)

	fmt.Println("Lista de cidades:")
	for index, c := range cidades {
		fmt.Printf("  %d: %s\n", index, c)
	}
}
