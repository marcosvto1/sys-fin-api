## Context

O projeto possui cadastro de transacoes exposto via HTTP com arquitetura em camadas (adaptador HTTP -> use case -> repository -> entidade). Nao existe integracao MCP implementada no repositorio atualmente. O objetivo e adicionar uma nova fronteira de entrada para criar transacoes sem duplicar regra de negocio e mantendo as convencoes do AGENTS.md.

## Goals / Non-Goals

**Goals:**
- Expor operacao MCP para cadastro de transacoes reutilizando o use case existente.
- Manter separacao de responsabilidades: adaptador MCP sem regra de negocio.
- Preservar consistencia de contrato de entrada, resposta e erro entre MCP e HTTP.
- Definir estrategia de autenticacao/autorizacao para chamadas MCP.

**Non-Goals:**
- Substituir ou remover endpoints HTTP existentes de transacao.
- Reescrever repositorios SQL de transacoes.
- Introduzir mudancas amplas em dominios nao relacionados.

## Decisions

1. **MCP como novo adaptador de entrada na camada de infraestrutura**
   - Racional: segue o padrao arquitetural atual, equivalente ao papel dos handlers HTTP.
   - Alternativas consideradas:
     - MCP chamando endpoint HTTP interno: descartado por acoplamento adicional de protocolo e autenticacao duplicada.
     - MCP com logica propria de transacao: descartado por violar AGENTS (regra fora do use case).

2. **Reuso do `CreateTransactionUseCase` e DTOs atuais como contrato base**
   - Racional: evita divergencia funcional entre canais de entrada e reduz risco de inconsistencias.
   - Alternativas consideradas:
     - DTO exclusivo para MCP: aceitavel apenas se houver necessidade de campos adicionais; por ora nao necessario.

3. **Padronizacao de erro via `pkg/errorable` na resposta MCP**
   - Racional: consistencia semantica entre canais e melhor previsibilidade para consumidores.
   - Alternativas consideradas:
     - Erros livres por ferramenta MCP: descartado por baixa padronizacao.

4. **Composicao no bootstrap com dependencia explicita**
   - Racional: projeto ja utiliza injecao manual em `cmd/web/main.go`; nova composicao deve seguir mesma abordagem.
   - Alternativas consideradas:
     - Container DI: fora de escopo e adiciona complexidade nao necessaria.

## Risks / Trade-offs

- [Risco] Divergencia de validacao entre HTTP e MCP caso parsing seja duplicado. -> Mitigacao: centralizar validacao no use case e manter adaptador fino.
- [Risco] Ambiguidade de identidade/autorizacao no contexto MCP. -> Mitigacao: definir requisito explicito de autenticacao no spec e implementar estrategia unica.
- [Risco] Evolucao de contrato MCP quebrar consumidores. -> Mitigacao: versionar ferramentas MCP e preservar compatibilidade retroativa.
- [Trade-off] Reusar DTO atual acelera entrega, mas pode limitar customizacao de payload MCP no curto prazo.
