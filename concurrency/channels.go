package concurrency

import (
	"fmt"
	"time"
)

// ExemploChannels demonstra a comunicação entre goroutines usando canais.
func ExemploChannels() {
	// Cria um canal de strings
	mensagens := make(chan string)

	// Inicia a goroutine de envio
	go enviar(mensagens)

	fmt.Println("Aguardando mensagem no canal...")
	
	// Bloqueia até que uma mensagem seja recebida
	resultado := <-mensagens
	
	fmt.Printf("Mensagem recebida: %s\n", resultado)
}

// enviar envia uma mensagem para o canal após um pequeno delay.
func enviar(c chan string) {
	time.Sleep(1 * time.Second) // Simula um processamento
	c <- "Ping!"
}
