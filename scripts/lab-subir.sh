#!/usr/bin/env bash
# Sobe, numa máquina do laboratório, tudo o que ela precisa: o nó Besu dela
# (D43, D44) e, nas três de empresa, o contrato (idempotente) e o servidor
# com --ledger (seção 13.5 do PROJETO_P3.md). Uso:
#
#   scripts/lab-subir.sh <vaijunto|rotacapixaba|rotafluminense|consorcio>
#
# Lê os 4 IPs de rede/lab.env (preencha-o antes). As imagens
# "vaijunto-servidor" e "vaijunto-cliente" precisam já estar montadas nesta
# máquina (seção 0.3 do ROTEIRO_DEMONSTRACAO.md):
#   docker build -f Dockerfile.servidor -t vaijunto-servidor .
#   docker build -f Dockerfile.cliente  -t vaijunto-cliente  .
#
# O nó Besu fica no fundo (docker run -d); nas empresas, o comando final
# (vjimplantar, depois o servidor) roda em primeiro plano, com "exec", para
# que o terminal mostre o 2PC e o 2PC-com-ledger ao vivo, como no P2. Na
# máquina do consórcio o próprio Besu roda em primeiro plano, porque não há
# mais nada a esperar nela.
#
# O static-nodes.json de cada nó (rede/gerar.sh) lista os outros 3 pelo nome
# besu-<empresa>, porque é assim que eles se encontram dentro do
# docker-compose.yml de desenvolvimento. No laboratório, --add-host faz cada
# contêiner resolver esses nomes para os IPs reais das 4 máquinas — o
# --Xdns-enabled já ligado nessas flags (D43) é o que faz o Besu reconsultar
# essa resolução.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ $# -ne 1 ]; then
	echo "uso: $0 <vaijunto|rotacapixaba|rotafluminense|consorcio>" >&2
	exit 1
fi
MAQUINA="$1"
case "$MAQUINA" in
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

# CONTRATO é fixo porque é determinístico (nonce 0 do implantador — seção
# 13.2 do PROJETO_P3.md), o mesmo endereço fixado no docker-compose.yml.
CONTRATO="0xee79fDA6Ce0a258E5EB3fc163F5Da40a0244dF8f"
IMAGEM_BESU="hyperledger/besu:26.11.3"

ADD_HOSTS=(
	--add-host "besu-vaijunto:$IP_VAIJUNTO"
	--add-host "besu-rotacapixaba:$IP_ROTACAPIXABA"
	--add-host "besu-rotafluminense:$IP_ROTAFLUMINENSE"
	--add-host "besu-consorcio:$IP_CONSORCIO"
)

subir_besu() {
	local nome="$1" modo="$2" # modo: -d ou (vazio) para primeiro plano
	mkdir -p "estado/besu-$nome"
	# shellcheck disable=SC2206
	local flags=($modo --rm --name "besu-$nome" -u "$(id -u):$(id -g)" \
		-p 30303:30303/tcp -p 30303:30303/udp -p 8545:8545 \
		"${ADD_HOSTS[@]}" \
		-v "$(pwd)/rede/genesis.json:/config/genesis.json:ro" \
		-v "$(pwd)/rede/nos/$nome/key:/config/key:ro" \
		-v "$(pwd)/estado/besu-$nome:/dados" \
		-v "$(pwd)/rede/nos/$nome/static-nodes.json:/dados/static-nodes.json:ro")
	if [ "$modo" = "-d" ]; then
		docker run "${flags[@]}" "$IMAGEM_BESU" \
			--genesis-file=/config/genesis.json --data-path=/dados --node-private-key-file=/config/key \
			--min-gas-price=0 --p2p-host=0.0.0.0 --p2p-port=30303 \
			--Xdns-enabled=true --Xdns-update-enabled=true \
			--rpc-http-enabled=true --rpc-http-host=0.0.0.0 --rpc-http-port=8545 \
			--rpc-http-api=ETH,NET,QBFT,ADMIN,WEB3,TXPOOL --rpc-http-cors-origins=* --host-allowlist=* --logging=INFO
	else
		exec docker run "${flags[@]}" "$IMAGEM_BESU" \
			--genesis-file=/config/genesis.json --data-path=/dados --node-private-key-file=/config/key \
			--min-gas-price=0 --p2p-host=0.0.0.0 --p2p-port=30303 \
			--Xdns-enabled=true --Xdns-update-enabled=true \
			--rpc-http-enabled=true --rpc-http-host=0.0.0.0 --rpc-http-port=8545 \
			--rpc-http-api=ETH,NET,QBFT,ADMIN,WEB3,TXPOOL --rpc-http-cors-origins=* --host-allowlist=* --logging=INFO
	fi
}

