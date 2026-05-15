package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"go-bootcamp/api"
	"go-bootcamp/basic"
	"go-bootcamp/concurrency"
	"go-bootcamp/oop"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n=====================================")
		fmt.Println("Menu de Estudos em Go")
		fmt.Println("=====================================")
		fmt.Println("Escolha o que você deseja executar:")
		fmt.Println("1 - Variáveis")
		fmt.Println("2 - Controle de Fluxo")
		fmt.Println("3 - Maps")
		fmt.Println("4 - Structs e Interfaces")
		fmt.Println("5 - Goroutines")
		fmt.Println("6 - Channels")
		fmt.Println("7 - Servidor API")
		fmt.Println("0 - Sair")
		fmt.Print("-> Digite sua opção: ")

		input, _ := reader.ReadString('\n')
		opcao := strings.TrimSpace(input)

		fmt.Println()

		switch opcao {
		case "1":
			fmt.Println("--- Variáveis ---")
			basic.ExemploVariaveis()
		case "2":
			fmt.Println("--- Controle de Fluxo ---")
			basic.ExemploFlowControl()
		case "3":
			fmt.Println("--- Maps ---")
			basic.ExemploMaps()
		case "4":
			fmt.Println("--- Structs e Interfaces ---")
			oop.ExemploStructs()
		case "5":
			fmt.Println("--- Goroutines ---")
			concurrency.ExemploGoroutines()
		case "6":
			fmt.Println("--- Channels ---")
			concurrency.ExemploChannels()
		case "7":
			fmt.Println("--- Servidor API ---")
			fmt.Println("Pressione CTRL+C para encerrar o servidor e fechar o programa.")
			api.ExemploAPI()
		case "0":
			fmt.Println("Saindo do programa. Bons estudos! 👋")
			return // Sai do loop e encerra a aplicação
		default:
			fmt.Println("Opção inválida, tente novamente.")
		}
	}
}
