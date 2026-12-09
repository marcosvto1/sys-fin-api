# Prompt de Tarefa

Voce e um agente de codigo neste repositorio Go.
Antes de qualquer acao, leia e siga AGENTS.md e alinhe a solucao com doc/arquitetura.md.

Arquivo alvo:
internal/entity/debt.go

Objetivo da tarefa:
Ajustar validacao do campo date e padronizar json tags

Regras obrigatorias:
1. Respeitar camadas: handler -> usecase -> repository -> entity.
2. Nao colocar regra de negocio em handler ou repository.
3. Usar DTOs na fronteira HTTP.
4. Manter consistencia de erros com pkg/errorable.
5. Nao alterar arquivos fora do escopo.

Entrega esperada:
1. Plano curto de implementacao.
2. Mudancas aplicadas com justificativa tecnica.
3. Validacao final item a item:
- PR pequeno: doc/pr-checklist-curta.md
- PR maior: doc/pr-checklist.md

Formato da validacao final:
- Item: OK ou PENDENTE
- Evidencia: arquivo e linha
- Risco residual: se houver

Se algum item obrigatorio falhar, nao concluir como pronto.
