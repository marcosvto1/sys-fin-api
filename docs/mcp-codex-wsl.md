# sys-fin-api no Codex CLI (WSL)

O endpoint é `/mcp`, via **Streamable HTTP**. Ele não usa a rota legada `/mcp/sse`. O patch foi preparado sobre o commit `3f4c18f` do `main` e substitui o patch anterior.

## 1. Aplicar e testar

No checkout do repositório, guarde ou confira suas alterações locais antes de aplicar o patch:

```bash
git apply --check /caminho/sys-fin-api-mcp-wsl-v2.patch
git apply /caminho/sys-fin-api-mcp-wsl-v2.patch
go version         # use Go 1.25 ou mais recente
go test ./...
```

Os testes verificam handshake e descoberta das duas ferramentas, autenticação, isolamento por carteira, filtros SQL e paginação. O teste HTTP usa implementações simuladas das ferramentas e não acessa o banco de produção.

## 2. Subir localmente

Use um PostgreSQL **de teste** com migrations e uma carteira e categoria de teste já cadastradas. Ajuste os valores no exemplo. Rode estes comandos no mesmo terminal:

```bash
export MCP_ENABLED=true
export MCP_WALLET_IDS=7       # IDs reais de teste; vários: 7,8
export MCP_AUTH_TOKEN="$(openssl rand -hex 32)"
export SYS_FIN_MCP_TOKEN="$MCP_AUTH_TOKEN"
export PORT=8080
printf 'DATABASE_URL do banco de teste: '
IFS= read -r -s DATABASE_URL
printf '\n'
export DATABASE_URL
run_dir=$(mktemp -d)
if go build -o "$run_dir/sys-fin-api" ./cmd/web; then
  "$run_dir/sys-fin-api" &
  sys_fin_pid=$!
  trap 'kill "$sys_fin_pid" 2>/dev/null || true; rm -f -- "$run_dir/sys-fin-api"; rmdir -- "$run_dir"' EXIT
fi
```

Caso o app já esteja rodando, não inicie outro na mesma porta. Use a mesma credencial no app e no cliente. Não salve credenciais no Git nem as cole no chat. Sem `MCP_ENABLED=true` não há rota; com a flag ligada e token ou lista inválida, o app não inicia.

## 3. Configurar o Codex no WSL

Para testar sem alterar sua configuração normal do Codex, você pode usar outro nome, como `sys-fin-api-local`. No terminal em que a variável `SYS_FIN_MCP_TOKEN` está exportada:

```bash
codex mcp add sys-fin-api --url http://127.0.0.1:8080/mcp \
  --bearer-token-env-var SYS_FIN_MCP_TOKEN
codex mcp list
```

Em `~/.codex/config.toml`, acrescente esta opção à tabela que o comando criou (não duplique o cabeçalho):

```toml
[mcp_servers.sys-fin-api]
url = "http://127.0.0.1:8080/mcp"
bearer_token_env_var = "SYS_FIN_MCP_TOKEN"
default_tools_approval_mode = "prompt"
```

Abra `codex` a partir desse mesmo terminal. Digite `/mcp` para verificar a conexão e ver as ferramentas sem gravar nada. O comando `codex mcp list` sozinho só verifica a configuração.

- `list_transactions`: somente leitura. Informe `filters.wallet_id` (uma carteira autorizada), `page_number` e `page_size` (máximo 100). `month` e `year` são opcionais e, se usados, devem vir juntos. `category_id` é opcional. O total de registros e o total de páginas respeitam os filtros, inclusive a carteira. Para um teste sem escrita, peça ao Codex para listar a primeira página da carteira de teste.
- `create_transaction`: altera o banco. Confirme os dados antes de executar. Não é idempotente: antes de repetir uma execução cujo resultado ficou incerto, confira se já houve lançamento.

A aprovação é configurada no Codex; o servidor restringe token e carteiras, mas não tem como verificar aprovações humanas do cliente. O token vai apenas no cabeçalho HTTP `Authorization`; não faz parte dos argumentos das ferramentas.

## Fly.io (não publicado)

O patch preserva a remoção do buildpack GCR feita no `main` e configura Go 1.25 no builder Paketo. Você pode verificar a compilação do deploy sem publicar com `fly deploy --build-only -a sys-my-fin`.

Só aponte o Codex para `https://sys-my-fin.fly.dev/mcp` depois de um deploy autorizado, com `MCP_ENABLED=true`, `MCP_AUTH_TOKEN` (credencial exclusiva de produção, armazenada como segredo no Fly) e `MCP_WALLET_IDS` limitado às carteiras desejadas. Use apenas HTTPS fora do teste local. A integração é pessoal: não compartilhe o token nem o use como autorização multiusuário. Antes de usar com dados reais, revise também a autenticação da API REST existente, que usa uma chave JWT definida no código; o patch não migra esse contrato preexistente.
