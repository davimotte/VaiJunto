# VAIJUNTO

Consórcio de empresas de carona compartilhada. Cada empresa tem o **seu**
servidor, com os seus dados, e as três cooperam por REST para reservar, de
forma atômica, um itinerário com trechos de empresas diferentes. Desde o P3,
dinheiro e conduta — moeda, pagamento, cancelamento e reputação — vivem num
**ledger distribuído** (Hyperledger Besu, QBFT), e não em nenhum servidor.
**Nada centralizado: nem servidor único, nem banco compartilhado, nem operador
de saldo ou reputação.**

**Problema 3 de TEC502 — Concorrência e Conectividade.** Entrega individual,
com apresentação e relatório no formato SBC. O Problema 1 (servidor único)
está na tag `p1-final`; o Problema 2 (consórcio sem ledger), na tag `p2-final`.

**Autor:** Davi Zardo Motté
**Colaborador:** Rivas Uzêda

## O problema

Motoristas publicam caronas com rota, horário, assentos e preço por trecho.
Passageiros buscam itinerários entre duas cidades e reservam assentos, com a
disponibilidade controlada por trecho. No P2, a reserva de um itinerário com
pernas de empresas diferentes já era atômica por **two-phase commit**, sem
servidor único e sem relógio físico ordenando eventos entre empresas.

O P3 acrescenta o que o enunciado pede do consórcio: uma moeda digital sem
gasto duplo, o pagamento do itinerário consistente com a reserva (quem reserva
tem o dinheiro preso; quem viaja recebe; quem não viaja não recebe metade),
cancelamento decidido pela rede e não pelo servidor que atendeu o pedido,
reputação pública e permanente, e auditoria por quem não é nenhuma das três
empresas. Nada disso pode depender de um operador central — por isso o estado
de dinheiro e reputação sai do servidor e vai para uma rede de 4 validadores
que as três empresas e o consórcio operam juntos.

## Arquitetura

```mermaid
flowchart LR
    subgraph BA["Máquina A — vaijunto"]
        PA[passageiro] -- TCP 9000 --> SA[servidor]
        MA[motorista] -- TCP 9000 --> SA
        SA --- WA[("WAL<br/>vaijunto.wal")]
        SA -. JSON-RPC .- BA_L[("besu-vaijunto<br/>validador")]
    end
    subgraph ES["Máquina B — rotacapixaba"]
        PB[passageiro] -- TCP 9000 --> SB[servidor]
        MB[motorista] -- TCP 9000 --> SB
        SB --- WB[("WAL<br/>rotacapixaba.wal")]
        SB -. JSON-RPC .- BB_L[("besu-rotacapixaba<br/>validador")]
    end
    subgraph RJ["Máquina C — rotafluminense"]
        PC[passageiro] -- TCP 9000 --> SC[servidor]
        MC[motorista] -- TCP 9000 --> SC
        SC --- WC[("WAL<br/>rotafluminense.wal")]
        SC -. JSON-RPC .- BC_L[("besu-rotafluminense<br/>validador")]
    end
    subgraph CO["Máquina D — consórcio"]
        BD_L[("besu-consorcio<br/>validador")]
        AU[vjauditor]
        AU -. JSON-RPC .- BD_L
    end
    SA <-->|"REST 8080"| SB
    SB <-->|"REST 8080"| SC
    SA <-->|"REST 8080"| SC
    BA_L <-.->|QBFT| BB_L
    BB_L <-.->|QBFT| BC_L
    BA_L <-.->|QBFT| BC_L
    BA_L <-.->|QBFT| BD_L
    BB_L <-.->|QBFT| BD_L
    BC_L <-.->|QBFT| BD_L
```

Cada servidor de empresa tem **duas portas de cliente** (TCP 9000 do P1, HTTP
8080 do consórcio) e fala com **o seu próprio nó Besu e com o do consórcio**
(`--ledger`, D45). Nenhuma empresa guarda saldo, pagamento ou reputação de
ninguém: isso só existe nos 4 validadores, e qualquer um deles pode cair sem
que os outros 3 percam o consenso (D44).

