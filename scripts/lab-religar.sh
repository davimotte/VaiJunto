#!/usr/bin/env bash
# Religa, nesta maquina do laboratorio, o no Besu <nome> depois de
# scripts/lab-derrubar.sh ou scripts/lab-adulterar.sh (PROJETO_P3.md secao
# 9.2) — equivalente a scripts/rede-religar.sh para o laboratorio de 4
# maquinas. Repete, isolado, o mesmo "docker run -d" que a funcao subir_besu
# de scripts/lab-subir.sh usa, sem subir de novo o servidor da empresa (que
# continua no ar).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
  echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
fi
nome="$1"
case "$nome" in
vaijunto | rotacapixaba | rotafluminense | consorcio) ;;
*)
  echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
  ;;
esac

if [ ! -f rede/lab.env ]; then
  echo "rede/lab.env não existe; copie o modelo e preencha os 4 IPs." >&2
  exit 1
fi
set -a
# shellcheck disable=SC1091
source rede/lab.env
set +a

IMAGEM_BESU="hyperledger/besu:26.11.3"
ADD_HOSTS=(
  --add-host "besu-vaijunto:$IP_VAIJUNTO"
  --add-host "besu-rotacapixaba:$IP_ROTACAPIXABA"
  --add-host "besu-rotafluminense:$IP_ROTAFLUMINENSE"
  --add-host "besu-consorcio:$IP_CONSORCIO"
)

mkdir -p "estado/besu-$nome"
docker run -d --rm --name "besu-$nome" -u "$(id -u):$(id -g)" \
  -p 30303:30303/tcp -p 30303:30303/udp -p 8545:8545 \
  "${ADD_HOSTS[@]}" \
  -v "$(pwd)/rede/genesis.json:/config/genesis.json:ro" \
  -v "$(pwd)/rede/nos/$nome/key:/config/key:ro" \
  -v "$(pwd)/estado/besu-$nome:/dados" \
  -v "$(pwd)/rede/nos/$nome/static-nodes.json:/dados/static-nodes.json:ro" \
  "$IMAGEM_BESU" \
  --genesis-file=/config/genesis.json --data-path=/dados --node-private-key-file=/config/key \
  --min-gas-price=0 --p2p-host=0.0.0.0 --p2p-port=30303 \
  --Xdns-enabled=true --Xdns-update-enabled=true \
  --rpc-http-enabled=true --rpc-http-host=0.0.0.0 --rpc-http-port=8545 \
  --rpc-http-api=ETH,NET,QBFT,ADMIN,WEB3,TXPOOL --rpc-http-cors-origins=* --host-allowlist=* --logging=INFO

echo "besu-$nome religado; confira com scripts/lab-altura.sh."
