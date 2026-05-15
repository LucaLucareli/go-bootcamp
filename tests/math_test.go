package tests

import "testing"

// TestSoma testa a função Soma do nosso pacote
func TestSoma(t *testing.T) {
	resultado := Soma(2, 3)
	esperado := 5

	// Se o resultado não for o esperado, o teste falha
	if resultado != esperado {
		t.Errorf("Soma incorreta! Resultado: %d, Esperado: %d", resultado, esperado)
	}
}

// TestMultiplica testa a função Multiplica
func TestMultiplica(t *testing.T) {
	resultado := Multiplica(4, 5)
	esperado := 20

	if resultado != esperado {
		t.Errorf("Multiplicação incorreta! Resultado: %d, Esperado: %d", resultado, esperado)
	}
}
