# Arquitetura - sys-fin-api

## Objetivo

Este documento descreve a arquitetura utilizada no projeto, os padroes recorrentes e o fluxo principal da API.

## Stack

- Linguagem: Go (modulo configurado para Go 1.20)
- HTTP: chi (router e middlewares)
- Auth: JWT com go-chi/jwtauth
- Banco: PostgreSQL via database/sql e lib/pq
- Config: variaveis de ambiente com godotenv
- Migrations: golang-migrate (targets no Makefile)

## Organizacao em camadas

A base segue uma arquitetura em camadas com separacao de responsabilidades:

1. Entrada HTTP (bootstrap e rotas)
2. Handlers (adaptadores HTTP)
3. Usecases (regras de negocio)
4. Repositories (persistencia)
5. Entidades de dominio
6. DTOs de entrada e saida

Fluxo principal:

Cliente HTTP -> Handler -> UseCase -> Repository -> PostgreSQL

## Estrutura de pastas (visao logica)

- `cmd/web`: ponto de entrada da aplicacao
- `internal/infra/web/handlers`: handlers/controllers HTTP
- `internal/infra/web/web_routers`: setup de rotas por contexto
- `internal/usecase`: casos de uso e orquestracao de regra
- `internal/usecase/dtos`: contratos de entrada/saida
- `internal/infra/database`: implementacoes de repositorio e interfaces
- `internal/entity`: entidades de dominio
- `pkg/errorable`: padronizacao de erros
- `db/migrations`: versionamento de schema

## Padroes utilizados

### 1) Injecao de dependencia manual

Dependencias sao montadas no bootstrap (`cmd/web/main.go`) sem container IoC.

Beneficios:
- Grafo de dependencias explicito
- Menor complexidade operacional

### 2) Programacao orientada a interfaces

Usecases dependem de contratos de repositorio, e handlers dependem de interfaces de usecase.

Beneficios:
- Testabilidade
- Menor acoplamento entre camadas

### 3) Repository Pattern

Acesso a dados e SQL ficam encapsulados em repositorios na camada `infra/database`.

Beneficios:
- Isolamento da persistencia
- Regras de negocio desacopladas de SQL

### 4) DTO Boundary

A API usa DTOs para entrada e saida, evitando expor entidades diretamente na fronteira HTTP.

Beneficios:
- Contratos de API estaveis
- Menor acoplamento entre transporte e dominio

### 5) Factory/Constructor methods nas entidades

Entidades sao criadas por funcoes `NewX`, centralizando defaults e validacoes iniciais.

## Seguranca e middleware

Middleware padrao observado:

- Request ID
- Logger
- Heartbeat
- Controle de Content-Type
- CORS
- Verificacao/autenticacao JWT para rotas privadas (`/api/v1`)

Rotas publicas relevantes:

- `POST /auth/access_token`
- `POST /users`

## Erros

`pkg/errorable` centraliza contextos de erro e o formato de resposta HTTP.

Padrao de resposta:

- status HTTP
- lista de erros com `context` e `message`

## Decisoes arquiteturais praticas

- Dominio separado da infraestrutura
- Conversao explicita entre entidade e DTO
- Casos de uso com metodo `Execute` como contrato principal
- Persistencia com SQL explicito (sem ORM)

## Pontos de melhoria sugeridos

- Reduzir montagem manual em `main.go` via composition helpers por modulo
- Padronizar parsing de request com `json.Decoder`
- Uniformizar padrao de erros nos handlers
- Remover logs de debug temporarios e nomes inconsistentes

## Resumo

O projeto aplica uma arquitetura em camadas bem definida para API REST, com foco em simplicidade, clareza de responsabilidades e baixo acoplamento. A combinacao de usecases, interfaces e repositorios torna a base adequada para evolucao incremental e cobertura de testes.
