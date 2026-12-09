# Roteiro de demonstração — VAIJUNTO, Problema 3

Documento **operacional**: encena, na ordem certa, os 11 itens do barema
(`PROJETO_P3.md`, seção 2.2), de modo que cada um apareça na tela dentro dos
**25 minutos** da apresentação. A explicação teórica fica no `PROJETO_P3.md`;
aqui só os comandos e o que deve aparecer depois de cada um.

Convenção: `$` é comando do host (fora de contêiner); `>` é a opção digitada
num menu interativo (`passageiro`/`motorista`). Saídas são resumidas — o que
importa é o trecho citado, não a linha inteira.

---

## Parte 0 — preparação (antes de contar os 25 minutos)

Comece **70 a 90 minutos antes** do horário da apresentação: o item 5 do
barema (pagamento) precisa de uma reserva de 3 empresas já **concluída** ao
vivo, e a folga mínima entre pernas (`MARGEM_BALDEACAO`, 30 min) soma mais de
uma hora para três trechos. A reserva é feita agora, com a chegada da última
perna calculada para cair pouco depois do início da apresentação — o resto da
preparação (subir a rede, implantar o contrato, registrar carteiras, emitir
créditos) é o trabalho de qualquer boot normal, feito com antecedência.

### 0.1 As quatro máquinas e a rede

| Máquina | Empresa | Nó Besu | Servidor |
|---|---|---|---|
| A | vaijunto | `besu-vaijunto:8545` | `9000`/`8080` |
| B | rotacapixaba | `besu-rotacapixaba:8545` | `9000`/`8080` |
| C | rotafluminense | `besu-rotafluminense:8545` | `9000`/`8080` |
| D | consórcio | `besu-consorcio:8545` | — (só o `vjauditor`) |

Portas entre máquinas: `30303` (tcp+udp, P2P do Besu), `8545` (JSON-RPC),
`8080` (REST entre empresas), `9000` (TCP dos clientes, só na própria
máquina). Relógios **sincronizados por NTP** — o Besu recusa um bloco de um
nó adiantado em mais de 1 s (`PROJETO_P3.md`, seção 9.4):

```bash
timedatectl status | grep -i sync   # nas 4 máquinas
```

### 0.2 Subir as quatro máquinas

```bash
# em cada máquina, uma vez: monta as imagens (seção 0.3 do ROTEIRO do P2, igual aqui)
docker build -f Dockerfile.servidor -t vaijunto-servidor .
docker build -f Dockerfile.cliente  -t vaijunto-cliente  .

$EDITOR rede/lab.env   # os 4 IPs reais, o mesmo conteúdo nas 4 máquinas

# máquina D primeiro, para o besu-consorcio estar de pé quando os outros 3 o procurarem
scripts/lab-subir.sh consorcio      # fica em primeiro plano nesta máquina
# máquinas A, B, C, cada uma no seu terminal:
scripts/lab-subir.sh vaijunto
scripts/lab-subir.sh rotacapixaba
scripts/lab-subir.sh rotafluminense
```

Cada `lab-subir.sh` sobe o nó Besu local, espera a porta 8545 responder,
implanta o contrato (idempotente — só a primeira chamada faz algo) e sobe o
servidor em primeiro plano, já com `--ledger`. Confira a altura dos 4 nós:

```bash
scripts/rede-altura.sh
```

### 0.3 Carteiras e créditos

No cliente de cada empresa (máquina A, B e C), registre a carteira dos três
motoristas da semente (D50: sem carteira, a perna dele vota NÃO) e de alguns
passageiros, e emita créditos:

```bash
docker run --rm -it -v "$(pwd)/.carteiras:/carteiras" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/motorista
# > joao (vaijunto) / rafael (rotacapixaba) / marcos (rotafluminense):
#   entrar, criar carteira, registrar
```

`rafael` (rotacapixaba) e `joao` (vaijunto) compartilham o mesmo CPF fictício
— guarde esse par para o item 7 (reputação/migração). Emita créditos para
`maria` (vaijunto) pelo CLI do passageiro (opção "comprar créditos") até
R$ 500,00 — mais que o suficiente para a reserva de R$ 430,00 da semente.

### 0.4 A reserva do item 5, com a chegada calculada para a apresentação

