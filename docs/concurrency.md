# Concorrência em Go

A concorrência é considerada o grande trunfo do Go e um de seus maiores diferenciais. Veja na pasta `concurrency/`.

## Goroutines (`goroutines.go`)
- Goroutines são como threads, porém gerenciadas pelo *runtime* da própria linguagem (e não pelo Sistema Operacional).
- Isso as torna levíssimas (custam poucos Kilobytes). Você pode ter milhões de goroutines rodando num PC básico.
- Para rodar qualquer função assincronamente (em paralelo/concorrente), basta usar a palavra `go` na frente. Exemplo: `go fazerMagia()`.
- Utilizamos o pacote nativo `sync.WaitGroup` para garantir que a função principal só vai acabar (morrer) quando nossas tarefas assíncronas em paralelo terminarem de ser executadas.

## Channels (`channels.go`)
- Quando temos várias rotinas rodando em paralelo, frequentemente elas precisam enviar dados de uma pra outra. 
- Go nos dá os `Channels` (`chan`). É como se fosse um "cano" condutor de dados seguro para threads.
- Uma goroutine joga um dado pra dentro (`canal <- "olá"`) e a outra captura o dado do outro lado (`msg := <- canal`).
- Isso segue a máxima do Go: *"Não se comunique compartilhando memória; em vez disso, compartilhe memória se comunicando."*
