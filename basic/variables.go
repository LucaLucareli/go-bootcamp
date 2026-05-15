package basic

import "fmt"

// ExemploVariaveis demonstra a declaração e uso básico de variáveis em Go.
func ExemploVariaveis() {
	// Declaração explícita
	var cidade string = "Itajaí"
	
	// Declaração implícita (inferência de tipo)
	// estado := "Santa Catarina"

	fmt.Printf("Cidade: %s\n", cidade)
}
