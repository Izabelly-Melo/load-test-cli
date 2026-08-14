# Load Test CLI em Go

CLI para executar testes de carga HTTP, com total exato de requisições, concorrência configurável e relatório final no console.

## Estrutura

Seguindo o mesmo padrão de organização do projeto anterior:

- `cmd/load-test`: entrada da aplicação e interpretação dos parâmetros de linha de comando.
- `internal/loadtest`: regra de negócio, pool de workers e geração do relatório.

## Parâmetros

| Parâmetro | Descrição |
| --- | --- |
| `--url` | URL HTTP ou HTTPS a testar. |
| `--requests` | Total exato de requisições a realizar. Deve ser maior que zero. |
| `--concurrency` | Máximo de requisições simultâneas. Deve ser maior que zero. |

## Build e execução com Docker

Na pasta deste projeto:

```sh
docker build -t load-test-cli .
docker run --rm load-test-cli --url=http://google.com --requests=1000 --concurrency=10
```

Se a URL estiver em um serviço da sua máquina, no Docker Desktop use `host.docker.internal` em vez de `localhost`:

```sh
docker run --rm load-test-cli --url=http://host.docker.internal:8080 --requests=100 --concurrency=10
```

## Exemplo de relatório

```text
Load test report
Total time: 1.42s
Total requests: 1000
HTTP 200: 987
Other HTTP status codes:
  404: 8
  500: 5
Failed requests: 0
```

`Total requests` sempre é igual a `--requests`. Falhas de conexão e timeout entram em `Failed requests`, pois não possuem status HTTP.

## Testes locais

```sh
go test ./...
```
