#!/usr/bin/env bash
# Derruba, nesta maquina do laboratorio, o no Besu <nome> (TN-2, PROJETO_P3.md
# secao 9.2) — equivalente a scripts/rede-derrubar.sh para o laboratorio de 4
# maquinas. O conteiner tem --rm (scripts/lab-subir.sh), entao ele some ao
# parar; religue com scripts/lab-religar.sh.
set -euo pipefail

if [ $# -ne 1 ]; then
  echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
fi

docker stop "besu-$1"
