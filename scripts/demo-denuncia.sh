#!/usr/bin/env bash
# Semeia uma denuncia (DENUNCIAR, secao 11.2 do PROJETO_P3.md) na preparacao
# de um roteiro de demonstracao, sem passar pelo CLI interativo (a operacao
# nao tem item de menu — corte documentado na secao 14 do PROJETO_P3.md). So
# repassa para o programa Go em cmd/vjdemodenuncia; "$@" deixa passar
# --empresa, --usuario, --senha, --carteira, --senha-carteira, --reserva,
# --alvo e --motivo.
set -euo pipefail
cd "$(dirname "$0")/.."

exec go run ./cmd/vjdemodenuncia "$@"
