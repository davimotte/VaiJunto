#!/usr/bin/env bash
# TN-5 (PROJETO_P3.md, secao 12.4): o fluxo de pagamento da secao 6.7 contra
# os nos reais do ledger, sem depender do CLI interativo. So repassa para o
# programa Go em cmd/vjdemopagamento; "$@" deixa passar --ledger, --contrato
# etc.
set -euo pipefail
cd "$(dirname "$0")/.."

exec go run ./cmd/vjdemopagamento "$@"
