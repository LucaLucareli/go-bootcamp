# Estudos em Go

Repositório de estudos práticos em Go (Golang). 

Aqui você encontrará código refatorado e organizado profissionalmente para acelerar o seu aprendizado sobre os paradigmas da linguagem.

## Estrutura do Projeto

O código está isolado em pastas que funcionam como **packages** no ecossistema Go.

```text
├── main.go               # Ponto de entrada (Runner CLI interativo)
├── go.mod                # Gerenciador de módulos
├── basic/                # Variáveis, Maps, Controle de fluxo
├── concurrency/          # Goroutines e Channels
├── oop/                  # Structs, Métodos e Interfaces
├── tests/                # Casos de testes unitários nativos
├── api/                  # Servidor Web HTTP básico
└── docs/                 # Material teórico e explicações detalhadas
```

## Documentação dos Conceitos

Clique nos links abaixo para aprofundar seu conhecimento nos conceitos que está estudando:

- 📘 [Conceitos Básicos (Variáveis, If/Else, Maps)](docs/basic_concepts.md)
- 📙 [Orientação a Objetos (Structs e Interfaces)](docs/oop.md)
- 📗 [Concorrência (Goroutines e Channels)](docs/concurrency.md)
- 📕 [Testes Nativos e Servidor API HTTP](docs/testing_and_api.md)

---

## Como Executar o Código

### 1. Menu Interativo via CLI
O arquivo principal foi construído como um **Menu Interativo de Linha de Comando**. Para acessá-lo, execute:

```bash
go run .
```

Você verá um menu amigável e poderá escolher através de números qual aula você deseja testar em tempo real.  
*(Ao escolher o Servidor API, lembre-se que o programa será bloqueado aguardando requisições na porta 8080. Pressione `CTRL+C` no terminal para encerrá-lo).*

### 2. Rodando os Testes Unitários
Para disparar e avaliar a suíte de testes usando a biblioteca padrão do Go, rode:

```bash
go test ./tests -v
```