O `internal/ledger` é a única porta para o nó Besu (regra 12); o contrato
`Consorcio` (Solidity) é a autoridade sobre dinheiro e reputação (regra 10); a
chave privada do usuário nunca sai do cliente (regra 9) — o servidor só
retransmite mensagens já assinadas.

## Documentação

| Documento | Conteúdo |
|---|---|
| [`PROJETO_P3.md`](PROJETO_P3.md) | Decisões D43+, contrato, pagamento no 2PC, cancelamento, reputação, testes, fases |
| [`PROJETO_P2.md`](PROJETO_P2.md) | Decisões D20–D42, 2PC, wait-die, WAL, recuperação — vale em tudo que o P3 não altera |
| [`API_CONSORCIO.md`](API_CONSORCIO.md) | Contrato REST entre os servidores |
| [`PROTOCOL.md`](PROTOCOL.md) | Contrato TCP entre cliente e o servidor da sua empresa (v3) |
| [`ROTEIRO_DEMONSTRACAO_4PC.md`](ROTEIRO_DEMONSTRACAO_4PC.md) | Laboratório de 4 máquinas: preparar, demonstrar os 11 itens do barema, lidar com queda e adulteração provocadas |
| [`ROTEIRO_DEMONSTRACAO_1PC.md`](ROTEIRO_DEMONSTRACAO_1PC.md) | O mesmo roteiro, para ensaiar sozinho num único PC antes do laboratório |
| [`ROTEIRO_DEMONSTRACAO_LEDGER.md`](ROTEIRO_DEMONSTRACAO_LEDGER.md) | Separado dos dois acima: só as operações novas do ledger, uma por uma, do jeito que o passageiro e o motorista veem na tela |
| [`PROJETO.md`](PROJETO.md) | **Histórico do P1.** Explica o código herdado, mas tem decisões revogadas |

Em conflito, vale a ordem da tabela.

## O que continua do P2

Sem `--ledger`, o servidor se comporta exatamente como no P2 — mesmo 2PC, WAL,
wait-die, terminação e outbox — e a suíte do P2 passa sem alteração (D54). O
mutex por servidor (regra 1), a proibição de E/S de rede com o lock
(regra 2, que agora cobre toda chamada ao ledger), o write-ahead (regra 3), o
assento em espera só no participante (regra 4) e a idempotência por `txID`
(regra 6) continuam intactos. O que muda é **quem decide dinheiro**: antes era
o servidor, dentro do prazo `ANTECEDENCIA_CANCELAMENTO`; agora é o contrato,
que tem a antecedência como parâmetro próprio (D52).

## Os 11 itens do barema

Cada item cita a decisão do `PROJETO_P3.md` que o resolve e como demonstrar ou
testar.

### 1. Arquitetura e plataforma

4 validadores Besu/QBFT (um por empresa, um do consórcio), go-ethereum como
biblioteca Go (D45), contrato em Solidity compilado e testado com Foundry.
Nenhum banco de dados: o estado de dinheiro e reputação é só o ledger; o
estado de caronas e sessões continua no WAL de cada empresa.

**Decisão:** D43, D44, seção 4. **Demonstração:** diagrama acima; as 4
máquinas subindo pelo laboratório (seção "Laboratório" abaixo).

### 2. Consenso e disponibilidade

QBFT com 4 validadores: um bloco fica definitivo com 3 assinaturas de 4. A
rede segue com 1 nó fora; para com 2 fora, e nenhuma operação de valor é
aceita sem resposta do ledger (`LEDGER_INDISPONIVEL`).

**Decisão:** D44, seção 9.1–9.2. **Demonstração:**

```bash
scripts/rede-derrubar.sh 1   # a rede segue; peça um PAGAR/concluir
scripts/rede-derrubar.sh 2   # para; LEDGER_INDISPONIVEL
scripts/rede-religar.sh      # o nó religado alcança a altura dos outros
```

### 3. Imutabilidade e adulteração

O hash de cada bloco cobre o anterior e a raiz das transações: reescrever um
bloco antigo quebra a cadeia e os selos dos validadores. O Besu recusa a
importação de uma cadeia adulterada antes mesmo do nó voltar à rede.

**Decisão:** D56, seção 9.3. **Demonstração:**

