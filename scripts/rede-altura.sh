#!/usr/bin/env bash
# Mostra a altura e o hash do ultimo bloco de cada um dos 4 nos (TN-1,
# PROJETO_P3.md secao 12.4). Usa as portas publicadas no host pelo
# docker-compose.ledger.yml.
set -euo pipefail

declare -A PORTAS=(
  [vaijunto]=18545
  [rotacapixaba]=18546
  [rotafluminense]=18547
  [consorcio]=18548
)

for nome in vaijunto rotacapixaba rotafluminense consorcio; do
  porta="${PORTAS[$nome]}"
  resposta="$(curl -s -m 2 -X POST \
    --data '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["latest",false],"id":1}' \
    "http://localhost:$porta" 2>/dev/null || true)"
  if [ -z "$resposta" ]; then
    echo "$nome (porta $porta): sem resposta"
    continue
  fi
  altura_hex="$(echo "$resposta" | grep -o '"number":"0x[0-9a-f]*"' | grep -o '0x[0-9a-f]*')"
  hash="$(echo "$resposta" | grep -o '"hash":"0x[0-9a-f]*"' | head -1 | grep -o '0x[0-9a-f]*')"
  if [ -z "$altura_hex" ]; then
    echo "$nome (porta $porta): nao foi possivel ler a altura"
    continue
  fi
  altura_dec=$((altura_hex))
  echo "$nome (porta $porta): altura=$altura_dec hash=$hash"
done
