## 1. MCP Contract and Registry

- [x] 1.1 Definir contratos de entrada e saida da tool MCP de listagem de transacoes (payload, data e errors).
- [x] 1.2 Estender o registry MCP para incluir a nova tool de listagem mantendo compatibilidade com a tool de criacao.
- [x] 1.3 Integrar inicializacao da tool de listagem no bootstrap com injecao manual de dependencias.

## 2. Listing Flow Reuse

- [x] 2.1 Conectar a tool MCP ao `FindTransactionUseCase` sem adicionar regra de negocio no adaptador.
- [x] 2.2 Reutilizar DTOs existentes de busca/listagem de transacoes no mapeamento de argumentos MCP.
- [x] 2.3 Garantir que o fluxo execute em cadeia adaptador -> usecase -> repository -> database.

## 3. Validation, Auth and Error Mapping

- [x] 3.1 Implementar validacoes obrigatorias para pagina e filtros (incluindo formatos de data quando aplicavel).
- [x] 3.2 Aplicar autenticacao MCP com `MCP_AUTH_TOKEN` no fluxo de listagem.
- [x] 3.3 Padronizar resposta de erro no formato `{ context, message }` com base em `pkg/errorable`.

## 4. Tests and Documentation

- [x] 4.1 Criar testes unitarios para cenarios de sucesso, nao autorizado, payload invalido e erro de use case/repository.
- [x] 4.2 Atualizar documentacao da capability MCP de listagem com exemplos de request/response.
- [x] 4.3 Executar validacao final (`go test ./...`) e checklist de PR antes de concluir.