if [ "$MAQUINA" = "consorcio" ]; then
	echo "== consórcio: só o Besu (e, sob demanda, o vjauditor) =="
	subir_besu consorcio "" # primeiro plano: é só isto nesta máquina
fi

echo "== $MAQUINA: subindo o nó Besu em segundo plano =="
subir_besu "$MAQUINA" -d

echo "== $MAQUINA: esperando a porta 8545 responder (até 60s) =="
decorrido=0
until bash -c 'exec 3<>/dev/tcp/127.0.0.1/8545' 2>/dev/null; do
	decorrido=$((decorrido + 2))
	if [ "$decorrido" -ge 60 ]; then
		echo "Besu não abriu a porta 8545 em 60s; aborte e confira 'docker logs besu-$MAQUINA'." >&2
		exit 1
	fi
	sleep 2
done

echo "== $MAQUINA: implantando o contrato (idempotente) =="
NOS_IP="http://$IP_VAIJUNTO:8545,http://$IP_ROTACAPIXABA:8545,http://$IP_ROTAFLUMINENSE:8545,http://$IP_CONSORCIO:8545"
docker run --rm -v "$(pwd)/rede/contas:/contas:ro" vaijunto-cliente /bin/vjimplantar \
	--ledger="$NOS_IP" --contas=/contas

case "$MAQUINA" in
vaijunto)
	PARES="rotacapixaba=http://$IP_ROTACAPIXABA:8080,rotafluminense=http://$IP_ROTAFLUMINENSE:8080"
	OWN_IP="$IP_VAIJUNTO"
	;;
rotacapixaba)
	PARES="vaijunto=http://$IP_VAIJUNTO:8080,rotafluminense=http://$IP_ROTAFLUMINENSE:8080"
	OWN_IP="$IP_ROTACAPIXABA"
	;;
rotafluminense)
	PARES="vaijunto=http://$IP_VAIJUNTO:8080,rotacapixaba=http://$IP_ROTACAPIXABA:8080"
	OWN_IP="$IP_ROTAFLUMINENSE"
	;;
esac
# OWN_IP, e não "localhost": o servidor fala com o Besu desta máquina de
# dentro de outro contêiner, e "localhost" ali seria o próprio contêiner do
# servidor, não o host. O IP real da máquina alcança a porta publicada
# (-p 8545:8545) tanto de fora quanto de um contêiner vizinho no mesmo host.

echo "== $MAQUINA: subindo o servidor em primeiro plano =="
mkdir -p "estado/$MAQUINA"
exec docker run --rm --name "$MAQUINA" -p 9000:9000 -p 8080:8080 -e TZ=America/Bahia \
	-v "$(pwd)/dados/$MAQUINA:/dados:ro" -v "$(pwd)/estado/$MAQUINA:/estado" \
	-v "$(pwd)/rede/contas:/contas:ro" \
	--user "$(id -u):$(id -g)" vaijunto-servidor \
	--empresa="$MAQUINA" \
	--pares="$PARES" \
	--dados=/dados --log="/estado/$MAQUINA.wal" --auditoria \
	--ledger="http://$OWN_IP:8545,http://$IP_CONSORCIO:8545" \
	--contrato="$CONTRATO" \
	--chave-empresa="/contas/$MAQUINA/key"
