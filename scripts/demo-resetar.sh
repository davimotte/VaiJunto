#!/usr/bin/env bash
# Restaura o estado de demonstracao para o mesmo ponto de partida antes de
# cada ensaio: derruba o que estiver no ar, apaga o chain data do Besu, o WAL
# das empresas e as carteiras geradas, e desfaz a mutacao da semente (secao
# 0.4 dos ROTEIRO_DEMONSTRACAO_1PC.md / ROTEIRO_DEMONSTRACAO_4PC.md) com
# "git checkout". Uso:
#
#   scripts/demo-resetar.sh local
#   scripts/demo-resetar.sh lab <vaijunto|rotacapixaba|rotafluminense|consorcio>
#
# No modo "lab", roda localmente em cada uma das 4 maquinas (nao ha estado
# compartilhado entre elas — secao 13.5 do PROJETO_P3.md).
set -euo pipefail
cd "$(dirname "$0")/.."

uso() {
  echo "uso: $0 local" >&2
  echo "     $0 lab <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
  exit 1
}

if [ $# -lt 1 ]; then
  uso
fi
MODO="$1"

limpar_besu() {
  local nome="$1"
  rm -rf "estado/besu-$nome" estado/besu-"$nome".original-*
  mkdir -p "estado/besu-$nome"
}

# Os conteineres (Besu, servidor, clientes) escrevem como root dentro dos
# volumes montados; o host, sem ser root, nao consegue apagar o que eles
# criaram ali (p.ex. .carteiras/carteiras). Apaga por dentro de um
# conteiner descartavel, que e root dentro de si mesmo.
apagar_como_root() {
  local caminho_host="$1"
  [ -e "$caminho_host" ] || return 0
  docker run --rm -v "$(pwd)/$caminho_host:/alvo" alpine \
    sh -c 'rm -rf /alvo/*' >/dev/null
}

case "$MODO" in
local)
  [ $# -eq 1 ] || uso

  echo "== derrubando o ambiente de 1 PC =="
  docker compose -f docker-compose.yml down 2>/dev/null || true

  echo "== apagando o WAL das 3 empresas =="
  rm -f estado/*/*.wal

  echo "== apagando o chain data dos 4 nos (e backups de adulteracao) =="
  for nome in vaijunto rotacapixaba rotafluminense consorcio; do
    limpar_besu "$nome"
  done
  mkdir -p estado/vaijunto estado/rotacapixaba estado/rotafluminense

  echo "== apagando as carteiras geradas =="
  apagar_como_root .carteiras

  echo "== desfazendo a mutacao da semente (secao 0.4 do roteiro) =="
  git checkout -- \
    dados/vaijunto/caronas.json dados/vaijunto/usuarios.json \
    dados/rotacapixaba/caronas.json dados/rotacapixaba/usuarios.json \
    dados/rotafluminense/caronas.json dados/rotafluminense/usuarios.json

  echo "== pronto: suba de novo com 'docker compose up --build -d' =="
  ;;
lab)
  [ $# -eq 2 ] || uso
  nome="$2"
  case "$nome" in
  vaijunto | rotacapixaba | rotafluminense | consorcio) ;;
  *) uso ;;
  esac

  echo "== derrubando os conteineres desta maquina ($nome) =="
  docker stop "besu-$nome" 2>/dev/null || true
  if [ "$nome" != "consorcio" ]; then
    docker stop "$nome" 2>/dev/null || true
  fi

  echo "== apagando o chain data do no (e backups de adulteracao) =="
  limpar_besu "$nome"

  if [ "$nome" != "consorcio" ]; then
    echo "== apagando o WAL da empresa =="
    rm -f "estado/$nome/$nome.wal"
    mkdir -p "estado/$nome"

    echo "== desfazendo a mutacao da semente (secao 0.4 do roteiro) =="
    git checkout -- "dados/$nome/caronas.json" "dados/$nome/usuarios.json"
  fi

  echo "== apagando as carteiras geradas nesta maquina =="
  apagar_como_root .carteiras

  echo "== pronto: suba de novo com 'scripts/lab-subir.sh $nome' =="
  ;;
*)
  uso
  ;;
esac
