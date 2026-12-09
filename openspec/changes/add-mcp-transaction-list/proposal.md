## Why

Atualmente o MCP cobre apenas criacao de transacoes, enquanto consultas seguem apenas pela fronteira HTTP. Precisamos expor listagem de transacoes via MCP para suportar automacoes de leitura, analises assistidas e integracoes que dependem de consulta paginada com filtros.

## What Changes

- Introduzir operacao MCP para listagem de transacoes com paginacao.
- Reutilizar o fluxo existente de busca de transacoes no use case para evitar duplicacao de regra.
- Definir contrato de entrada com filtros comuns (periodo, carteira, categoria, tipo e pago).
- Definir contrato de saida com metadados de paginacao e lista de transacoes.
- Padronizar erros MCP no mesmo formato de contexto/mensagem usado no projeto.
- Definir autenticacao/autorizacao da operacao MCP de listagem alinhada ao padrao atual de MCP.

## Capabilities

### New Capabilities
- `mcp-transaction-list`: Expor listagem de transacoes via MCP com filtros e paginacao, reutilizando o use case de consulta e mantendo contratos consistentes de validacao e erros.

### Modified Capabilities
- Nenhuma.

## Impact

- Codigo afetado: bootstrap da aplicacao, camada `internal/infra/mcp` (novos contratos e tool de listagem), e possiveis extensoes de interfaces para registry MCP.
- APIs: nova superficie de integracao MCP para consulta/listagem de transacoes, sem remover endpoints HTTP existentes.
- Dependencias/sistemas: sem novas dependencias obrigatorias; impacto em configuracao de token MCP e observabilidade de consultas.