```bash
scripts/adulterar.sh <no>
vjauditor --nos <endereco-do-no-adulterado> cadeia   # aponta a divergência
```

### 4. Moeda e gasto duplo

`uint256` em Solidity (1 VJC = 1 centavo), `int` em centavos no Go. Todo
crédito nasce de `emitir` (só o operador da própria empresa) e morre só em
`bloquear`/`transferir` com saldo suficiente — I-P3-1.

**Decisão:** D49, seção 5.3. **Demonstração (TL-4):** duas reservas
simultâneas do mesmo passageiro, com saldo para uma só: uma bloqueia, a outra
reverte por saldo insuficiente.

### 5. Pagamento do itinerário

O `BLOQUEAR` já assinado pelo passageiro entra no `bloquear` do contrato antes
da votação do 2PC (fora do lock); a decisão do coordenador grava
`LEDGER_VINCULAR` ou `LEDGER_ESTORNAR` na mesma seção crítica do WAL; ao
chegar a hora da viagem, `concluir` paga **todos** os motoristas na mesma
transação — nunca metade.

**Decisão:** D50, D51, seção 6. **Demonstração:** reservar um itinerário com
perna em cada empresa e observar, pelo `vjauditor`, os 3 pagamentos no mesmo
bloco depois da conclusão (automática, por `--intervalo-conclusao`).

### 6. Regras de cancelamento

Quem decide um cancelamento é o contrato, com a antecedência como parâmetro
dele (`antecedenciaCancelamento`), não um prazo verificado pelo servidor
(D52, que revoga a D13 do P2).

**Decisão:** D52, seção 7. **Demonstração:** cancelar dentro do prazo
(devolve 100%) e fora dele (`cancelar` recusado, ou aceito com tardio
registrado para o motorista — TC-8).

### 7. Reputação

Avaliação, ausência, cancelamento tardio e denúncia são eventos do contrato,
permanentes, vinculados ao endereço do usuário — não a um registro de
servidor. A migração entre empresas preserva o endereço e o histórico.

**Decisão:** D53, seção 8. **Demonstração:** avaliar um motorista depois da
viagem; migrar o `joao` da rotacapixaba de empresa pelo mesmo CPF e checar,
pelo `vjauditor usuario`, que a reputação continuou no mesmo endereço.

### 8. Identidade e assinatura

A chave privada nunca sai do cliente (D48); toda operação que gasta dinheiro
ou marca reputação chega ao servidor como mensagem assinada, que ele só
retransmite. Uma assinatura forjada ou de outra chave é recusada pelo
contrato (`ecrecover`), nunca aceita por confiança no servidor.

**Decisão:** D47, D48, seção 8.1. **Demonstração (TC-2):** um `BLOQUEAR`
com assinatura de outra chave reverte; o servidor não tem como gastar em nome
do usuário porque nunca teve a chave dele.

### 9. Auditoria

`cmd/vjauditor` é somente leitura e não conhece nenhum servidor de empresa —
só nós Besu. Reconstrói saldo, itinerário e reputação a partir dos eventos.

**Decisão:** D55, seção 10. **Demonstração:** derrubar os 3 servidores de
empresa e, com eles fora do ar, consultar um itinerário e um saldo só pelo nó
do consórcio:

```bash
docker compose stop vaijunto rotacapixaba rotafluminense
docker compose run --rm vjauditor itinerario <txID>
docker compose run --rm vjauditor invariantes
```

### 10. Testes

Contrato (Foundry), integração Go com a cadeia simulada do go-ethereum, e
scripts de rede contra o Besu real.

**Decisão:** seção 12. **Demonstração:** ver "Testes" abaixo.

### 11. Emulação em laboratório

4 máquinas: 3 empresas, cada uma com o seu nó Besu e o seu servidor; 1 máquina
do consórcio, com o quarto nó e o auditor. `docker run` por máquina, nunca
`docker compose` (que pressupõe uma rede Docker só, inexistente entre
máquinas físicas).

**Decisão:** seção 13. **Demonstração:** `scripts/lab-subir.sh <maquina>` em
cada uma, na ordem da seção "Laboratório" abaixo.

