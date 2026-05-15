package concurrency

import (
	"fmt"
	"sync"
	"time"
)

// ExemploGoroutines demonstra a execução assíncrona usando goroutines e o uso
// de sync.WaitGroup para aguardar a conclusão.
func ExemploGoroutines() {
	var wg sync.WaitGroup

	// Adicionamos 2 ao WaitGroup porque vamos iniciar 2 goroutines
	wg.Add(2)

	go processar("Processo A", &wg)
	go processar("Processo B", &wg)

	// Aguarda até que ambas as goroutines chamem wg.Done()
	wg.Wait()
	fmt.Println("Todas as goroutines finalizaram!")
}

// processar simula um trabalho demorado que roda em uma goroutine.
func processar(name string, wg *sync.WaitGroup) {
	// Garante que o contador do WaitGroup será decrementado quando a função terminar
	defer wg.Done()

	for i := 1; i <= 3; i++ {
		fmt.Printf("  [%s] Executando passo %d\n", name, i)
		time.Sleep(500 * time.Millisecond) // Simula um processamento de 0.5s
	}
}
