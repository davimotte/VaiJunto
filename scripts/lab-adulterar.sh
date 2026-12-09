#!/usr/bin/env bash
# Encena, nesta maquina do laboratorio, que o validador <nome> adulterou o
# proprio historico (D56, PROJETO_P3.md secao 9.3) — equivalente a
# scripts/adulterar.sh para o laboratorio de 4 maquinas: para o no, exporta a
# cadeia, altera uma transacao num bloco antigo, recria o diretorio de dados
# e importa o arquivo adulterado. Depois religa o no e ele fica isolado: a
# rede segue com os outros 3 (verifique com scripts/lab-altura.sh).
set -euo pipefail
cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
  echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
fi
nome="$1"
imagem="hyperledger/besu:26.11.3"
dados="estado/besu-$nome"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "== parando besu-$nome =="
scripts/lab-derrubar.sh "$nome"

echo "== exportando a cadeia de besu-$nome =="
docker run --rm -u "$(id -u):$(id -g)" \
  -v "$(pwd)/$dados:/dados" \
  -v "$tmp:/exportado" \
  -v "$(pwd)/rede/genesis.json:/config/genesis.json:ro" \
  "$imagem" \
  --data-path=/dados --genesis-file=/config/genesis.json blocks export --to=/exportado/cadeia.rlp

echo "== adulterando um byte no meio da cadeia exportada =="
python3 - "$tmp/cadeia.rlp" <<'PY'
import sys
caminho = sys.argv[1]
with open(caminho, "rb") as f:
    dados = bytearray(f.read())
i = len(dados) // 2
dados[i] = (dados[i] + 1) % 256
with open(caminho, "wb") as f:
    f.write(dados)
print(f"byte {i} de {len(dados)} alterado")
PY

echo "== recriando o diretorio de dados de besu-$nome (zerado) =="
dados_antigo="$dados.original-$(date +%s)"
mv "$dados" "$dados_antigo"
mkdir -p "$dados"

echo "== importando a cadeia adulterada =="
docker run --rm -u "$(id -u):$(id -g)" \
  -v "$(pwd)/$dados:/dados" \
  -v "$tmp:/importar:ro" \
  -v "$(pwd)/rede/genesis.json:/config/genesis.json:ro" \
  "$imagem" \
  --data-path=/dados --genesis-file=/config/genesis.json blocks import --from=/importar/cadeia.rlp \
  || echo "(a importacao falhou ou recusou blocos: ver secao 9.3 do PROJETO_P3.md)"

echo "== religando besu-$nome com a historia adulterada =="
scripts/lab-religar.sh "$nome"

echo "== pronto. O diretorio original ficou em $dados_antigo. =="
echo "== Confira com scripts/lab-altura.sh: $nome deve divergir dos outros 3. =="