## Pré-requisitos

- **Go 1.23** para compilar e rodar os testes.
- **Docker** com Compose para o desenvolvimento e para o laboratório.
- **Foundry** (`forge`) para compilar e testar o contrato.
- go-ethereum entra só como **biblioteca Go** (`go.mod`); Besu é a imagem
  Docker oficial, sem código nosso.

## Subindo o consórcio para desenvolvimento

Um `docker-compose.yml` só, com 4 nós Besu, a implantação do contrato (uma vez
só, de forma idempotente) e as três empresas em modo `--ledger`:

```bash
docker compose up --build -d
```

| Serviço | TCP (clientes) | HTTP (pares) | JSON-RPC (ledger) |
|---|---|---|---|
| `vaijunto` | `localhost:9001` | `localhost:8081` | `besu-vaijunto:8545` (interno) |
| `rotacapixaba` | `localhost:9002` | `localhost:8082` | `besu-rotacapixaba:8545` |
| `rotafluminense` | `localhost:9003` | `localhost:8083` | `besu-rotafluminense:8545` |
| `besu-*` / `besu-consorcio` | — | — | `localhost:18545`–`18548` (host) |

Antes do primeiro `up` com `estado/` limpo, crie os diretórios que os
contêineres escrevem (o Docker os cria como `root` se não existirem, e o
servidor, rodando como `${UID}:${GID}`, não conseguiria escrever neles):

```bash
mkdir -p estado/vaijunto estado/rotacapixaba estado/rotafluminense \
         estado/besu-vaijunto estado/besu-rotacapixaba \
         estado/besu-rotafluminense estado/besu-consorcio
```

O serviço `implantar` sobe o contrato uma única vez — o endereço é
determinístico (mesma chave implantadora, mesma genesis, `nonce` 0) e já está
fixo nas flags `--contrato` dos três servidores e do `vjauditor`. Clientes e
auditor ficam no perfil `clientes`:

```bash
docker compose run --rm passageiro                                        # vaijunto
docker compose run --rm -e VAIJUNTO_SERVIDOR=rotacapixaba:9000 passageiro
docker compose run --rm vjauditor cadeia
docker compose run --rm vjauditor invariantes
```

As carteiras de cliente ficam em `./.carteiras` no host (volume), com o ponto
inicial porque é assim que o `go build ./...` do host pula o diretório mesmo
que algum contêiner o crie como `root` — um caminho sem o ponto quebraria o
build do host nessa condição.

Para recomeçar do zero (inclusive desfazendo a edição da semente que o
`ROTEIRO_DEMONSTRACAO_1PC.md`, seção 0.4, faz para calcular a reserva do
item 5):

```bash
scripts/demo-resetar.sh local
```

### Uma empresa só, sem Docker (modo P2, sem ledger)

```bash
go run ./cmd/servidor --empresa vaijunto \
  --dados dados/vaijunto \
  --log estado/vaijunto/vaijunto.wal \
  --pares rotacapixaba=http://localhost:8082,rotafluminense=http://localhost:8083
```

Sem `--ledger`, o comportamento é idêntico ao P2 (D54). As flags do ledger
(`--ledger`, `--contrato`, `--chave-empresa`, `--intervalo-conclusao`) estão na
seção 13.2 do `PROJETO_P3.md`.

Os clientes (`passageiro`, `motorista`) continuam menus interativos com uma
conexão por sessão (D15), lendo `VAIJUNTO_SERVIDOR`. No primeiro login, quem
ainda não tem carteira escolhe entre criar uma nova ou importar um keystore
existente — é o caminho da migração entre empresas (seção 8.1).

## Laboratório (4 máquinas)

Cada máquina sobe com `docker run`, nunca `docker compose` — não há uma rede
Docker compartilhada entre máquinas físicas. `rede/lab.env` guarda os 4 IPs; o
script resolve os nomes `besu-<empresa>` para os IPs reais com `--add-host` e
só então inicia o nó local, implanta o contrato (se ainda não implantado) e
inicia o servidor (ou o auditor, na máquina do consórcio):

