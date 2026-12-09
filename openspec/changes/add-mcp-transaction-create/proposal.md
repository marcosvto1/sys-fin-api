## Why

Atualmente o cadastro de transacoes esta exposto apenas pela fronteira HTTP. Precisamos expor esse fluxo via MCP para permitir automacoes e integracoes assistidas, sem duplicar regra de negocio fora da arquitetura em camadas.

## What Changes

- Introduzir uma nova capacidade para cadastro de transacoes via MCP.
- Adicionar um adaptador MCP na camada de infraestrutura para receber chamadas externas e encaminhar ao use case de criacao de transacao.
- Reutilizar DTOs, use case e padrao de erro ja existentes para manter consistencia com os endpoints HTTP.
- Definir contrato de entrada e saida da operacao MCP para criacao de transacao.
- Garantir alinhamento com as regras arquiteturais do AGENTS.md (handler/adaptador sem regra de negocio, use case com orquestracao, repository com SQL).

## Capabilities

### New Capabilities
- `mcp-transaction-create`: Expor o cadastro de transacoes por MCP reutilizando a logica de negocio existente e mantendo contrato consistente de validacao e erros.

### Modified Capabilities
- Nenhuma.

## Impact

- Codigo afetado: bootstrap da aplicacao, camada `internal/infra` para novo adaptador MCP, e possivel extensao de contratos/interfaces da aplicacao para composicao do fluxo.
- APIs: nova superficie de integracao MCP para criacao de transacao (sem remover endpoint HTTP existente).
- Dependencias/sistemas: adicao da configuracao e runtime MCP no servico, com impacto no fluxo de autenticacao/autorizacao das chamadas MCP.
