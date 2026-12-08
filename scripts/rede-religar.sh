#!/usr/bin/env bash
# Religa o validador <nome> apos uma queda (scripts/rede-derrubar.sh). Ele
# sincroniza os blocos que perdeu e volta a votar (PROJETO_P3.md, secao 9.2).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
  echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
fi

docker compose -f docker-compose.ledger.yml start "besu-$1"
