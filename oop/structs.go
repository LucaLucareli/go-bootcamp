package oop

import "fmt"

// Pessoa representa uma entidade com nome e idade.
type Pessoa struct {
	Nome  string
	Idade int8
}

// Comunicador define um comportamento que qualquer tipo pode implementar se fornecer o método Apresentar.
type Comunicador interface {
	Apresentar()
}

// ExemploStructs demonstra o uso de structs, métodos e interfaces.
func ExemploStructs() {
	pessoa1 := &Pessoa{
		Nome:  "Luca",
		Idade: 18,
	}

	// Realizando a apresentação usando a interface
	RealizarApresentacao(pessoa1)
}

// RealizarApresentacao aceita qualquer tipo que implemente a interface Comunicador.
func RealizarApresentacao(c Comunicador) {
	c.Apresentar()
}

// Apresentar é um método do tipo Pessoa, fazendo com que Pessoa implemente Comunicador.
func (p Pessoa) Apresentar() {
	fmt.Printf("Olá, meu nome é %s e eu tenho %d anos.\n", p.Nome, p.Idade)
}
