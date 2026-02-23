# Dollar Quote Challenge (Go)

Projeto em Go com `client.go` e `server.go` para consultar cotação USD/BRL, persistir em SQLite com GORM e salvar o resultado em arquivo.

## Requisitos

- Go 1.25+

## Estrutura

- `server.go`: sobe o servidor HTTP na porta `8080` e expõe `/cotacao`
- `client.go`: consome `/cotacao` com timeout e grava `cotacao.txt`
- `quotes.db`: banco SQLite (criado automaticamente)

## Timeouts (context)

- Server -> API externa: `200ms`
- Server -> banco SQLite: `10ms`
- Client -> server: `300ms`

## Como rodar

1. Baixar dependências:

```bash
go mod tidy
```

2. Em um terminal, iniciar o servidor:

```bash
go run server.go
```

3. Em outro terminal, executar o cliente:

```bash
go run client.go
```

## Saída esperada

- Arquivo `cotacao.txt` criado na raiz com o formato:

```text
Dólar: {valor}
```

- Exemplo:

```text
Dólar: 5.1517
```

## Endpoint

- `GET http://127.0.0.1:8080/cotacao`
- Resposta JSON:

```json
{"bid":"5.1517"}
```
