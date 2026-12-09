## 1. MCP Integration Setup

- [x] 1.1 Definir interface e contrato da operacao MCP de criacao de transacao (entrada, saida e erros).
- [x] 1.2 Adicionar estrutura de adaptador MCP na camada de infraestrutura seguindo padrao arquitetural do projeto.
- [x] 1.3 Integrar inicializacao do adaptador MCP no bootstrap com injecao manual de dependencias.

## 2. Transaction Creation Flow Reuse

- [x] 2.1 Conectar adaptador MCP ao `CreateTransactionUseCase` sem adicionar regra de negocio no adaptador.
- [x] 2.2 Reutilizar DTOs de transacao existentes no mapeamento de payload MCP.
- [x] 2.3 Garantir padronizacao de erros da operacao MCP conforme `pkg/errorable`.

## 3. Validation and Security

- [x] 3.1 Definir e implementar validacoes obrigatorias do payload MCP para criacao de transacao.
- [x] 3.2 Definir estrategia de autenticacao/autorizacao para chamadas MCP no contexto da API.
- [x] 3.3 Validar que o fluxo final segue adaptador -> usecase -> repository -> database.

## 4. Verification and Documentation

- [x] 4.1 Criar testes para sucesso e falhas da operacao MCP de cadastro de transacoes.
- [x] 4.2 Atualizar documentacao de uso da nova capacidade MCP (contrato e exemplos).
- [x] 4.3 Executar validacoes finais (`go test ./...` e checklist de PR) antes de concluir a implementacao.