Calcule o horário em que a apresentação **começa** (`INICIO_DEMO`, por
exemplo `2026-12-10T09:00:00-03:00`) e gere uma carona de 3 pernas cuja
última chegada caia **5 minutos depois** desse início — tempo suficiente para
os itens 1 a 4 do barema antes de o item 5 precisar da conclusão já
acontecida:

```bash
INICIO_DEMO="2026-12-10T09:00:00-03:00"   # ajuste para o horário real
fuso() { TZ=America/Bahia date -d "$1" +"%Y-%m-%dT%H:%M:%S%:z"; }

P1=$(fuso "$INICIO_DEMO - 70 minutes");  C1=$(fuso "$INICIO_DEMO - 65 minutes")
P2=$(fuso "$INICIO_DEMO - 35 minutes");  C2=$(fuso "$INICIO_DEMO - 30 minutes")
P3=$(fuso "$INICIO_DEMO + 0 minutes");   C3=$(fuso "$INICIO_DEMO + 5 minutes")

jq --arg p "$P1" --arg c "$C1" '. + [{"id":"vaijunto:car-demo","motorista":"joao",
  "rota":["Salvador","Vitória da Conquista"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[9500]}]' \
  dados/vaijunto/caronas.json > /tmp/vj.json && mv /tmp/vj.json dados/vaijunto/caronas.json

jq --arg p "$P2" --arg c "$C2" '. + [{"id":"rotacapixaba:car-demo","motorista":"rafael",
  "rota":["Vitória da Conquista","Cachoeiro de Itapemirim"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[21500]}]' \
  dados/rotacapixaba/caronas.json > /tmp/rc.json && mv /tmp/rc.json dados/rotacapixaba/caronas.json

jq --arg p "$P3" --arg c "$C3" '. + [{"id":"rotafluminense:car-demo","motorista":"marcos",
  "rota":["Cachoeiro de Itapemirim","Petrópolis"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[12000]}]' \
  dados/rotafluminense/caronas.json > /tmp/rf.json && mv /tmp/rf.json dados/rotafluminense/caronas.json
```

Isso só funciona se os servidores ainda não leram a semente: edite os 3
arquivos **antes** de `lab-subir.sh`, ou reinicie o servidor daquela empresa
depois de editar (D37: a semente é recarregada em todo boot). Com os
servidores já no ar e a carteira de `maria` com saldo, reserve
**Salvador → Petrópolis** pelo CLI do passageiro — o mesmo preço da semente
(R$ 430,00) — e deixe a sessão aberta. Não cancele, não conclua: o
`--intervalo-conclusao` (10 s, padrão) faz isso sozinho quando `C3` passar,
dentro da apresentação (item 5).

### 0.5 O que deixar aberto na tela

- Um terminal por máquina, com o log de operações do servidor (padrão
  ligado) visível — é por ele que o 2PC e a chamada ao ledger aparecem.
- `scripts/rede-altura.sh` pronto para repetir.
- O cliente do passageiro (máquina A) autenticado como `maria`, e o do
  motorista (máquina B) autenticado como `rafael`.
- Numa aba livre, o `vjauditor` pronto, apontado para os 4 nós.

---

## Parte 1 — demonstração (25 minutos)

### Minuto 0–2 · Item 1 — Arquitetura e plataforma

Mostre o diagrama do `README.md` e aponte, ao vivo, as 4 máquinas: cada
empresa com o seu servidor e o seu nó Besu; o consórcio só com o nó e o
auditor. Nenhum banco de dados — o estado de dinheiro é só o ledger.

```bash
scripts/rede-altura.sh
```

**O que aparece:** 4 nós, mesma altura, mesmo hash do último bloco.

### Minuto 2–6 · Item 2 — Consenso e disponibilidade

```bash
scripts/rede-derrubar.sh rotacapixaba    # derruba 1 dos 4 validadores
scripts/rede-altura.sh                   # a altura continua subindo com 3
```

Peça ao passageiro (CLI, máquina A) para comprar mais créditos — uma
operação de valor que depende do ledger — e mostre que ela continua
funcionando. Em seguida:

```bash
scripts/rede-derrubar.sh consorcio       # 2 dos 4 fora: o consenso para
scripts/rede-altura.sh                   # a altura não sobe mais em nenhum nó
```

