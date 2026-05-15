# Conceitos Básicos de Go

Este documento aborda os conceitos iniciais da linguagem encontrados na pasta `basic/`.

## Variáveis (`variables.go`)
- **Declaração explícita**: `var nome string = "Valor"`. Define de forma clara o tipo na compilação.
- **Inferência de tipo (Shorthand)**: `nome := "Valor"`. O Go entende automaticamente que é uma string. Muito usado no dia a dia por ser mais enxuto.

## Controle de Fluxo (`flow_control.go`)
- **If/Else**: A sintaxe não utiliza parênteses obrigatórios por volta da condição.
- **For**: Em Go, a estrutura `for` é soberana. Não existe `while` ou `do-while`, você usa o `for` para resolver todas as repetições.
- **Slices e Range**: Go usa *slices* ao invés de arrays engessados na maioria do tempo. A palavra reservada `range` facilita demais iterar sobre eles, porque nos fornece diretamente a posição (`index`) e o valor daquele index em cada volta do loop.

## Maps/Dicionários (`maps.go`)
Estruturas de Chave e Valor.
- Declarado usando a sintaxe `map[TipoDaChave]TipoDoValor`.
- É a forma ideal de criar "dicionários", facilitando o acesso direto a dados através da chave em memória (sem precisar iterar tudo para achar um valor).
