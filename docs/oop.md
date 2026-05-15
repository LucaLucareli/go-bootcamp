# Orientação a Objetos em Go

Diferente de linguagens tradicionais como Java ou C#, o Go tem um jeito muito próprio de implementar conceitos orientados a objeto. Encontre exemplos na pasta `oop/`.

## Structs
Em vez de `class`, usamos `struct`. 
Uma struct agrupa uma série de variáveis e tipos sob um nome em comum. No nosso caso, estruturamos a entidade `Pessoa` que tem `Nome` e `Idade`.

## Métodos
Funções podem se transformar em "métodos de uma struct". 
Ao criar `func (p Pessoa) Apresentar()`, o `(p Pessoa)` é conhecido como *Receiver*. A partir daí, a struct pessoa ganha a habilidade de executar `.Apresentar()`.

## Interfaces e Polimorfismo
A coisa mais incrível de Go. O polimorfismo é alcançado via `interfaces`.
A mágica aqui é: **Interfaces são implementadas implicitamente**. 

Você não escreve `class Pessoa implements Comunicador`. Se a interface exige que você tenha o método `Apresentar()` e você cria um na sua `struct Pessoa`, o Go detecta isso em tempo de compilação automaticamente. A partir daquele instante, a `Pessoa` é formalmente reconhecida como um `Comunicador` por todo o ecossistema!
