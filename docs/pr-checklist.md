# PR Checklist

Use esta checklist antes de abrir ou aprovar um Pull Request.

## Informacoes da mudanca

- [ ] Objetivo da mudanca descrito de forma clara.
- [ ] Escopo delimitado (sem alteracoes nao relacionadas).
- [ ] Issue/tarefa vinculada (quando aplicavel).

## Arquitetura e padroes

- [ ] A mudanca respeita a arquitetura em camadas (handler -> usecase -> repository -> entity).
- [ ] Nao foi adicionada regra de negocio em handler.
- [ ] Nao foi adicionada regra de negocio em repository.
- [ ] Usecases dependem de interfaces, nao de implementacoes concretas.
- [ ] DTOs de entrada/saida foram usados na fronteira HTTP.

## API e contratos

- [ ] Endpoints novos/alterados estao documentados.
- [ ] Status code HTTP condiz com o comportamento esperado.
- [ ] Payloads JSON possuem tags e nomes consistentes.
- [ ] Compatibilidade retroativa foi avaliada.

## Erros e observabilidade

- [ ] Respostas de erro seguem o padrao de `pkg/errorable`.
- [ ] Mensagens de erro nao expõem informacoes sensiveis.
- [ ] Logs de debug temporarios foram removidos.

## Banco de dados e migrations

- [ ] Alteracoes de schema possuem migration up/down.
- [ ] SQL ficou restrito a camada de repository.
- [ ] Queries novas foram validadas para performance basica.

## Seguranca

- [ ] Rotas privadas permanecem protegidas por JWT.
- [ ] Rotas publicas foram revisadas com atencao.
- [ ] Validacoes de entrada foram aplicadas (camada adequada).

## Qualidade de codigo

- [ ] Arquivos alterados foram formatados com gofmt.
- [ ] Nomes de tipos/funcoes variaveis estao claros e consistentes.
- [ ] Nao ha codigo morto, TODO sem contexto, ou comentarios obsoletos.
- [ ] Nao foram introduzidas dependencias novas sem justificativa.

## Testes e validacao

- [ ] Testes unitarios/integracao foram atualizados (quando aplicavel).
- [ ] `go test ./...` executou com sucesso.
- [ ] Fluxos principais impactados foram testados manualmente.

## Revisao final

- [ ] Diff revisado arquivo por arquivo.
- [ ] Sem mudancas acidentais de formatacao em massa.
- [ ] PR possui descricao objetiva de risco e plano de rollback (quando necessario).

## Modelo rapido para descricao de PR

### Contexto

Descreva o problema e a motivacao da mudanca.

### O que foi alterado

Liste os principais pontos implementados.

### Como validar

1. Passo 1
2. Passo 2
3. Resultado esperado

### Riscos

Liste riscos tecnicos e impactos.

### Rollback

Descreva como reverter em caso de incidente.