Tente comprar créditos de novo: a operação espera o prazo do ledger e volta
com `LEDGER_INDISPONIVEL`. Religue os dois:

```bash
scripts/rede-religar.sh consorcio
scripts/rede-religar.sh rotacapixaba
scripts/rede-altura.sh                   # os dois alcançam a altura dos outros
```

**O que aparece:** com 1 fora, a rede segue; com 2 fora, nada de valor é
aceito; ao religar, sincronia sem intervenção manual.

### Minuto 6–9 · Item 3 — Imutabilidade e adulteração

```bash
scripts/rede-derrubar.sh rotafluminense
scripts/adulterar.sh rotafluminense
scripts/rede-altura.sh
```

**O que aparece:** o nó adulterado fica para trás ou divergente; os outros 3
continuam na mesma altura e hash entre si.

```bash
vjauditor --nos http://<ip-rotafluminense>:8545 cadeia
```

**O que aparece:** o comando aponta a divergência daquele nó em relação à
maioria — sem precisar comparar hash à mão. Religue antes de seguir:

```bash
scripts/rede-religar.sh rotafluminense
```

### Minuto 9–11 · Item 4 — Moeda e gasto duplo (TL-4)

Com `maria` (ou outro passageiro com saldo para uma reserva só), dispare duas
reservas para itinerários diferentes ao mesmo tempo — duas janelas do CLI, ou
`scripts/demo-pagamento.sh --cenario=gasto-duplo` se preparado. **O que
aparece:** uma reserva bloqueia o saldo; a outra recebe `SALDO_INSUFICIENTE`
— nunca as duas.

### Minuto 11–15 · Item 5 — Pagamento do itinerário

A reserva de Salvador → Petrópolis (seção 0.4) já tem chegada calculada para
cair por aqui. Mostre, no log do servidor coordenador, a chamada
`concluir` disparada pela tarefa periódica, e confirme pelo auditor:

```bash
vjauditor itinerario <txID>
```

**O que aparece:** a viagem `CONCLUIDO`, com **3 eventos `Pago`** — um por
motorista (joao, rafael, marcos) — no mesmo bloco. Se a chegada ainda não
tiver passado (relógio do laboratório), espere: o `--intervalo-conclusao` de
10 s tenta de novo sozinho.

### Minuto 15–17 · Item 6 — Regras de cancelamento (TC-8)

Duas reservas curtas, criadas e canceladas ao vivo — a espera é zero, só o
horário de partida da carona importa, não quanto falta para "agora". (A
reserva da semente de 2027, com partida sempre a mais de um ano de distância,
já demonstraria sozinha o caso "aceito sem tardio" — os dois casos abaixo
mostram as outras duas faixas da TC-8.)

Publique, pelo motorista (máquina A), uma carona de partida em **+2 h** a
partir de agora; reserve-a com outro passageiro; cancele-a:

**O que aparece:** `cancelar` aceito, com `CancelamentoTardio` emitido (menos
de 24h de antecedência, mais de 1h).

Publique outra, com partida em **+30 min**; reserve-a; tente cancelá-la:

**O que aparece:** `cancelar` recusado com `PRAZO_CANCELAMENTO_EXPIRADO` (menos
de 1h de antecedência — `antecedenciaCancelamento`). Nenhum saldo muda.

### Minuto 17–19 · Item 7 — Reputação

Avalie, pelo passageiro, o motorista `joao` da viagem já concluída (item 5).
Em seguida, migre `rafael` para outra empresa com a mesma identidade:

```bash
# no CLI do motorista, opção "importar keystore existente" na nova empresa,
# usando o mesmo arquivo de rafael — D53/8.1
vjauditor usuario <endereco-de-rafael>
```

**O que aparece:** reputação (nota, ausências, cancelamentos tardios) e
histórico de registros contínuos no mesmo endereço, antes e depois da
migração.

### Minuto 19–21 · Item 8 — Identidade e assinatura (TC-2)

Mostre que o servidor nunca tem a chave do usuário: num terminal, tente
retransmitir um `BLOQUEAR` assinado com **outra** chave (prepare isso com
`cmd/vjdemopagamento` ou um script de teste que force a assinatura errada).

**O que aparece:** o contrato reverte por assinatura inválida —
`ecrecover` não devolve o `msg.sender` esperado. Reforce verbalmente: o
servidor só retransmite; sem a chave do usuário, não há como forjar isso por
dentro.

