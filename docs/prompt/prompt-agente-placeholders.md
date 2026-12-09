# Prompt com Placeholders (Endpoint + Migration + Testes)

Voce e um agente de codigo neste repositorio Go.
Siga AGENTS.md e doc/arquitetura.md.

Contexto:
- Dominio: <users|wallets|categories|transactions|subscriptions|movies|debts>
- Tipo de mudanca: <endpoint|regra de negocio|persistencia|refactor>
- Risco: <baixo|medio|alto>

Implementar:
1. Endpoint: <METODO> <ROTA>
2. Handler: <nome do handler>
3. UseCase: <nome do usecase>
4. Repository: <metodos e SQL>
5. DTOs: <entrada/saida>

Banco:
- Ha alteracao de schema? <sim|nao>
- Se sim, criar migration up/down com nome: <nome migration>

Testes e validacao:
1. Atualizar/adicionar testes necessarios.
2. Executar go test ./...
3. Conferir checklist:
- PR pequeno: doc/pr-checklist-curta.md
- PR maior: doc/pr-checklist.md

Saida esperada:
1. Resumo tecnico da implementacao.
2. Lista de arquivos alterados.
3. Validacao final item a item (OK/PENDENTE).
4. Riscos e plano de rollback (se aplicavel).
