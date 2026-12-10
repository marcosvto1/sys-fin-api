# MCP - Listagem de Transacoes

Este documento descreve o contrato interno da ferramenta. Para o contrato público via HTTP (Bearer no cabeçalho e `wallet_id` obrigatório), consulte [MCP no Codex CLI](../docs/mcp-codex-wsl.md).

Este documento descreve o contrato da operacao MCP para listagem de transacoes reutilizando o fluxo de negocio existente.

## Objetivo

Expor a listagem de transacoes via adaptador MCP mantendo a arquitetura em camadas:

adaptador MCP -> usecase -> repository -> database

## Autenticacao

A operacao valida token de autorizacao enviado no payload contra a variavel de ambiente `MCP_AUTH_TOKEN`.

- Se `MCP_AUTH_TOKEN` estiver vazio, a validacao de token e ignorada.
- Se estiver configurado e o token divergir, a resposta retorna erro `unauthorized`.

## Contrato de entrada

```json
{
  "auth_token": "seu-token-mcp",
  "filters": {
    "page_number": 1,
    "page_size": 10,
    "month": "05",
    "year": "2026",
    "category_id": -1,
    "wallet_id": -1
  }
}
```

## Validacoes obrigatorias

- `page_number` deve ser maior que zero
- `page_size` deve ser maior que zero
- `category_id` quando informado deve ser maior que zero (ou `-1` para ignorar filtro)
- `wallet_id` quando informado deve ser maior que zero (ou `-1` para ignorar filtro)
- `month` quando informado deve seguir formato `MM` entre `01` e `12`
- `year` quando informado deve seguir formato `YYYY`
- `month` e `year` devem ser enviados em conjunto

## Contrato de sucesso

```json
{
  "data": {
    "items": [
      {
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
        "paid": true,
        "created_at": "2026-05-23",
        "updated_at": ""
      }
    ],
    "meta": {
      "paginate": {
        "page_number": 1,
        "page_size": 10,
        "total_pages": 3,
        "total_registers": 23
      }
    }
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

No bootstrap da aplicacao (`cmd/web/main.go`), a tool e inicializada por injecao manual e registrada no registry MCP:

- `mcp.NewTransactionListTool(findTransactionUC, os.Getenv("MCP_AUTH_TOKEN"))`
- `mcp.NewRegistry(transactionCreateTool, transactionListTool)`
