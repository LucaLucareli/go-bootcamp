# Testes e APIs em Go

Conceitos obrigatórios no dia a dia de um desenvolvedor backend Go!

## Testes Unitários (`tests/`)
Diferente de Node.js onde dependemos de bibliotecas com Jest ou Mocha, o Go já vem com ferramentas de Testes imbutidas dentro dele!
- Arquivos de teste sempre terminam com a extensão `_test.go`.
- Funções de teste recebem o construtor `t *testing.T`.
- O pacote `testing` cuida de rodar nosso código de produção e avaliar se as asserções estão erradas com métodos como `t.Errorf()`.
- O comando padrão para varrer todo o seu repositório procurando e executando baterias de testes é `go test ./...` ou num diretório específico `go test ./tests`.

## API HTTP Básica (`api/`)
A biblioteca padrão web do Go, a `net/http`, é insanamente poderosa. Diferente do ecossistema JS onde o `Express.js` dita as regras, em Go muitas empresas grandes rodam seus servidores apenas com a API nativa do Go, sem nenhum framework extra.
- Criamos nossas rotas de escuta com `http.HandleFunc("/rota", callback)`.
- Lidamos e devolvemos requisições via JSON usando as structs alinhadas à ferramenta nativa `encoding/json`.
- Disparamos o servidor web usando `http.ListenAndServe(":8080", nil)`. Lembre-se: Este comando intencionalmente "bloqueia" seu terminal (ele entra em Loop Infinito para ficar aguardando novas requisições).
