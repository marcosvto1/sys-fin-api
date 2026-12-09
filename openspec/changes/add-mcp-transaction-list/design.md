## Context

O projeto ja possui listagem de transacoes via HTTP e criacao de transacao via MCP. Falta a capacidade MCP para consultas paginadas com filtros, o que limita automacoes de leitura. A arquitetura do repositorio exige fronteiras finas de adaptador, concentrando regra de negocio no use case e SQL no repository.

## Goals / Non-Goals

**Goals:**
- Expor listagem de transacoes via MCP reutilizando use case existente de busca.
- Manter consistencia de validacao e erros no padrao `pkg/errorable`.
- Definir contrato de entrada com filtros comuns e pagina.
- Definir contrato de saida com itens e metadados de paginacao.
- Preservar fluxo arquitetural adaptador -> usecase -> repository -> database.

**Non-Goals:**
- Substituir endpoints HTTP de listagem.
- Reescrever consulta SQL de transacoes fora do necessario para reaproveitamento.
- Introduzir novo mecanismo de autenticacao diferente do padrao MCP atual.

## Decisions

1. **Criar `TransactionListTool` na camada `internal/infra/mcp`**
   - Racional: manter consistencia com `TransactionCreateTool` e com a arquitetura em camadas.
   - Alternativas consideradas:
     - Chamar endpoint HTTP internamente: descartado por acoplamento de protocolo e dupla serializacao.
     - Implementar consulta direto no adaptador MCP: descartado por violar separacao de responsabilidades.

2. **Reutilizar `FindTransactionUseCase` e DTOs de busca como base do contrato**
   - Racional: evita divergencia funcional entre HTTP e MCP e reduz custo de manutencao.
   - Alternativas consideradas:
     - DTO exclusivo MCP com campos diferentes: aceitavel apenas se surgir requisito de filtro nao suportado; inicialmente desnecessario.

3. **Padronizar resposta MCP com envelope `{ data, errors }`**
   - Racional: mesmo padrao semantico ja adotado na tool de criacao facilita consumo por clientes MCP.
   - Alternativas consideradas:
     - Retornar erros fora de `errors[]`: descartado por inconsistencias de parsing e observabilidade.

4. **Manter autenticacao por token compartilhado (`MCP_AUTH_TOKEN`)**
   - Racional: estrategia ja existente no projeto, com baixo impacto para extensao da nova capability.
   - Alternativas consideradas:
     - JWT dedicado por ferramenta: fora de escopo inicial; pode ser evolucao futura.

## Risks / Trade-offs

- [Risco] Filtros MCP e HTTP podem divergir com o tempo. -> Mitigacao: centralizar no DTO/use case compartilhado e testar cenarios equivalentes.
- [Risco] Alto volume de resultados sem pagina valida pode degradar desempenho. -> Mitigacao: exigir parametros de pagina com validacao minima no adaptador/use case.
- [Trade-off] Reuso rapido acelera entrega, mas limita customizacoes MCP especificas no curto prazo.
- [Risco] Token fixo compartilhado tem governanca mais fraca. -> Mitigacao: documentar rotacao e considerar evolucao para credenciais por cliente.
