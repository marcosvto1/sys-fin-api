# AGENTS.md

Este arquivo define como agentes de codigo devem operar neste repositorio.

## Contexto do projeto

- Projeto: API financeira (sys-fin-api)
- Linguagem principal: Go
- Versao alvo de Go: 1.20 (ver `go.mod`)
- HTTP/router: `github.com/go-chi/chi/v5`
- Autenticacao: `github.com/go-chi/jwtauth`
- Banco: PostgreSQL (`database/sql` + `github.com/lib/pq`)
- Configuracao: `.env` com `godotenv`
- Migrations: `golang-migrate` com scripts em `db/migrations`

## Arquitetura e padroes obrigatorios

Ao contribuir, respeitar a arquitetura em camadas:

1. Handler HTTP
2. UseCase
3. Repository
4. Entity

Regras:

- Nao colocar regra de negocio em handler.
- Nao colocar regra de negocio em repository.
- Usecases devem orquestrar a regra e depender de interfaces.
- Repositories devem encapsular SQL e mapear para entidades.
- Fronteira HTTP deve usar DTOs de entrada e saida.

## Estrutura esperada por camada

- `cmd/web`: bootstrap da aplicacao
- `internal/infra/web/handlers`: adaptadores HTTP
- `internal/usecase`: logica de negocio
- `internal/usecase/dtos`: contratos de payload
- `internal/infra/database`: persistencia e interfaces
- `internal/entity`: dominio
- `pkg/errorable`: padrao de erros

## Dominios de negocio atuais

- users
- wallets
- categories
- transactions
- subscriptions
- movies
- debts

Diretriz:

- Ao adicionar endpoint novo, manter consistencia de nomenclatura e fluxo entre esses dominios.

## Convencoes de implementacao

- Preferir nomes claros: `CreateXUseCase`, `FindXUseCase`, `XRepository`, `XController`.
- Manter metodo `Execute` como API principal de usecases.
- Toda entrada/saida HTTP deve ser serializavel por JSON com tags explicitas.
- Validacoes de dominio devem ficar no dominio/usecase, nao no handler.
- Evitar dependencia cruzada entre contextos sem interface.

## Erros e respostas HTTP

- Reaproveitar `pkg/errorable` para padronizar erros.
- Preservar estrutura consistente de resposta para erros.
- Evitar mensagens tecnicas sensiveis para o cliente.

## Banco e migrations

Comandos existentes no `Makefile`:

- `make createmigration name=<nome>`
- `make migrateup`
- `make migratedown`

Diretriz:

- Toda alteracao de schema deve vir com migration `up/down`.
- Evitar SQL acoplado fora da camada de repository.

## Qualidade e verificacao

Antes de finalizar mudancas:

1. Compilar e validar pacote:
   `go test ./...`
2. Quando aplicavel, validar formatting:
   `gofmt -w <arquivos alterados>`
3. Garantir que novas rotas passam por auth adequada (publica vs privada).

## Escopo de alteracoes

- Fazer mudancas pequenas e focadas.
- Nao reformatar arquivos nao relacionados.
- Nao introduzir novas dependencias sem justificativa clara.
- Preservar contratos publicos existentes, salvo solicitacao explicita.

## Checklist rapido para agentes

1. A mudanca respeita as camadas?
2. O handler apenas adapta HTTP?
3. O usecase contem a regra de negocio?
4. O repository concentra SQL?
5. DTOs e erros estao consistentes?
6. Testes/compilacao foram executados?