```bash
# em cada máquina, antes da primeira vez (e de novo a cada mudança no código):
docker build -f Dockerfile.servidor -t vaijunto-servidor .
docker build -f Dockerfile.cliente  -t vaijunto-cliente  .

$EDITOR rede/lab.env                   # os 4 IPs reais, iguais nas 4 máquinas
scripts/lab-subir.sh vaijunto          # na máquina A
scripts/lab-subir.sh rotacapixaba      # na máquina B
scripts/lab-subir.sh rotafluminense    # na máquina C
scripts/lab-subir.sh consorcio         # na máquina D
```

A ordem importa pouco entre as 3 empresas (QBFT tolera isso), mas o
`vjauditor` da máquina D só funciona depois que os 4 nós já trocaram blocos.
Os comandos exatos, por máquina, e a ordem recomendada estão no
[`ROTEIRO_DEMONSTRACAO_4PC.md`](ROTEIRO_DEMONSTRACAO_4PC.md). Para restaurar
cada máquina ao ponto de partida antes de um novo ensaio, use
`scripts/demo-resetar.sh lab <nome>` (seção 0.0 desse roteiro) — como não há
estado compartilhado entre as 4 máquinas, o reset é local a cada uma.

## Registro de operações

Como no P2 (`--log-operacoes`, padrão ligado): uma linha por operação de
cliente e por mensagem entre servidores. A chamada ao ledger aparece como uma
linha própria, fora do lock:

```
11:26:39 [vaijunto] → ledger bloquear(pedido=..., valor=43000) → OK bloco=812
11:26:39 [vaijunto] → rotacapixaba POST /transacoes/.../preparar → 200
11:26:39 [vaijunto] → rotafluminense POST /transacoes/.../preparar → 200
11:26:39 [vaijunto] DECISAO tx="..." → CONFIRMAR (grava LEDGER_VINCULAR)
11:26:39 [172.18.0.1:...] maria RESERVAR id="2" → OK
```

## Cenário de demonstração

A semente das três empresas (`PROJETO_P3.md`, seção 12.2, igual ao P2 na
rota e no preço) foi deslocada para **05 e 06/11/2027** na fase P3-6, porque
a data original (2026) ficou no passado. **Salvador → Petrópolis** devolve
exatamente um itinerário, com uma perna em cada empresa — R$ 430,00, duas
baldeações. O procedimento completo, com os horários ajustados para a data da
apresentação, está no [`ROTEIRO_DEMONSTRACAO_4PC.md`](ROTEIRO_DEMONSTRACAO_4PC.md)
(e, para ensaiar antes num único PC, no
[`ROTEIRO_DEMONSTRACAO_1PC.md`](ROTEIRO_DEMONSTRACAO_1PC.md)).

## Usuários de teste

Como no P2, nomes únicos **dentro** da empresa, mas não entre empresas:
`joao` (rotacapixaba) e `joao` (vaijunto) são contas locais independentes
que, de propósito, compartilham usuário, senha e o mesmo CPF fictício, para
demonstrar a migração de carteira entre empresas (seção 8.1) — a mesma
pessoa real se cadastrando nas duas.

| Empresa | Motoristas (senha `1234`) | Passageiros (senha `abcd`) |
|---|---|---|
| `vaijunto` | joao, carlos, ana | maria, pedro, lucia |
| `rotacapixaba` | joao, beatriz, gustavo | paulo, clara, renata |
| `rotafluminense` | marcos, fernanda, roberto | tiago, sofia, julia |

Nenhum deles tem carteira registrada por padrão: o registro acontece no
primeiro login, pela interface do próprio cliente.

## Testes

```bash
go build ./... && go vet ./...
go test -race ./...               # unidade e integração, modo P2 e com ledger simulado
go test -race -count=20 ./testes  # concorrência: TB, TR, TF, TC, T1 a T8 e TL1 a TL12
cd contratos && forge build && forge test -vv
docker compose up --build         # critério de pronto: reserva paga e concluída pelo CLI
```

Os testes com ledger usam a **cadeia simulada** do go-ethereum
(`ethclient/simulated`), no mesmo processo — o Besu real fica para os scripts
de rede, para o teste final e para a demonstração:

