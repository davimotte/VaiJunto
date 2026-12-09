#!/usr/bin/env bash
# Mostra a altura e o hash do ultimo bloco de cada um dos 4 nos do
# laboratorio (TN-1, PROJETO_P3.md secao 12.4), lendo os IPs reais de
# rede/lab.env — equivalente a scripts/rede-altura.sh (que usa as portas
# publicadas pelo docker-compose.yml) para o laboratorio de 4 maquinas.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ ! -f rede/lab.env ]; then
  echo "rede/lab.env não existe; copie o modelo e preencha os 4 IPs." >&2
  exit 1
fi
set -a
# shellcheck disable=SC1091
source rede/lab.env
set +a

declare -A IPS=(
  [vaijunto]="$IP_VAIJUNTO"
  [rotacapixaba]="$IP_ROTACAPIXABA"
  [rotafluminense]="$IP_ROTAFLUMINENSE"
  [consorcio]="$IP_CONSORCIO"
)

for nome in vaijunto rotacapixaba rotafluminense consorcio; do
  ip="${IPS[$nome]}"
  resposta="$(curl -s -m 2 -X POST \
    --data '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["latest",false],"id":1}' \
    "http://$ip:8545" 2>/dev/null || true)"
  if [ -z "$resposta" ]; then
    echo "$nome ($ip:8545): sem resposta"
    continue
  fi
  altura_hex="$(echo "$resposta" | grep -o '"number":"0x[0-9a-f]*"' | grep -o '0x[0-9a-f]*')"
  hash="$(echo "$resposta" | grep -o '"hash":"0x[0-9a-f]*"' | head -1 | grep -o '0x[0-9a-f]*')"
  if [ -z "$altura_hex" ]; then
    echo "$nome ($ip:8545): nao foi possivel ler a altura"
    continue
  fi
  altura_dec=$((altura_hex))
  echo "$nome ($ip:8545): altura=$altura_dec hash=$hash"
done
