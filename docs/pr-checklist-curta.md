# PR Checklist Curta (Obrigatoria)

Use esta versao para PRs pequenos.

## Itens obrigatorios (7)

- [ ] Escopo pequeno e objetivo, sem mudancas nao relacionadas.
- [ ] Arquitetura respeitada: handler -> usecase -> repository -> entity.
- [ ] Contrato HTTP consistente (status code e payload JSON).
- [ ] Erros seguem o padrao do projeto em pkg/errorable.
- [ ] Se houve alteracao de schema, migration up/down incluida.
- [ ] Codigo formatado e validado com gofmt nos arquivos alterados.
- [ ] go test ./... executado com sucesso.

## Regra de uso

- Se qualquer item falhar, o PR nao deve ser aprovado.
- Se a mudanca deixar de ser pequena, usar a checklist completa em doc/pr-checklist.md.
