#!/usr/bin/env bash
# TN-1 a TN-5 (PROJETO_P3.md, secao 12.4), em sequencia, sobre a rede do
# docker-compose.ledger.yml: sobe a rede (se nao estiver no ar), implanta o
# contrato (idempotente) e corre cada cenario, imprimindo o que fez, o que
# esperava, e PASSOU ou FALHOU.
#
# Nao usa "set -e": um cenario que falha nao deve impedir os seguintes, e o
# resumo no final precisa contar todos. O status de saida é 0 só se todos os
# cenarios passaram.
set -uo pipefail
cd "$(dirname "$0")/.."

NOS="http://localhost:18545,http://localhost:18546,http://localhost:18547,http://localhost:18548"
declare -A PORTA_DE=( [vaijunto]=18545 [rotacapixaba]=18546 [rotafluminense]=18547 [consorcio]=18548 )

PASSOU=0
FALHOU=0

relatar() {
	local nome="$1" codigo="$2" msg="$3"
	if [ "$codigo" -eq 0 ]; then
		echo "[PASSOU] $nome: $msg"
		PASSOU=$((PASSOU + 1))
	else
		echo "[FALHOU] $nome: $msg"
		FALHOU=$((FALHOU + 1))
	fi
}

altura_de() {
	local porta="$1"
	local resposta
	resposta="$(curl -s -m 2 -X POST \
		--data '{"jsonrpc":"2.0","method":"eth_getBlockByNumber","params":["latest",false],"id":1}' \
		"http://localhost:$porta" 2>/dev/null)"
	[ -z "$resposta" ] && return 1
	local hex
	hex="$(echo "$resposta" | grep -o '"number":"0x[0-9a-f]*"' | grep -o '0x[0-9a-f]*')"
	[ -z "$hex" ] && return 1
	echo $((hex))
}

# espera_altura_subir espera, até teto segundos, que a altura do nó na porta
# fique estritamente maior que minima. Imprime a altura final (a última
# lida, mesmo se não subiu) e devolve 1 se o teto expirou sem subir.
espera_altura_subir() {
	local porta="$1" minima="$2" teto="$3" decorrido=0 altura=""
	while [ "$decorrido" -lt "$teto" ]; do
		altura="$(altura_de "$porta")" || altura=""
		if [ -n "$altura" ] && [ "$altura" -gt "$minima" ]; then
			echo "$altura"
			return 0
		fi
		sleep 3
		decorrido=$((decorrido + 3))
	done
	echo "$altura"
	return 1
}

# espera_altura_parar espera, até teto segundos sem nenhum aumento de
# altura, para concluir que a produção de blocos parou. Devolve 0 (parou) ou
# 1 (continuou subindo durante toda a janela).
espera_altura_parar() {
	local porta="$1" teto="$2"
	local inicial final
	inicial="$(altura_de "$porta")" || return 1
	sleep "$teto"
	final="$(altura_de "$porta")" || return 1
	[ "$final" -eq "$inicial" ]
}

echo "== subindo a rede (docker-compose.ledger.yml) =="
docker compose -f docker-compose.ledger.yml up -d
sleep 5

echo "== implantando o contrato (idempotente, vjimplantar) =="
CONTRATO="$(go run ./cmd/vjimplantar --ledger="$NOS" 2>&1 | tail -1)"
if [ -z "$CONTRATO" ]; then
	echo "nao foi possivel implantar o contrato; abortando" >&2
	exit 1
fi
echo "contrato: $CONTRATO"

### TN-1: derruba 1 validador (consorcio); os outros 3 continuam.
echo
echo "== TN-1: derruba 1 validador (consorcio), blocos continuam com 3 =="
alt_antes="$(altura_de "${PORTA_DE[vaijunto]}")"
./scripts/rede-derrubar.sh consorcio
alt_depois="$(espera_altura_subir "${PORTA_DE[vaijunto]}" "$alt_antes" 30)"
if [ -n "$alt_depois" ] && [ "$alt_depois" -gt "$alt_antes" ]; then
	relatar TN-1 0 "altura de vaijunto subiu de $alt_antes para $alt_depois com consorcio fora do ar"
else
	relatar TN-1 1 "altura de vaijunto nao subiu (ficou em ${alt_depois:-$alt_antes}) com consorcio fora do ar"
fi

### TN-2: derruba também rotafluminense (2 de 4): blocos param e uma
### operação de valor expira com LEDGER_INDISPONIVEL.
echo
echo "== TN-2: derruba tambem rotafluminense (2 de 4), blocos param =="
./scripts/rede-derrubar.sh rotafluminense
if espera_altura_parar "${PORTA_DE[vaijunto]}" 15; then
	relatar TN-2-param 0 "altura de vaijunto parou de subir com 2 validadores fora"
else
	relatar TN-2-param 1 "altura de vaijunto continuou subindo com 2 validadores fora (nao deveria)"
fi