### Minuto 21–23 · Item 9 — Auditoria

```bash
docker compose -f docker-compose.yml stop vaijunto rotacapixaba rotafluminense
#  — ou, no laboratório, pare os 3 processos de servidor (Ctrl-C) nas máquinas A, B, C —
vjauditor --nos http://<ip-consorcio>:8545 itinerario <txID>
vjauditor --nos http://<ip-consorcio>:8545 invariantes
```

**O que aparece:** o auditor continua respondendo com os 3 servidores de
empresa fora do ar — ele só fala com o nó Besu do consórcio, nunca com uma
empresa. Religue os 3 servidores antes do item seguinte.

### Minuto 23–25 · Itens 10 e 11 — Testes e emulação

```bash
cd contratos && forge test -vv | tail -20; cd ..
go test -race ./... 2>&1 | tail -15
```

Encerre apontando de volta para as 4 máquinas já no ar desde a Parte 0: é a
prova de que os `docker run` do laboratório (item 11) são os mesmos que
sustentaram a demonstração inteira, não um ambiente trocado na hora.

---

## Scripts de queda e adulteração (referência rápida)

| Script | Efeito |
|---|---|
| `scripts/rede-derrubar.sh <nome>` | Para o validador (`docker compose stop besu-<nome>`) |
| `scripts/rede-religar.sh <nome>` | Religa; ele sincroniza com os pares |
| `scripts/rede-altura.sh` | Altura e hash do último bloco dos 4 nós |
| `scripts/adulterar.sh <nome>` | Exporta a cadeia do nó, altera um byte num bloco antigo, recria o diretório de dados e importa o arquivo adulterado — o Besu recusa a importação antes mesmo do nó voltar à rede |
| `scripts/teste-rede.sh` | TN-1 a TN-5 em sequência, com resumo PASSOU/FALHOU |
| `scripts/demo-pagamento.sh` | TN-5 isolado: fluxo de pagamento sem CLI interativo |

`<nome>` é `vaijunto`, `rotacapixaba`, `rotafluminense` ou `consorcio`.

## Se o tutor derrubar 1 nó e adulterar outro ao mesmo tempo (D44)

Com 4 validadores, o QBFT precisa de **3 assinaturas** para fechar um bloco.
Derrubar 1 nó deixa 3 no ar — ainda fecha blocos, porque bastam 3 de 4. Se o
tutor **também** adulterar um dos 3 restantes nesse momento:

- Enquanto o nó adulterado ainda está no ar com a história antiga, ele é só
  **mais um nó honesto até o ponto da adulteração** — a adulteração só se
  manifesta quando ele tenta reimportar a cadeia alterada, o que o obriga a
  recriar o diretório de dados e sair da rede primeiro (seção 9.3). Não existe
  "adulterar em memória, ao vivo, sem reiniciar o nó": o ataque exige que o
  nó pare.
- Então, **o tutor não pode fazer as duas coisas ao mesmo tempo com apenas
  essas duas ações**: para adulterar o terceiro nó, ele precisa pará-lo —
  e com 2 dos 4 parados (o primeiro derrubado + este), a rede já não tem
  quórum de 3, e **para de fechar blocos antes mesmo de a importação
  adulterada ser tentada**. A resposta correta é: "com 2 nós fora, a rede já
  não tem os 3 de 4 necessários — ela só continua honesta porque parou de
  avançar, e qualquer tentativa de reimportar uma cadeia adulterada nesse nó
  nem muda esse quadro: ele continuaria isolado quando voltasse."
- Religando **qualquer um** dos dois (o derrubado ou o que seria adulterado,
  religado com a história verdadeira), a rede volta a 3 e segue; se o nó que
  foi de fato adulterado religar com a história trocada, ele sozinho fica
  isolado (seção 9.3), e os outros 3 continuam.

Resumo para responder ao vivo: **4 validadores toleram 1 falha bizantina ou
de queda por vez** (quórum de 3 em 4, regra clássica de BFT com `n = 3f+1`,
`f = 1`); duas falhas simultâneas — mesmo uma sendo "só" uma queda e a outra
uma tentativa de adulteração — já passam de `f`, e o sistema reage da forma
seguura: **para de progredir**, em vez de aceitar histórico incorreto.
