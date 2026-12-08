#!/usr/bin/env bash
# Derruba o validador <nome> (TN-2), para testar quedas e o religamento
# (PROJETO_P3.md, secao 9.2).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
  echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
fi

docker compose -f docker-compose.ledger.yml stop "besu-$1"
