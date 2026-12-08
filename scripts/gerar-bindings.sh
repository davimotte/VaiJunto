#!/bin/sh
# Gera internal/ledger/contrato/consorcio.go a partir do contrato Consorcio
# (regra 12 do CLAUDE.md: os bindings nunca sao editados a mao).
#
# Pre-requisitos: forge (Foundry) e abigen (cmd do go-ethereum, mesma versao
# do go.mod). Instale o abigen com:
#   go install github.com/ethereum/go-ethereum/cmd/abigen@<versao-do-go.mod>
set -eu

RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
CONTRATOS="$RAIZ/contratos"
SAIDA="$RAIZ/internal/ledger/contrato/consorcio.go"
ARTEFATO="$CONTRATOS/out/Consorcio.sol/Consorcio.json"

command -v forge >/dev/null 2>&1 || { echo "forge nao encontrado (instale o Foundry)" >&2; exit 1; }
command -v abigen >/dev/null 2>&1 || { echo "abigen nao encontrado (go install github.com/ethereum/go-ethereum/cmd/abigen@<versao-do-go.mod>)" >&2; exit 1; }

echo "== forge build =="
(cd "$CONTRATOS" && forge build)

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

python3 - "$ARTEFATO" "$TMP/consorcio.abi" "$TMP/consorcio.bin" <<'PY'
import json, sys
artefato, abi_out, bin_out = sys.argv[1:4]
d = json.load(open(artefato))
json.dump(d["abi"], open(abi_out, "w"))
open(bin_out, "w").write(d["bytecode"]["object"][2:])
PY

echo "== abigen =="
abigen --abi "$TMP/consorcio.abi" --bin "$TMP/consorcio.bin" --pkg contrato --type Consorcio --out "$SAIDA"

echo "Bindings gerados em $SAIDA"
