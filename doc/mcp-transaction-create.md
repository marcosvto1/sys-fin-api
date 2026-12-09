# MCP - Cadastro de Transacoes

Este documento descreve o contrato da operacao MCP para cadastro de transacoes reutilizando o fluxo de negocio existente.

## Objetivo

Expor a criacao de transacoes via adaptador MCP mantendo a arquitetura em camadas:

adaptador MCP -> usecase -> repository -> database

## Autenticacao

A operacao valida token de autorizacao enviado no payload contra a variavel de ambiente `MCP_AUTH_TOKEN`.

- Se `MCP_AUTH_TOKEN` estiver vazio, a validacao de token e ignorada.
- Se estiver configurado e o token divergir, a resposta retorna erro `unauthorized`.

## Contrato de entrada

```json
{
  "auth_token": "seu-token-mcp",
  "transaction": {
    "transaction_type": "debit",
    "description": "Compra mercado",
    "short_description": "mercado",
    "category_id": 1,
    "wallet_id": 1,
    "transaction_at": "2026-05-23",
    "amount": 150.75,
    "paid": true
  }
}
```

## Validacoes obrigatorias

- `transaction_type` obrigatorio
- `description` obrigatorio
- `amount` deve ser maior que zero
- `category_id` e `wallet_id` devem ser maiores que zero
- `transaction_at` deve seguir formato `YYYY-MM-DD`

## Contrato de sucesso

```json
{
  "data": {
    "id": 10,
    "transaction_type": "debit",
    "description": "Compra mercado",
    "short_description": "mercado",
    "category_id": 1,
    "category_name": "Alimentacao",
    "wallet_id": 1,
    "wallet_name": "Carteira Principal",
    "amount": 150.75,
    "transaction_at": "2026-05-23",
    "paid": false,
    "created_at": "2026-05-23",
    "updated_at": ""
  }
}
```

## Contrato de erro

```json
{
  "errors": [
    {
      "context": "invalid_value_field",
      "message": "Invalid value field"
    }
  ]
}
```

## Inicializacao

No bootstrap da aplicacao (`cmd/web/main.go`), o adaptador e inicializado por injecao manual e registrado no registry MCP:

- `mcp.NewTransactionCreateTool(createTransactionUC, os.Getenv("MCP_AUTH_TOKEN"))`
- `mcp.NewRegistry(transactionCreateTool)`
