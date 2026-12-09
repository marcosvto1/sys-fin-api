#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 2 ]]; then
  echo "Uso: ./docs/prompt/gerar-prompt.sh <arquivo_alvo> <descricao_atividade> [arquivo_saida]"
  exit 1
fi

arquivo_alvo="$1"
atividade="$2"
saida="${3:-/home/marcos/work/myProjects/sys-fin-api/docs/prompt/out/prompt-gerado.md}"
template="/home/marcos/work/myProjects/sys-fin-api/docs/prompt/template-atividade.md"

mkdir -p "$(dirname "$saida")"

conteudo="$(cat "$template")"
conteudo="${conteudo//\{\{ARQUIVO_ALVO\}\}/$arquivo_alvo}"
conteudo="${conteudo//\{\{ATIVIDADE\}\}/$atividade}"
printf '%s\n' "$conteudo" > "$saida"

echo "Prompt gerado em: $saida"