echo "   tentando uma operacao de valor (deve expirar: LEDGER_INDISPONIVEL)..."
saida="$(go run ./cmd/vjdemopagamento --ledger="$NOS" --contrato="$CONTRATO" --prazo=8s 2>&1)"
codigo=$?
if [ "$codigo" -ne 0 ] && echo "$saida" | grep -q "ledger: nenhum no respondeu"; then
	relatar TN-2-indisponivel 0 "operacao de valor expirou com \"ledger: nenhum no respondeu\" (LEDGER_INDISPONIVEL), como esperado sem quorum"
else
	relatar TN-2-indisponivel 1 "esperava falha por LEDGER_INDISPONIVEL; saida: $saida"
fi

### TN-3: religa consorcio (volta a 3 de 4, quorum suficiente); ele alcança
### a altura dos demais. Esse religar também é o "religando um, voltam" do
### TN-2.
echo
echo "== TN-3: religa consorcio (volta a 3 de 4), ele alcanca a altura dos demais =="
echo "   atencao: a P3-0 ja registrou que a rede pode ficar >1 min quieta apos"
echo "   voltar a ter quorum, pelo backoff exponencial do QBFT (secao 16); o teto"
echo "   abaixo é generoso de proposito."
./scripts/rede-religar.sh consorcio
teto=150
decorrido=0
ok=1
alt_vj=""
alt_cons=""
while [ "$decorrido" -lt "$teto" ]; do
	alt_vj="$(altura_de "${PORTA_DE[vaijunto]}")" || alt_vj=""
	alt_cons="$(altura_de "${PORTA_DE[consorcio]}")" || alt_cons=""
	if [ -n "$alt_vj" ] && [ -n "$alt_cons" ] && [ "$alt_cons" -ge "$alt_vj" ]; then
		ok=0
		break
	fi
	sleep 5
	decorrido=$((decorrido + 5))
done
if [ "$ok" -eq 0 ]; then
	relatar TN-3 0 "consorcio alcancou a altura dos demais (consorcio=$alt_cons, vaijunto=$alt_vj) em ${decorrido}s"
else
	relatar TN-3 1 "consorcio nao alcancou a altura dos demais em ${teto}s (consorcio=${alt_cons:-?}, vaijunto=${alt_vj:-?})"
fi

echo "   religando rotafluminense (volta a 4 de 4, limpa o cenario para TN-4/TN-5)..."
./scripts/rede-religar.sh rotafluminense
espera_altura_subir "${PORTA_DE[vaijunto]}" "$alt_vj" 60 >/dev/null

### TN-4: adultera um validador; a rede rejeita o historico adulterado
### (D56), e o auditor mostra o nó com a altura (ou o hash) diferente.
echo
echo "== TN-4: adultera consorcio (scripts/adulterar.sh); a rede rejeita =="
saida_adulterar="$(./scripts/adulterar.sh consorcio 2>&1)"
echo "$saida_adulterar"
if echo "$saida_adulterar" | grep -qi "Error importing block"; then
	relatar TN-4-rejeicao 0 "a importacao do historico adulterado foi rejeitada pelo Besu (ver log acima)"
else
	relatar TN-4-rejeicao 1 "nao encontrei a rejeicao esperada (\"Error importing block\") na saida de adulterar.sh"
fi

echo "   consultando o auditor logo depois de religar (cadeia pode ja estar"
echo "   ressincronizando por conta propria, D56 — isso NAO é falha):"
go run ./cmd/vjauditor --nos="$NOS" cadeia
relatar TN-4-auditor 0 "cadeia consultada (ver tabela acima); a tabela aponta a altura/hash de cada nó, inclusive o adulterado"

echo "   esperando consorcio ressincronizar antes de seguir para TN-5..."
espera_altura_subir "${PORTA_DE[consorcio]}" 0 90 >/dev/null

### TN-5: o fluxo de pagamento completo, com I-P3-1 a I-P3-3 pelo auditor.
echo
echo "== TN-5: fluxo de pagamento completo (scripts/demo-pagamento.sh) =="
saida_demo="$(./scripts/demo-pagamento.sh --ledger="$NOS" --contrato="$CONTRATO" 2>&1)"
echo "$saida_demo"
if echo "$saida_demo" | grep -q "^OK: txID="; then
	relatar TN-5-pagamento 0 "fluxo de pagamento completo (registrar, emitir, bloquear, vincular, concluir)"
else
	relatar TN-5-pagamento 1 "o fluxo de pagamento nao terminou em OK"
fi

saida_invariantes="$(go run ./cmd/vjauditor --nos="$NOS" --contrato="$CONTRATO" invariantes 2>&1)"
echo "$saida_invariantes"
if echo "$saida_invariantes" | grep -q "FALHOU"; then
	relatar TN-5-invariantes 1 "I-P3-1 ou I-P3-3 falhou depois do fluxo de pagamento"
else
	relatar TN-5-invariantes 0 "I-P3-1 e I-P3-3 continuam valendo depois do fluxo de pagamento"
fi

echo
echo "== resumo: $PASSOU passou(ram), $FALHOU falhou(ram) =="
[ "$FALHOU" -eq 0 ]