```bash
scripts/teste-rede.sh       # TN-1 a TN-5 contra o Besu real, via Docker
scripts/demo-pagamento.sh   # TN-5 isolado: fluxo de pagamento sem CLI interativo
```

Depois de mudar o contrato: `forge build` e `scripts/gerar-bindings.sh` **no
mesmo bloco de mudanças** — os bindings nunca são editados à mão.

## Limites conhecidos

Os do P2 continuam valendo (bloqueio residual do 2PC, sem autenticação entre
servidores, log sem compactação, busca parcial, lista estática de pares —
`PROJETO_P2.md`, seção 15). Novos do P3:

- **Relógios do laboratório precisam de NTP.** O Besu rejeita um bloco cujo
  tempo esteja mais de 1 s adiantado em relação ao validador que o recebe
  (seção 9.4) — bem mais estreito que a tolerância do P2 entre clientes TCP.
- **Consulta de eventos num nó de vida longa.** O `vjauditor` lê eventos desde
  o bloco 0; um nó Besu que já acumulou muitos blocos pode recusar a consulta
  com "Requested range exceeds maximum RPC range limit" (limite padrão do
  próprio Besu). Não afeta a demonstração (rede nova, poucos blocos); um
  ambiente de longa duração precisaria paginar a consulta ou configurar
  `--rpc-max-logs-range`.
- **Entrada e saída de validadores é estática** (D44, como a lista de pares do
  P2 — D20): mudar a lista de 4 é reconfigurar a rede, não uma operação do
  contrato.
- **Reentrada de empresa no consórcio** não foi testada: o construtor do
  contrato recebe a lista de empresas uma única vez, na implantação.

## Estrutura do repositório

```
cmd/servidor           liga as peças: flags, semente, replay, ledger, portas TCP e HTTP
cmd/motorista          CLI do motorista
cmd/passageiro         CLI do passageiro
cmd/simulador          gerador de carga sem interface
cmd/vjimplantar        implanta o contrato Consorcio (serviço "implantar" do compose)
cmd/vjauditor          auditor independente, só leitura (+ concluir, D51)
cmd/vjdemopagamento    TN-5: fluxo de pagamento contra o Besu real, sem CLI interativo
internal/protocolo     protocolo TCP: envelope, enquadramento, códigos (v3)
internal/servidor      pilha TCP, sessão, roteador, tradução de erros
internal/federacao     handlers REST, cliente HTTP dos pares, busca federada, rede em memória
internal/transacao     2PC, Lamport, wait-die, terminação, recuperação, outbox, ledger
internal/dominio       regras, estado, mutex, assentos em espera, catálogo de cidades
internal/persistencia  log em arquivo, com fsync
internal/cliente       conexão, terminal e carteira (keystore) reaproveitados pelos dois CLIs
internal/carteira      hash único das mensagens assinadas (Go), espelhado no contrato (regra 11)
internal/ledger        única porta para o nó Besu (regra 12); bindings gerados em contrato/
internal/simulador     carga de passageiros por TCP: cenário, sessões, métricas e CSV
contratos/             contrato Consorcio (Foundry): src/, test/, script/
testes/                integração multiempresa, concorrência, falhas, carga e sistema
scripts/                rede-derrubar.sh, rede-religar.sh, rede-altura.sh, adulterar.sh,
                        teste-rede.sh, demo-pagamento.sh, gerar-bindings.sh, lab-subir.sh,
                        lab-derrubar.sh, lab-religar.sh, lab-altura.sh, lab-adulterar.sh,
                        demo-resetar.sh
rede/                   genesis, configuração QBFT, lab.env (IPs do laboratório)
dados/<empresa>/       usuarios.json e caronas.json de cada empresa
estado/<empresa>/      logs write-ahead e dados do nó Besu local (fora do git)
.carteiras/             keystores dos clientes de teste (fora do git)
resultados/             CSVs das rodadas de carga (fora do git)
```

Regras de importação que eliminam ciclos por construção (como no P2, mais a
regra 12): `dominio` não importa rede, disco nem ledger (regra 8);
`transacao` importa `dominio` e `ledger` por uma interface que ele próprio
declara (`transacao.Ledger`); só `internal/ledger` importa o cliente Besu.
