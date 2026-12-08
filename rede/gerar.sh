#!/usr/bin/env bash
# D43/D44 (PROJETO_P3.md, secao 13.1): gera a genesis QBFT e as chaves dos 4
# validadores com a propria imagem do Besu, sem instalar nada na maquina.
#
# Gera uma vez e versiona o resultado (genesis.json, rede/nos/<nome>/{key,
# key.pub,endereco,static-nodes.json}): e a mesma rede em toda demonstracao.
# Para recriar do zero, apague rede/genesis.json e rede/nos/ antes de rodar de
# novo.
set -euo pipefail
cd "$(dirname "$0")/.."

IMAGEM="hyperledger/besu:26.11.3"
DESTINO="rede"
# Ordem fixa: o node 0..3 gerado pelo Besu, ordenado pelo endereco (unico
# criterio estavel), vira estas 4 identidades, nesta ordem.
NOMES=(vaijunto rotacapixaba rotafluminense consorcio)

if [ -f "$DESTINO/genesis.json" ]; then
  echo "rede/genesis.json ja existe; nada a gerar." >&2
  echo "Para recriar, apague rede/genesis.json e rede/nos/ e rode de novo." >&2
  exit 0
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

docker run --rm -u "$(id -u):$(id -g)" \
  -v "$(pwd)/$DESTINO/qbftConfigFile.json:/config/qbftConfigFile.json:ro" \
  -v "$tmp:/saida" \
  "$IMAGEM" \
  operator generate-blockchain-config \
    --config-file=/config/qbftConfigFile.json \
    --to=/saida \
    --private-key-file-name=key

cp "$tmp/genesis.json" "$DESTINO/genesis.json"

mkdir -p "$DESTINO/nos"
enderecos=()
for dir in "$tmp"/keys/*/; do
  enderecos+=("$(basename "$dir")")
done
# Ordena os enderecos (0x...) para que a atribuicao aos nomes seja
# deterministica a partir da saida do Besu, que nao vem em ordem fixa.
mapfile -t enderecos < <(printf '%s\n' "${enderecos[@]}" | sort)

for i in "${!NOMES[@]}"; do
  nome="${NOMES[$i]}"
  endereco="${enderecos[$i]}"
  no_dir="$DESTINO/nos/$nome"
  mkdir -p "$no_dir"
  cp "$tmp/keys/$endereco/key" "$no_dir/key"
  cp "$tmp/keys/$endereco/key.pub" "$no_dir/key.pub"
  printf '%s\n' "$endereco" > "$no_dir/endereco"
done

# static-nodes.json de cada no lista os outros 3 pelo hostname do servico no
# compose (besu-<nome>) e pela chave publica (sem o "0x"), que e o enode id.
for nome in "${NOMES[@]}"; do
  {
    echo "["
    primeiro=true
    for outro in "${NOMES[@]}"; do
      if [ "$outro" = "$nome" ]; then
        continue
      fi
      chave_pub="$(cat "$DESTINO/nos/$outro/key.pub")"
      chave_pub="${chave_pub#0x}"
      if [ "$primeiro" = true ]; then
        primeiro=false
      else
        echo ","
      fi
      printf '  "enode://%s@besu-%s:30303"' "$chave_pub" "$outro"
    done
    echo ""
    echo "]"
  } > "$DESTINO/nos/$nome/static-nodes.json"
done

echo "Gerados: $DESTINO/genesis.json e $DESTINO/nos/{${NOMES[*]}}/{key,key.pub,endereco,static-nodes.json}"
