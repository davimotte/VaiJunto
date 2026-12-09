#!/usr/bin/env bash
# Mostra a altura e o hash do ultimo bloco de cada um dos 4 nos (TN-1,
# PROJETO_P3.md secao 12.4). Sem argumento, usa as portas publicadas no
# host pelo docker-compose.yml (modo desenvolvimento). Com --lab, le os 4
# IPs reais de rede/lab.env e consulta a porta 8545 de cada maquina
# (secao 13.5, laboratorio).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ "${1:-}" = "--lab" ]; then
  if [ ! -f rede/lab.env ]; then
    echo "rede/lab.env nao existe; preencha os 4 IPs antes de usar --lab." >&2
    exit 1
  fi
  set -a
  # shellcheck disable=SC1091
  source rede/lab.env
  set +a
  declare -A ENDERECOS=(
    [vaijunto]="$IP_VAIJUNTO:8545"
    [rotacapixaba]="$IP_ROTACAPIXABA:8545"
    [rotafluminense]="$IP_ROTAFLUMINENSE:8545"
    [consorcio]="$IP_CONSORCIO:8545"
  )
else
  declare -A ENDERECOS=(
    [vaijunto]="localhost:18545"
    [rotacapixaba]="localhost:18546"
    [rotafluminense]="localhost:18547"
    [consorcio]="localhost:18548"
  )
fi

for nome in vaijunto rotacapixaba rotafluminense consorcio; do
  endereco="${ENDERECOS[$nome]}"
  resposta="$(curl -s -m 2 -X POST \
    --data '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["latest",false],"id":1}' \
    "http://$endereco" 2>/dev/null || true)"
  if [ -z "$resposta" ]; then
    echo "$nome ($endereco): sem resposta"
    continue
  fi
  altura_hex="$(echo "$resposta" | grep -o '"number":"0x[0-9a-f]*"' | grep -o '0x[0-9a-f]*')"
  hash="$(echo "$resposta" | grep -o '"hash":"0x[0-9a-f]*"' | head -1 | grep -o '0x[0-9a-f]*')"
  if [ -z "$altura_hex" ]; then
    echo "$nome ($endereco): nao foi possivel ler a altura"
    continue
  fi
  altura_dec=$((altura_hex))
  echo "$nome ($endereco): altura=$altura_dec hash=$hash"
done
