# VAIJUNTO — Documento de projeto do Problema 3

Problema 3 de TEC502 (Concorrência e Conectividade). O consórcio do P2 passa a
registrar **dinheiro e conduta** num ledger distribuído que não pertence a
nenhuma empresa: uma moeda digital com a qual o passageiro paga e o motorista é
remunerado, um pagamento de itinerário consistente com a confirmação atômica da
reserva, regras de cancelamento aplicadas pela própria rede e uma reputação
pública vinculada ao usuário, e não à empresa.

Este documento sucede o `PROJETO_P2.md`, que continua valendo para tudo o que
ele não altera. As decisões continuam a numeração (D43 em diante), e a seção 3.1
diz o que muda nas decisões do P2.

## Índice

1. [Escopo](#1-escopo)
2. [Requisitos e barema](#2-requisitos-e-barema)
3. [Decisões de projeto](#3-decisões-de-projeto)
4. [Arquitetura](#4-arquitetura)
5. [O contrato `Consorcio`](#5-o-contrato-consorcio)
6. [Pagamento integrado ao 2PC](#6-pagamento-integrado-ao-2pc)
7. [Cancelamentos](#7-cancelamentos)
8. [Identidade e reputação](#8-identidade-e-reputação)
9. [Consenso, falhas e adulteração](#9-consenso-falhas-e-adulteração)
10. [Auditoria](#10-auditoria)
11. [Protocolo cliente↔servidor v3](#11-protocolo-clienteservidor-v3)
12. [Invariantes e testes](#12-invariantes-e-testes)
13. [Rede, contêineres e laboratório](#13-rede-contêineres-e-laboratório)
14. [Fases e estado](#14-fases-e-estado)
15. [Limites e trabalho futuro](#15-limites-e-trabalho-futuro)
16. [Resultado da fase P3-0](#16-resultado-da-fase-p3-0)
17. [Resultado da fase P3-2](#17-resultado-da-fase-p3-2)
18. [Resultado da fase P3-5](#18-resultado-da-fase-p3-5)

---

## 1. Escopo

### 1.1 O problema

O P2 resolveu **assentos**: nenhum é vendido duas vezes e todo itinerário é
confirmado por inteiro ou não é confirmado. Dois atritos ficaram de fora:

1. **Dinheiro.** Cada empresa registra cobranças e repasses na própria base, e
   o acerto mensal entre elas diverge: trechos cobrados que não aparecem no
   relatório da outra empresa, cancelamentos que uma considera no prazo e a
   outra não, repasses que o motorista diz não ter recebido.
2. **Reputação.** Avaliações e ocorrências ficam na empresa do usuário, que pode
   editá-las ou apagá-las. Um motorista com histórico ruim migra de empresa e
   recomeça do zero.

As duas soluções óbvias (um operador financeiro central ou uma base
compartilhada) são proibidas pelo mesmo motivo que proibiu o servidor único do
P1: nenhuma empresa aceita depender de outra.

### 1.2 O que muda em relação ao P2

| Aspecto | P2 | P3 |
|---|---|---|
| Assentos | 2PC entre os servidores das empresas | **Inalterado** |
| Dinheiro | Não existia | Moeda VJC no ledger, com escrow por reserva (D49, D50) |
| Quem aplica as regras de cancelamento | O servidor coordenador (D13) | O contrato, com o tempo do bloco (D52) |
| Reputação | Não existia | Registros públicos por endereço, ligados a uma viagem (D53) |
| Identidade | Usuário e senha na empresa | Também um par de chaves do usuário, guardado no cliente (D47) |
| Auditoria | `/auditoria` por empresa, para o teste | Qualquer participante, lendo só os nós do ledger (D55) |
| Componentes por empresa | Servidor | Servidor **e** nó do ledger |
| Dependências | Só a biblioteca padrão (D01) | go-ethereum como biblioteca, Besu como nó, Foundry para os contratos (D45) |

O que **não** muda: o 2PC, o wait-die, o WAL, a terminação cooperativa, a busca
federada e o protocolo REST entre servidores (exceto um campo novo na perna, seção
6.6).

---

## 2. Requisitos e barema

### 2.1 Requisitos do P3

| ID | Requisito | Origem |
|---|---|---|
| RL01 | Moeda digital com posse e transferência imutáveis, sem gasto duplo | Enunciado, item 1 |
| RL02 | O valor do itinerário é dividido entre os motoristas de cada trecho; nunca parte recebe e parte não | Enunciado, item 2 |
| RL03 | Créditos comprometidos na confirmação da reserva, liberados só ao fim da viagem | Enunciado, item 3 |
| RL04 | Regras de cancelamento aplicadas pela rede, e não pelo servidor que recebeu o pedido | Enunciado, item 4 |
| RL05 | Avaliações, ausências, cancelamentos tardios e denúncias públicos, permanentes e vinculados ao usuário | Enunciado, item 5 |
| RL06 | Toda operação de valor ou de reputação é atribuível a quem a originou | Enunciado, item 6 |
| RL07 | Qualquer participante audita itinerário, saldo ou usuário sem depender dos servidores das empresas | Enunciado, item 7 |
| RL08 | Nada centralizado; cada nó em contêiner, em máquinas distintas | Restrição |
| RL09 | A rede continua com um subconjunto dos nós e rejeita histórico adulterado sem intervenção manual | Restrição |
| RL10 | O passageiro e o motorista continuam pela interface da própria empresa, e a reserva continua atômica | Restrição |

### 2.2 Mapeamento para o barema

| # | Item do barema | Onde está | Demonstração |
|---|---|---|---|
| 1 | Arquitetura e plataforma | D43, D44, seção 4 | Diagrama; as 4 máquinas no laboratório |
| 2 | Consenso e disponibilidade | D44, seção 9.1–9.2 | Derrubar 1 validador (rede segue); derrubar 2 (rede para); religar (sincroniza) |
| 3 | Imutabilidade e adulteração | D56, seção 9.3 | `scripts/adulterar.sh` num nó; o auditor aponta a divergência |
| 4 | Moeda e gasto duplo | D49, seção 5.3 | Duas reservas simultâneas com saldo para uma só |
| 5 | Pagamento do itinerário | D50, D51, seção 6 | Reserva com 3 empresas; `concluir` paga os 3 motoristas num bloco |
| 6 | Regras de cancelamento | D52, seção 7 | Cancelar dentro e fora do prazo; ver o contrato decidir |
| 7 | Reputação | D53, seção 8 | Avaliar, registrar ausência; migrar de empresa e manter o histórico |
| 8 | Identidade e assinatura | D47, D48, seção 8.1 | Assinatura forjada recusada; servidor não consegue gastar pelo usuário |
| 9 | Auditoria | D55, seção 10 | `vjauditor` contra o nó do consórcio, sem servidor de empresa no ar |
| 10 | Testes | Seção 12 | `forge test`, `go test -race`, scripts de rede |
| 11 | Emulação | Seção 13 | `docker run` por máquina; scripts de queda e de adulteração |

---

## 3. Decisões de projeto

### 3.1 O que muda nas decisões do P2

| Decisão | Situação no P3 |
|---|---|
| D01 Biblioteca padrão | **Revista** → D45. Uma única dependência Go: `github.com/ethereum/go-ethereum`, como biblioteca |
| D13 Prazos de cancelamento | **Reinterpretada** → D52. Com ledger, o prazo do passageiro é decidido pelo contrato; o servidor não o verifica |
| D22 WAL | **Estendida**: registros novos (seção 6.4) |
| D23 Abort presumido | **Estendida** → D50. O coordenador grava `PEDIDO_REGISTRADO` antes de decidir, porque há dinheiro bloqueado a devolver |
| D29, D39 Cancelamentos | **Estendidos** → seção 7. O ledger decide primeiro; a propagação entre servidores é a do P2 |
| D42 Cópia das pernas | Mantida; a perna ganha o endereço do motorista |
| Demais | Mantidas |

### D43 — Hyperledger Besu com QBFT, rede permissionada

O ledger é uma rede **Hyperledger Besu** com consenso **QBFT**, permissionada:
só os validadores listados na genesis assinam blocos, e são os membros do
consórcio.

- **Por que uma plataforma pronta:** consenso tolerante a falhas bizantinas,
  P2P, assinaturas e execução determinística de contratos já estão
  implementados e testados. Implementar isso em dois dias é o maior risco do
  problema, e o enunciado permite.
- **Por que permissionada:** os participantes são empresas conhecidas e
  identificáveis. Uma rede pública exigiria prova de trabalho ou de
  participação, taxas pagas numa moeda externa e exporia o consórcio a
  terceiros, sem nenhum ganho para este cenário.
- **Por que Besu e não Fabric:** o Fabric exige CA e MSP por organização,
  canais e ordenadores; montar isso entre máquinas leva dias. No Besu, juntar
  máquinas é passar a lista de `enode` dos pares.
- **Por que não o nó `geth`:** não implementa QBFT, e o Clique foi
  descontinuado.
- **Gás gratuito** (`--min-gas-price=0`, `zeroBaseFee`): as transações custam
  zero, e os usuários não precisam de ETH. A moeda do consórcio é a VJC (D49), e
  não o ether.
- **Finalidade imediata:** no QBFT não há forks. Uma transação incluída num
  bloco é definitiva, e é isso que permite tratar o recibo de uma transação como
  resposta definitiva de um participante do 2PC (D50).

### D44 — Quatro validadores: três empresas e um nó do consórcio

O QBFT precisa de ⌈2n/3⌉ assinaturas por bloco e tolera `f` falhas bizantinas
com `n ≥ 3f + 1`. Com 3 validadores, a rede sobrevive à queda de um, mas não
tolera nenhum nó desonesto. Com **4**, tolera **um** nó parado **ou** malicioso.

O 4º validador é o **nó do consórcio**: o mesmo contêiner Besu, numa 4ª máquina,
sem servidor de empresa e sem clientes. É operado pela associação das empresas.
Ele não roda na máquina de uma empresa, porque essa empresa ficaria com metade
dos votos.

| Validadores no ar | Assinaturas necessárias | Resultado |
|---|---|---|
| 4 | 3 | Normal |
| 3 | 3 | Normal, sem folga |
| 2 | 3 | **Para** de produzir blocos; nada errado é aceito; volta quando um nó religa |

Para tolerar duas falhas simultâneas seriam 7 validadores (`f = 2`). Na
demonstração, a queda e a adulteração são mostradas em sequência, não juntas.

### D45 — Dependências: go-ethereum, Besu e Foundry

- **go-ethereum** entra no `go.mod` como **biblioteca**: `ethclient` (JSON-RPC),
  `crypto` (secp256k1, keccak), `accounts/keystore` (carteira do usuário),
  `accounts/abi/bind` e `abigen` (bindings do contrato), `ethclient/simulated`
  (cadeia em memória para os testes Go). Sem ela, seria preciso reimplementar
  assinatura secp256k1, RLP e keccak.
- **Besu** roda só como imagem Docker oficial; não há código nosso nele.
- **Foundry** (`forge`) compila e testa o contrato. Os bindings Go gerados pelo
  `abigen` são versionados em `internal/ledger/contrato/`, para que `go build`
  não dependa do Foundry.
- O binário é compilado com `CGO_ENABLED=0` (o go-ethereum usa a implementação
  pura em Go do secp256k1), como no P2.

A coordenação **entre servidores** (2PC, wait-die, terminação, outbox)
continua sendo código nosso, sobre a biblioteca padrão. O ledger é o único
lugar onde há código de terceiros, e o enunciado do P3 o libera.

### D46 — Um contrato, organizado em módulos por herança

Um único contrato implantado, `Consorcio`, herda quatro módulos em arquivos
separados: `Identidade`, `Moeda`, `Viagens` e `Reputacao`. Há um só endereço e
um só estado. Assim, o escrow mexe no saldo e o cancelamento grava a reputação
sem chamadas entre contratos, e cada módulo pode ser explicado sozinho.

### D47 — Identidade: chave do usuário no cliente

Cada usuário tem um par de chaves secp256k1. A chave privada **nunca sai do
cliente**: fica num keystore cifrado com a senha de login do usuário, no
diretório do CLI (`~/.vaijunto/carteiras/<empresa>-<usuario>.json`, ou o
arquivo passado em `--carteira`).

O endereço derivado da chave **é a identidade no ledger**: saldo, viagens e
reputação são indexados por ele. A empresa registra o endereço do seu usuário
junto com `hash(CPF ‖ SAL_IDENTIDADE)` (D53), e é esse hash que impede que a
mesma pessoa crie uma identidade nova para fugir do histórico.

Cada empresa tem também uma **conta operadora**, cuja chave fica no servidor
(`--chave-empresa`). Ela só pode fazer o que o contrato permite a uma empresa:
registrar os próprios usuários, emitir créditos para eles e retransmitir
mensagens assinadas por usuários.

### D48 — Operações de usuário por mensagem assinada e retransmitida

O cliente fala só com o servidor da própria empresa (RL10), por TCP, e não tem
acesso ao ledger. Por isso, toda operação de usuário é uma **mensagem assinada
pelo usuário** que o servidor **retransmite** ao contrato, numa transação da
conta operadora. O contrato recupera o signatário com `ecrecover` e confere que
é o dono da operação.

- O servidor **carrega** a mensagem, mas **não consegue forjá-la nem
  alterá-la**: qualquer bit alterado muda o signatário recuperado.
- A mensagem inclui o domínio (`"VAIJUNTO-P3"`), o `chainid` e o endereço do
  contrato, para não valer em outra rede ou em outro contrato.
- Cada mensagem só pode ter efeito uma vez: pelo identificador único
  (`pedidoID`), pela máquina de estados (cancelar uma viagem já cancelada falha)
  ou por um `nonce` por conta (transferência, migração).
- Qualquer conta pode retransmitir uma mensagem válida. Uma empresa que se
  recuse a retransmitir não consegue fazer nada em nome do usuário; só atrasar.

O formato exato de cada mensagem está na seção 5.5, e é implementado **uma
vez** em Go (`internal/carteira`) e uma vez no contrato, com um teste que
confere que os dois produzem o mesmo hash.

### D49 — Moeda VJC: centavos, contas e emissão pela empresa

- **Unidade:** 1 VJC = 1 centavo de real. Os preços do P2 já estão em centavos
  (`int`), então não há conversão.
- **Modelo de saldos: contas.** O contrato guarda `saldo[endereco]`. Não há
  UTXO: com contas, o escrow é uma mudança de estado e o saldo é lido
  diretamente, o que torna as regras do contrato mais simples de explicar.
- **Emissão:** só a conta operadora da empresa do usuário emite créditos para
  ele, quando o passageiro compra créditos (o pagamento em reais é externo e
  fica fora do escopo). Toda emissão é um evento público, e o total emitido por
  empresa fica visível para as demais: é o passivo de cada empresa no acerto.
- **Gasto duplo:** é impedido por três camadas. O consenso dá uma **ordem total**
  às transações. Cada transação executa por inteiro, na ordem, e o contrato
  confere o saldo **dentro** da execução. Duas operações que, somadas,
  ultrapassam o saldo: a segunda a ser ordenada é revertida. O `nonce` da
  conta e o identificador único da mensagem impedem que a mesma operação seja
  reaplicada.

### D50 — O ledger como participante do 2PC

O pagamento é **mais um participante** da reserva, com a mesma máquina de
estados do participante do P2:

| Participante do P2 | Pedido no ledger |
|---|---|
| `PREPARADO` (assentos em espera) | `BLOQUEADO`: o valor sai do saldo do passageiro e fica preso no contrato |
| `CONFIRMADO` | `VINCULADO`: o pedido recebe o `txID` e as pernas, com motorista e valor de cada uma |
| `ABORTADO` | `ESTORNADO`: o valor volta ao passageiro |
| Veto (D38) | `VETADO`: estornar um pedido desconhecido impede que um `bloquear` atrasado tenha efeito |

O bloqueio acontece **antes** do `PREPARAR`: sem dinheiro, nenhum assento chega
a ficar em espera. A decisão de confirmar continua sendo a `DECISAO_CONFIRMAR`
do coordenador, e o `vincular` é entregue pelo outbox, como o `CONFIRMAR`.

**Exceção à D23.** No P2, o coordenador não gravava nada antes de decidir. Agora
ele grava `PEDIDO_REGISTRADO` **antes** de enviar o `bloquear`: se cair, ele
precisa saber, na volta, que há um pedido possivelmente bloqueado que não foi
decidido, e estorná-lo. O abort continua presumido: o que é gravado é o pedido,
não a decisão de abortar.

O fluxo completo e o argumento de consistência estão na seção 6.

### D51 — Liberação única ao final da viagem

O pagamento aos motoristas é **uma única transação**, `concluir(txID)`, que só é
aceita depois que o tempo do bloco passa da chegada da última perna. Ela paga
**todas** as pernas, ou reverte inteira. Não existe pagamento perna a perna, e
por isso não existe itinerário em que parte dos motoristas recebeu e outra parte
não (RL02).

`concluir` não exige assinatura: a regra é só o tempo, e qualquer conta pode
chamá-la. O coordenador a chama numa tarefa periódica; se ele estiver fora do
ar, o motorista, outra empresa ou o auditor podem chamá-la.

O valor vai **direto ao endereço de cada motorista**, com a empresa dele
registrada no evento. O contrato faz o papel que, no enunciado, era da empresa
do passageiro: receber e repassar. Como o repasse fica no ledger, nenhum
motorista pode alegar que não recebeu, e nenhuma empresa pode deixar de
repassar.

### D52 — Cancelamento binário decidido pelo contrato

Ou cancela por inteiro, com devolução de 100%, ou não cancela. A decisão é do
contrato, com o **tempo do bloco** (`block.timestamp`), e não do servidor que
recebeu o pedido.

| Quem cancela | Regra | Efeito no dinheiro | Efeito na reputação |
|---|---|---|---|
| Passageiro | Partida da 1ª perna a pelo menos `ANTECEDENCIA_CANCELAMENTO` (1 h) do tempo do bloco | 100% ao passageiro | Se faltar menos que `JANELA_TARDIA` (24 h), registra **cancelamento tardio** do passageiro |
| Passageiro | Menos de 1 h para a partida | **Recusado**: o pedido segue e será pago aos motoristas | — |
| Motorista (cancela a carona) | Antes da partida da carona | 100% a cada passageiro atingido | Se faltar menos que 24 h, registra **cancelamento tardio** do motorista |

O dinheiro é binário; o cancelamento tardio é só um registro de conduta. As duas
durações são parâmetros do construtor do contrato, fixados na implantação: o
mesmo contrato é testado com o tempo avançado artificialmente (`vm.warp`).

**Por que o tempo do bloco:** é um único valor sobre o qual todos os nós
concordam, porque faz parte do bloco que 3 de 4 validadores assinaram. Duas
empresas não podem mais discordar sobre se um cancelamento foi feito no prazo:
a resposta está no ledger. Isso não contradiz a regra do P2 de não ordenar
eventos entre servidores pelo relógio físico: a ordem continua vindo do
consenso, e o tempo do bloco é só um dado verificado por ele (seção 9.4).

### D53 — Reputação por endereço, sempre ligada a uma viagem

Todo registro de reputação fica no ledger, indexado pelo **endereço** do usuário,
e é ligado a uma viagem real (`txID`):

| Registro | Quem origina | Condição verificada pelo contrato |
|---|---|---|
| Avaliação (nota de 1 a 5) | Passageiro, com assinatura | Viagem `CONCLUIDA`, ele é o passageiro, o motorista dirigiu uma perna dela, uma avaliação por motorista |
| Ausência no embarque | Motorista, com assinatura | Ele dirige uma perna da viagem, a partida da perna já passou, uma por viagem e motorista |
| Cancelamento tardio | O próprio contrato | Automático, na regra da D52 |
| Denúncia (código de motivo) | Passageiro ou motorista da viagem, com assinatura | Autor e alvo participam da viagem, autor ≠ alvo, uma por par na viagem |

Ninguém apaga nem edita: o contrato não tem função para isso. Uma empresa
também não consegue **ocultar** um registro, porque a reputação é lida no
ledger, e não no servidor dela.

**Mudança de empresa.** O endereço não muda. A identidade é `hash(CPF ‖
SAL_IDENTIDADE)`, e o contrato aceita **um único endereço** por hash. A nova
empresa só pode registrar a pessoa se ela provar, assinando com a chave antiga,
que é dona daquele endereço (`migrar`). Com uma chave nova, o registro é
recusado. O histórico acompanha o endereço, e não há como recomeçar do zero.

`SAL_IDENTIDADE` é uma constante do consórcio que dificulta descobrir o CPF a
partir do hash por tabela pronta. Com um espaço de CPFs pequeno, isso não é
anonimato forte; está registrado na seção 15.

### D54 — Modo P2 preservado

Sem `--ledger`, o servidor funciona exatamente como no P2: sem pagamento, sem
carteira, com o prazo de cancelamento verificado pelo próprio servidor. Toda a
suíte do P2 (TB, TR, TF, TC, TS1, simulador) continua rodando sem modificação
nesse modo. Os testes novos usam o ledger.

Isso economiza reescrever dezenas de testes e permite comparar o custo do ledger
medindo os dois modos com o mesmo simulador.

### D55 — Auditoria independente dos servidores das empresas

O auditor (`cmd/vjauditor`) lê **só os nós do ledger**, por JSON-RPC. Ele não
fala com nenhum servidor de empresa. Pode apontar para o nó do consórcio, para
qualquer nó de empresa ou para todos ao mesmo tempo, e compara as respostas
(seção 10).

### D56 — Adulteração detectada pela cadeia de hashes e pelos selos

Cada bloco contém o hash do anterior e só é aceito com as assinaturas (selos) de
pelo menos 3 dos 4 validadores. Alterar uma transação antiga muda o hash
daquele bloco e de todos os seguintes, e um nó sozinho não consegue reunir as
assinaturas dos outros para os blocos refeitos.

A forma exata de encenar a adulteração no Besu é definida na fase P3-0 (seção
9.3). A detecção pela rede é do Besu; a detecção visível na arguição é a do
auditor.

---

## 4. Arquitetura

### 4.1 Visão geral

```mermaid
flowchart LR
    subgraph M1["Máquina 1 — vaijunto"]
        CA[clientes] -- TCP --> SA[servidor]
        SA --- WA[(WAL)]
        SA -- JSON-RPC --> NA[nó Besu]
    end
    subgraph M2["Máquina 2 — rotacapixaba"]
        CB[clientes] -- TCP --> SB[servidor]
        SB --- WB[(WAL)]
        SB -- JSON-RPC --> NB[nó Besu]
    end
    subgraph M3["Máquina 3 — rotafluminense"]
        CC[clientes] -- TCP --> SC[servidor]
        SC --- WC[(WAL)]
        SC -- JSON-RPC --> NC[nó Besu]
    end
    subgraph M4["Máquina 4 — consórcio"]
        ND[nó Besu]
        AU[vjauditor]
        AU -- JSON-RPC --> ND
    end
    SA <-->|REST| SB
    SB <-->|REST| SC
    SA <-->|REST| SC
    NA <-->|P2P QBFT| NB
    NB <-->|P2P QBFT| NC
    NC <-->|P2P QBFT| ND
    NA <-->|P2P QBFT| ND
    NA <-->|P2P QBFT| NC
    NB <-->|P2P QBFT| ND
```

Duas redes convivem e não se misturam:

- **Rede de servidores** (P2, REST): coordena **assentos**. Cada servidor é a
  autoridade sobre as caronas da sua empresa.
- **Rede do ledger** (P3, QBFT): registra **dinheiro e conduta**. Nenhuma
  empresa é a autoridade; o contrato é.

O servidor de cada empresa é **cliente** do ledger: fala com o próprio nó por
JSON-RPC e, se ele não responder, com os nós seguintes da lista `--ledger`. O
nó do consórcio não tem servidor de empresa.

### 4.2 Pacotes novos

```
contratos/                 Solidity e testes Foundry (D45, D46)
  src/Consorcio.sol         herda os quatro módulos
  src/Identidade.sol
  src/Moeda.sol
  src/Viagens.sol
  src/Reputacao.sol
  test/                     testes forge (seção 12.2)
internal/carteira           keystore do usuário e mensagens assinadas (D47, D48)
internal/ledger             cliente do ledger: envio, recibos, leitura, outbox do ledger
internal/ledger/contrato    bindings gerados pelo abigen (não editar à mão)
cmd/vjimplantar             implanta o contrato de forma idempotente (seção 13.2)
cmd/vjauditor               auditoria independente (seção 10)
rede/                       genesis, chaves dos nós e configuração do Besu
scripts/                    queda, adulteração e roteiros de demonstração
```

Regras de importação, além das do P2:

- `carteira` importa só go-ethereum (`crypto`, `keystore`, `abi`). É usado pelos
  CLIs, pelo servidor (para verificar a prova de posse da carteira) e pelos
  testes.
- `ledger` importa `carteira`, `ledger/contrato` e go-ethereum. **Não** importa
  `dominio` nem `transacao`.
- `transacao` fala com o ledger por uma **interface** declarada nela mesma
  (`transacao.Ledger`), como já faz com a rede (`transacao.Rede`). Em produção,
  quem a implementa é `ledger`; nos testes, `ledger` sobre a cadeia simulada do
  go-ethereum.
- `dominio` continua sem importar rede, disco ou ledger.
- `vjauditor` importa só `ledger` e `ledger/contrato`: ele não depende de nada
  do lado servidor.

### 4.3 Camadas do servidor

A tabela da seção 5.2 do `PROJETO_P2.md` ganha uma linha:

| # | Camada | Responsabilidade | Pacote |
|---|---|---|---|
| 5' | Ledger | Retransmitir mensagens assinadas, esperar recibos, ler estado, outbox do ledger | `ledger` |

A camada 5' segue a regra 2 do P2: **nenhuma chamada ao ledger acontece com o
lock do domínio preso**. O `ledger` tem um mutex próprio, que protege só o
`nonce` da conta operadora, e é solto antes de esperar o recibo.

---

## 5. O contrato `Consorcio`

### 5.1 Implantação

O construtor recebe:

| Parâmetro | Valor na demonstração |
|---|---|
| `empresas` | `["vaijunto", "rotacapixaba", "rotafluminense"]` |
| `operadores` | Endereço da conta operadora de cada empresa, na mesma ordem |
| `antecedenciaCancelamento` | `3600` (1 h) |
| `janelaTardia` | `86400` (24 h) |

A lista de empresas e de operadores é fixa, como a lista de pares da D20.
Entrada e saída de empresas ficam para trabalho futuro.

### 5.2 Estado

```solidity
// Identidade
mapping(address => string)  empresaDoOperador;   // conta operadora → empresa
mapping(address => Usuario) usuarios;            // endereço → {hashIdentidade, empresa, registrado}
mapping(bytes32 => address) contaDaIdentidade;   // hash(CPF‖sal) → endereço (um só, D53)
mapping(address => uint256) nonces;              // para transferir e migrar (D48)

// Moeda
mapping(address => uint256) saldo;
mapping(string  => uint256) emitidoPorEmpresa;
uint256 emitidoTotal;

// Viagens
enum Situacao { INEXISTENTE, BLOQUEADO, VINCULADO, CONCLUIDO, CANCELADO, ESTORNADO, VETADO }
struct Pedido { address passageiro; string coordenador; uint256 valor; Situacao situacao;
                string txID; uint64 partida; uint64 chegada; }
struct Perna  { string caronaID; string empresa; address motorista; uint256 valor;
                uint64 partida; uint64 chegada; }
mapping(bytes32 => Pedido)  pedidos;             // pedidoID → pedido
mapping(bytes32 => bytes32) pedidoDaViagem;      // keccak(txID) → pedidoID
mapping(bytes32 => Perna[]) pernas;              // pedidoID → pernas
mapping(bytes32 => uint64)  caronaCanceladaEm;   // keccak(caronaID) → tempo do bloco (0 = não)

// Reputação
struct Reputacao { uint256 somaNotas; uint256 avaliacoes; uint256 ausencias;
                   uint256 cancelamentosTardios; uint256 denuncias; }
mapping(address => Reputacao) reputacao;
// mais os mapas de "já registrado" que impedem duplicidade (D53)
```

Os contadores de reputação existem para leitura barata; o histórico completo é
o conjunto de **eventos**, que o auditor lê.

### 5.3 Funções

**Quem chama:** *operador* = conta operadora de uma empresa; *qualquer* = qualquer
conta. A coluna "assinada por" é a mensagem da seção 5.5 que a função exige.

| Função | Quem chama | Assinada por | Efeito e regras |
|---|---|---|---|
| `registrar(usuario, hashIdentidade)` | Operador | — (a prova de posse é verificada pelo servidor, seção 11) | Registra o usuário na empresa do operador. Recusa se o hash já tem outro endereço, ou se o endereço já está registrado |
| `migrar(usuario, novaEmpresa, assinatura)` | Operador da nova empresa | Usuário (`MIGRAR`) | Muda a empresa do usuário; o endereço e o histórico ficam |
| `emitir(usuario, valor)` | Operador | — | Só para usuário da empresa do operador. Soma ao saldo e ao total emitido |
| `transferir(de, para, valor, assinatura)` | Qualquer | `de` (`TRANSFERIR`) | Transferência entre usuários registrados |
| `bloquear(pedidoID, passageiro, valor, assinatura)` | Operador da empresa do passageiro | Passageiro (`BLOQUEAR`) | Exige `INEXISTENTE` (um `VETADO` reverte) e saldo ≥ valor. Debita e cria o pedido `BLOQUEADO` |
| `vincular(pedidoID, txID, pernas[])` | Operador da empresa coordenadora do pedido | — | Exige `BLOQUEADO`, soma das pernas = valor, motoristas registrados. → `VINCULADO`. Repetir com o mesmo `txID` não faz nada (idempotente) |
| `estornar(pedidoID)` | Operador | — | `BLOQUEADO` → `ESTORNADO` (devolve); `INEXISTENTE` → `VETADO`; `ESTORNADO`/`VETADO` → nada; `VINCULADO` em diante → reverte (violação) |
| `concluir(txID)` | Qualquer | — | Exige `VINCULADO` e tempo do bloco ≥ chegada. Paga todas as pernas, → `CONCLUIDO`. Já `CONCLUIDO` → nada |
| `cancelar(txID, assinatura)` | Qualquer | Passageiro (`CANCELAR`) | Regra da D52. Devolve 100% e, se for o caso, registra cancelamento tardio |
| `cancelarCarona(caronaID, motorista, assinatura)` | Qualquer | Motorista (`CANCELAR_CARONA`) | Marca a carona como cancelada com o tempo do bloco. Recusa se já marcada |
| `cancelarPorCarona(txID, caronaID)` | Qualquer | — | Exige `VINCULADO`, uma perna da carona e a carona marcada. Devolve 100%; registra uma vez o cancelamento tardio do motorista, se a partida da perna estava a menos de 24 h da marcação |
| `avaliar(txID, motorista, nota, assinatura)` | Qualquer | Passageiro (`AVALIAR`) | Regra da D53 |
| `registrarAusencia(txID, motorista, assinatura)` | Qualquer | Motorista (`AUSENCIA`) | Regra da D53 |
| `denunciar(txID, autor, alvo, motivo, assinatura)` | Qualquer | Autor (`DENUNCIAR`) | Regra da D53 |

Funções de leitura: `saldoDe`, `pedido`, `pernasDe`, `situacaoDaViagem(txID)`,
`reputacaoDe`, `usuario`, e **uma função `digest...` por tipo de mensagem**,
usada pelo teste que confere o hash calculado em Go (seção 12.3).

**Idempotência (regra 6 do P2).** Toda função que o outbox repete (`vincular`,
`estornar`, `concluir`, `cancelarPorCarona`) não faz nada, sem reverter, quando
o efeito já aconteceu. Uma transição impossível **reverte** com uma mensagem
clara, e o servidor a trata como o `409` do P2: registra a violação e para de
repetir.

### 5.4 Eventos

`UsuarioRegistrado`, `UsuarioMigrado`, `Emitido`, `Transferido`, `Bloqueado`,
`Vinculado`, `Estornado`, `Vetado`, `Concluido`, `Pago(txID, motorista,
empresa, valor)`, `ViagemCancelada(txID, motivo)`, `CaronaCancelada`,
`Avaliado`, `AusenciaRegistrada`, `CancelamentoTardio`, `Denunciado`.

Todos indexam o endereço envolvido e, quando houver, o `keccak(txID)`, para que
o auditor filtre por usuário ou por itinerário.

### 5.5 Mensagens assinadas

O hash de toda mensagem é:

```
digest = keccak256(abi.encode("VAIJUNTO-P3", chainid, enderecoDoContrato, TIPO, campos...))
```

assinado com o prefixo do EIP-191 (`"\x19Ethereum Signed Message:\n32"`), o
mesmo de `accounts.TextHash` no go-ethereum. `TIPO` é a string da primeira
coluna.

| `TIPO` | Campos, na ordem | Uso único por |
|---|---|---|
| `BLOQUEAR` | `pedidoID (bytes32)`, `valor (uint256)`, `coordenador (string)` | `pedidoID` |
| `CANCELAR` | `txID (string)` | Máquina de estados |
| `CANCELAR_CARONA` | `caronaID (string)` | Carona marcada |
| `AVALIAR` | `txID`, `motorista (address)`, `nota (uint8)` | Uma por (viagem, motorista) |
| `AUSENCIA` | `txID`, `motorista (address)` | Uma por (viagem, motorista) |
| `DENUNCIAR` | `txID`, `alvo (address)`, `motivo (uint8)` | Uma por (viagem, autor, alvo) |
| `TRANSFERIR` | `para (address)`, `valor (uint256)`, `nonce (uint256)` | `nonce` |
| `MIGRAR` | `novaEmpresa (string)`, `nonce (uint256)` | `nonce` |
| `REGISTRO` | `empresa (string)`, `usuario (string)`, `endereco (address)` | Verificada **só pelo servidor**, como prova de posse da chave antes do `registrar` |

O `pedidoID` é gerado pelo **cliente**: 32 bytes aleatórios. O cliente só pode
assinar o `BLOQUEAR` antes de conhecer o `txID`, que nasce no coordenador (D36),
e um `txID` por tentativa não serviria a um bloqueio único por reserva.

---

## 6. Pagamento integrado ao 2PC

### 6.1 Coordenador: o `RESERVAR` com ledger

Os passos do P2 (`PROJETO_P2.md`, seção 7.1) com os acréscimos marcados **[P3]**:

1. **Formato.** Como no P2. **[P3]** O pedido traz `pedido_id`, `valor_centavos`
   e a assinatura `BLOQUEAR`. O passageiro precisa ter carteira registrada.
2. **Exclusividade (D35).** Como no P2.
3. **[P3] Registrar o pedido.** Gravar `PEDIDO_REGISTRADO` com `fsync`.
4. **[P3] Bloquear.** Fora do lock, retransmitir `bloquear` e esperar o recibo
   (prazo do ledger, D41 estendida). Qualquer resultado que não seja sucesso
   (reversão por saldo ou assinatura, prazo esgotado) → registrar o aviso
   `LEDGER_ESTORNAR` no outbox e responder o erro (`SALDO_INSUFICIENTE`,
   `ASSINATURA_INVALIDA` ou `LEDGER_INDISPONIVEL`). Nenhum assento foi tocado.
5. **Carimbo, tentativas e votação.** Como no P2 (passos 3 a 6), com o mesmo
   pedido em todas as tentativas (D36).
6. **Validação do coordenador.** Como no P2. **[P3]** Também confere que a soma
   dos preços das pernas devolvidas nos votos é igual a `valor_centavos`; se não
   for, aborta com `ITINERARIO_INVALIDO`.
7. **Fim sem unanimidade ou validação falha.** Como no P2. **[P3]** Na mesma
   seção crítica que descarta a transação, grava o aviso `LEDGER_ESTORNAR`.
8. **Ponto de commit.** Como no P2. **[P3]** `DECISAO_CONFIRMAR` passa a levar o
   `pedido_id` e as pernas com o endereço do motorista, e na mesma seção crítica
   grava o aviso `LEDGER_VINCULAR`.
9. **Fase 2.** Como no P2. **[P3]** O outbox entrega o `vincular` ao ledger,
   repetindo até o recibo de sucesso.

O passageiro recebe `OK` no passo 8, como no P2: a decisão está gravada, e o
dinheiro já está preso no contrato desde o passo 4.

### 6.2 Por que o pagamento é consistente com a reserva

1. **Reserva confirmada ⇒ pagamento vinculado.** A decisão só é tomada depois
   do `bloquear` bem-sucedido, e grava o aviso `LEDGER_VINCULAR` na mesma
   seção crítica. O outbox entrega o aviso mesmo depois de uma queda, e
   `vincular` sobre `BLOQUEADO` sempre tem sucesso.
2. **Reserva não confirmada ⇒ dinheiro devolvido.** Todo caminho de abort grava
   `LEDGER_ESTORNAR`. Se o coordenador cai antes de decidir, o replay encontra
   `PEDIDO_REGISTRADO` sem decisão e grava o aviso (seção 6.5).
3. **Um `bloquear` atrasado não prende dinheiro.** Se o `estornar` chega ao
   ledger antes do `bloquear` (por exemplo, o `bloquear` estava parado no pool
   de transações quando o prazo esgotou), o pedido fica `VETADO`, e o
   `bloquear` atrasado reverte. É o veto da D38, aplicado ao ledger.
4. **`vincular` e `estornar` nunca disputam o mesmo pedido.** Para um mesmo
   pedido, o coordenador grava exatamente um dos dois avisos, porque a decisão é
   uma só. O contrato reverte `estornar` sobre `VINCULADO`, como segunda
   barreira.
5. **Pagamento sem metade.** `concluir` paga todas as pernas numa transação
   (D51).

### 6.3 Participante

O participante do P2 muda em um ponto: a perna devolvida no voto SIM ganha o
campo `motorista_endereco`, lido do registro do motorista (seção 11). Se o
motorista da carona não tem carteira registrada, o participante vota NÃO com o
motivo novo `MOTORISTA_SEM_CARTEIRA`. O participante **não** fala com o ledger
na reserva.

### 6.4 Registros novos no WAL

| Tipo | Quem grava | Quando | Efeito no replay |
|---|---|---|---|
| `CARTEIRA_REGISTRADA` | Empresa do usuário | `REGISTRAR_CARTEIRA` aceito pelo ledger | Associa o endereço ao usuário |
| `PEDIDO_REGISTRADO` | Coordenador | Antes do `bloquear` | Pedido pendente de decisão |
| `DECISAO_CONFIRMAR` | Coordenador | Ponto de commit | Como no P2, agora com `pedido_id` e pernas com endereço |
| `AVISO_REGISTRADO` | Ambos | Antes de entregar | Tipos novos: `LEDGER_VINCULAR`, `LEDGER_ESTORNAR`, `LEDGER_CANCELAR_POR_CARONA`. Destino: `ledger` |
| `AVISO_ENTREGUE` | Ambos | Recibo de sucesso | Como no P2 |

### 6.5 Recuperação

A tabela da seção 9.3 do `PROJETO_P2.md` ganha três linhas:

| Encontrado após o replay | Ação |
|---|---|
| `PEDIDO_REGISTRADO` sem `DECISAO_CONFIRMAR` e sem aviso de estorno | Grava `LEDGER_ESTORNAR` (abort presumido estendido ao ledger) |
| Aviso de ledger pendente | O outbox retoma a entrega |
| Reserva ativa cuja viagem está `CANCELADO` no ledger | Grava `CANCELAMENTO_DECIDIDO` e segue a D39 (seção 7.1, passo 3) |

### 6.6 Liberação

Uma tarefa periódica do coordenador (`--intervalo-conclusao`, padrão 10 s)
percorre as reservas ativas cuja chegada, pela cópia da D42, já passou, lê a
situação no ledger e chama `concluir` nas que estão `VINCULADO`. Uma reversão
por tempo (o tempo do bloco ainda não alcançou a chegada) é normal e só adia a
tentativa.

### 6.7 Diagrama

```mermaid
sequenceDiagram
    autonumber
    actor P as maria (cliente)
    participant VJ as vaijunto (coordenador)
    participant L as ledger (Consorcio)
    participant RC as rotacapixaba
    participant RF as rotafluminense

    P->>VJ: RESERVAR {trechos, pedido_id, valor, assinatura BLOQUEAR}
    Note over VJ: grava PEDIDO_REGISTRADO
    VJ->>L: bloquear(pedido, maria, 43000, assinatura)
    Note over L: confere assinatura e saldo<br/>BLOQUEADO
    L-->>VJ: recibo OK (bloco n)
    par 2PC do P2
        VJ->>RC: preparar
        RC-->>VJ: SIM {pernas com motorista_endereco}
    and
        VJ->>RF: preparar
        RF-->>VJ: SIM {pernas com motorista_endereco}
    end
    Note over VJ: soma das pernas = 43000<br/>grava DECISAO_CONFIRMAR + aviso LEDGER_VINCULAR
    VJ-->>P: OK
    VJ->>L: vincular(pedido, txID, pernas)
    Note over L: VINCULADO
    Note over L: ... tempo do bloco passa da chegada ...
    VJ->>L: concluir(txID)
    Note over L: paga joao (vaijunto), joao (rotacapixaba) e marcos<br/>na mesma transação → CONCLUIDO
```

---

## 7. Cancelamentos

### 7.1 Pelo passageiro

No coordenador:

1. Validar que a reserva é do passageiro e está ativa (P2). **[P3]** Com ledger,
   o prazo **não** é verificado aqui.
2. **[P3]** Fora do lock, retransmitir `cancelar(txID, assinatura)` e esperar o
   recibo.
   - Reversão por prazo → `PRAZO_CANCELAMENTO_EXPIRADO`, com a partida em
     `dados`, como no P2.
   - Prazo do ledger esgotado → `LEDGER_INDISPONIVEL`. A transação pode ainda
     entrar num bloco: a reconciliação da seção 6.5 resolve isso, porque o
     ledger é a autoridade.
3. Sucesso → `CANCELAMENTO_DECIDIDO` e os avisos `CANCELAR_PERNAS` da D39 aos
   participantes. Os assentos voltam pelo caminho do P2; o dinheiro já voltou
   no passo 2.

### 7.2 Pelo motorista

No dono da carona:

1. Validar como no P2 (dono, não partiu, sem participação em `PREPARADO`).
2. **[P3]** Fora do lock, retransmitir `cancelarCarona(caronaID, motorista,
   assinatura)` e esperar o recibo. Falha → erro, nada muda.
3. Como no P2: `CARONA_CANCELADA`, pernas locais canceladas, aviso ao
   coordenador de cada reserva atingida.
4. **[P3]** O coordenador que decide o cancelamento (localmente ou pelo aviso)
   grava, na mesma seção crítica, o aviso `LEDGER_CANCELAR_POR_CARONA`, e o
   outbox chama `cancelarPorCarona(txID, caronaID)`.

### 7.3 O que fica visível durante a propagação

Como no P2, a propagação é conservadora: entre o cancelamento no ledger e a
entrega dos avisos, um assento pode continuar ocupado num dono. Nunca o
contrário. O dinheiro é decidido num único lugar, o ledger, e por isso não
diverge entre empresas: era exatamente a queixa do enunciado.

---

## 8. Identidade e reputação

### 8.1 Ciclo de vida de uma carteira

1. Primeiro login sem carteira: o CLI oferece **criar** uma nova ou **importar**
   um keystore existente (o caminho da migração).
2. O CLI assina `REGISTRO(empresa, usuario, endereco)` e envia
   `REGISTRAR_CARTEIRA`.
3. O servidor verifica a assinatura (prova de que o cliente tem a chave),
   calcula `hash(CPF ‖ SAL_IDENTIDADE)` com o CPF do `usuarios.json` e chama
   `registrar`.
   - Hash novo → registrado.
   - Hash já ligado ao **mesmo** endereço, em outra empresa → o servidor pede ao
     CLI a assinatura `MIGRAR` e chama `migrar`. O histórico continua.
   - Hash ligado a **outro** endereço → `IDENTIDADE_JA_REGISTRADA`. É o caso de
     quem tenta fugir do próprio passado com uma chave nova.
4. Recibo de sucesso → `CARTEIRA_REGISTRADA` no WAL.

O `usuarios.json` de cada empresa ganha o campo `cpf` (fictício). Para a
demonstração da migração, um motorista aparece com o **mesmo CPF** em duas
empresas.

### 8.2 Por que ninguém age em nome de outro

| Tentativa | Por que falha |
|---|---|
| A empresa gasta créditos do passageiro | Ela não tem a chave dele; `bloquear` e `transferir` exigem a assinatura do passageiro |
| A empresa reserva em nome de outro passageiro | O `bloquear` exige a assinatura daquele passageiro, e o servidor de outra empresa nem tem o usuário |
| Alguém avalia sem ter viajado | `avaliar` exige a assinatura do **passageiro da viagem**, e a viagem `CONCLUIDA` |
| A empresa altera a nota ou o valor no caminho | A assinatura cobre os campos; qualquer alteração muda o signatário recuperado |
| Reaproveitar uma assinatura antiga | Cada mensagem tem uso único (seção 5.5) e vale só para este `chainid` e este contrato |
| A empresa apaga uma avaliação | O contrato não tem função de remoção, e o ledger é imutável (seção 9.3) |

---

## 9. Consenso, falhas e adulteração

### 9.1 Como os nós concordam sobre a ordem

No QBFT, os validadores se revezam como proponentes. A cada altura, o
proponente monta um bloco com transações do pool e o envia. Os demais validam o
bloco (execução das transações, hash do pai, tempo) e trocam mensagens
`PREPARE` e `COMMIT`. Com assinaturas de pelo menos 3 dos 4, o bloco é
definitivo, com a ordem das transações fixada dentro dele. Se o proponente não
responde no prazo (`requesttimeoutseconds`), há troca de rodada e o próximo
validador propõe.

### 9.2 Quedas e volta

| Situação | Comportamento |
|---|---|
| 1 validador fora | A rede segue com 3. O servidor daquela empresa usa o próximo nó da lista `--ledger` |
| 2 validadores fora | Nenhum bloco é finalizado e nada errado é aceito. Operações de valor respondem `LEDGER_INDISPONIVEL` depois do prazo; como a reserva começa pelo `bloquear`, novas reservas também param. Busca, listagens e as operações sem valor continuam |
| Nó volta | Sincroniza com os pares os blocos que perdeu, validando cada um, e volta a votar |

### 9.3 Adulteração

**Por que um registro confirmado não muda.** O hash de cada bloco cobre o hash do
bloco anterior e a raiz das transações. Alterar uma transação antiga muda o
hash daquele bloco, quebra a ligação com o seguinte e invalida os selos de todos
os validadores que assinaram o bloco original. Para fazer a rede aceitar uma
história alternativa, seria preciso reassinar todos os blocos com 3 das 4
chaves de validador.

**O que acontece com um nó adulterado.** Ele passa a ter uma história que os
outros 3 não reconhecem. Os blocos dele não reúnem selos, e os blocos dos outros
não se encaixam na história dele. Ele fica isolado, e a rede segue com os 3
honestos. Nenhuma intervenção manual é necessária para a **rejeição**.

**Encenação escolhida: candidata 1** (confirmada na fase P3-0, `scripts/adulterar.sh`).
Para o nó, exporta a cadeia (`besu blocks export`), altera um byte no meio do
arquivo exportado (cai dentro do cabeçalho de um bloco intermediário), recria o
diretório de dados do zero e importa o arquivo adulterado
(`besu blocks import`). O próprio Besu recusa a importação **antes mesmo de o
nó voltar à rede**: `BftValidatorsValidationRule` rejeita o cabeçalho
("Incorrect validators") e `AncestryValidationRule` rejeita o encadeamento
("Parent hash ... does not match"), e o processo de importação termina com
`Error importing block N`. O nó fica só com os blocos anteriores ao ponto
adulterado (válidos, porque não foram tocados). Ao religar, ele sincroniza o
resto da história verdadeira com os pares e volta a votar normalmente —
nenhuma intervenção manual foi necessária, nem para rejeitar a adulteração nem
para a recuperação.

2. Subir o nó com uma genesis adulterada (por exemplo, um saldo inicial
   inventado): não foi necessária, por a candidata 1 ter funcionado como
   previsto. Fica registrada como alternativa garantida, caso a demonstração
   precise de um roteiro ainda mais simples de narrar.

### 9.4 Relógios

O tempo do bloco vem do relógio do proponente, e os demais validadores recusam
um bloco cujo tempo esteja muito à frente do deles. Diferente do P2, os
relógios das máquinas do laboratório **precisam estar aproximadamente
sincronizados** (NTP), ou os blocos de um nó adiantado são recusados.

A tolerância, confirmada no código-fonte do Besu na fase P3-0
(`QbftBlockHeaderValidationRulesetFactory`, que monta a regra
`new TimestampBoundedByFutureParameter(1)`), é de **1 segundo**: um validador
rejeita qualquer bloco cujo timestamp esteja mais de 1s adiantado em relação ao
próprio relógio. É uma tolerância estreita — reforça que o NTP não é opcional
no laboratório.

Mesmo assim, o tempo continua sem **ordenar** eventos: a ordem é a do consenso.
O tempo do bloco é um dado verificado por 3 de 4 validadores e igual para todos,
e é só ele que o contrato usa para prazos.

---

## 10. Auditoria

`cmd/vjauditor` é um CLI somente leitura. Recebe `--nos url1,url2,...` e não
conhece nenhum servidor de empresa.

| Comando | O que mostra |
|---|---|
| `cadeia` | Para cada nó: altura, hash de cada bloco e ligação com o pai. Compara os nós altura a altura e aponta quem diverge da maioria |
| `saldo <endereco>` | Saldo atual e o extrato reconstruído só a partir dos eventos (`Emitido`, `Transferido`, `Bloqueado`, `Estornado`, `Pago`, `ViagemCancelada`), com a conferência de que o extrato fecha com o saldo |
| `itinerario <txID>` | Pedido, pernas, motoristas e empresas, cada mudança de situação com bloco e tempo, pagamentos |
| `usuario <endereco>` | Empresa atual, migrações, reputação e todos os registros, com a viagem de cada um |
| `invariantes` | Confere I-P3-1 e I-P3-3 (seção 12.1) |
| `concluir <txID>` | A única escrita: chama `concluir`, que qualquer conta pode chamar (D51). Usa uma chave própria do auditor |

Com `--comparar`, cada consulta é feita em todos os nós, e o auditor mostra se
as respostas coincidem.

Demonstração do item 9 do barema: derrubar os 3 servidores de empresa e
auditar um itinerário só pelo nó do consórcio.

---

## 11. Protocolo cliente↔servidor v3

O `PROTOCOL.md` passa à versão 3. Enquadramento e envelope não mudam.

### 11.1 Operações alteradas

| Operação | Mudança |
|---|---|
| `LOGIN` | A resposta ganha `endereco` (vazio sem carteira) e `ledger: {chain_id, contrato}`, que o cliente usa para montar os hashes |
| `RESERVAR` | Ganha `pedido: {pedido_id, valor_centavos, assinatura}`. Obrigatório com ledger; ignorado sem |
| `CANCELAR_RESERVA` | Ganha `assinatura` (`CANCELAR`) |
| `CANCELAR_CARONA` | Ganha `assinatura` (`CANCELAR_CARONA`) |
| `LISTAR_MINHAS_RESERVAS` | Cada reserva ganha `pagamento`: a situação do pedido no ledger |
| `DETALHAR_CARONA` | Cada passageiro ganha `endereco` |
| `BUSCAR_ITINERARIOS` | **Opcional:** cada trecho ganha `motorista_nota` (média no ledger). Fica na lista de cortes |

### 11.2 Operações novas

| Operação | Perfil | Dados | Efeito |
|---|---|---|---|
| `REGISTRAR_CARTEIRA` | Qualquer | `endereco`, `assinatura` (`REGISTRO`), `assinatura_migracao` opcional | Seção 8.1 |
| `CONSULTAR_SALDO` | Qualquer | — | Saldo no ledger |
| `COMPRAR_CREDITOS` | PASSAGEIRO | `valor_centavos` (até 100000) | `emitir`. Simula o pagamento externo |
| `AVALIAR` | PASSAGEIRO | `reserva_id`, `carona_id`, `nota`, `assinatura` | `avaliar` |
| `REGISTRAR_AUSENCIA` | MOTORISTA | `reserva_id`, `assinatura` | `registrarAusencia` |
| `DENUNCIAR` | Qualquer | `reserva_id`, `alvo`, `motivo`, `assinatura` | `denunciar` |
| `CONSULTAR_REPUTACAO` | Qualquer | `endereco` | Contadores e média |

### 11.3 Códigos novos

`SALDO_INSUFICIENTE`, `ASSINATURA_INVALIDA`, `LEDGER_INDISPONIVEL`,
`CARTEIRA_NAO_REGISTRADA`, `IDENTIDADE_JA_REGISTRADA`, `REGISTRO_RECUSADO`
(regra de reputação violada: viagem não concluída, avaliação repetida…).
Sem ledger configurado, as operações novas respondem `OPERACAO_INDISPONIVEL`.

---

## 12. Invariantes e testes

### 12.1 Invariantes novas

| ID | Propriedade | Quando vale |
|---|---|---|
| I-P3-1 | `Σ saldos + Σ valor dos pedidos BLOQUEADO e VINCULADO == emitidoTotal`. Nenhum crédito é criado nem destruído fora de `emitir` | Sempre |
| I-P3-2 | Reserva ativa no coordenador ⇔ pedido `VINCULADO` ou `CONCLUIDO`; reserva cancelada ⇔ `CANCELADO`; transação abortada ⇔ `ESTORNADO` ou `VETADO`; nenhum pedido `BLOQUEADO` | Após a quiescência |
| I-P3-3 | Pedido `CONCLUIDO` ⇒ um evento `Pago` para **cada** perna, todos na mesma transação | Sempre |
| I-P3-4 | Todos os nós no ar têm o mesmo hash em cada altura até a menor altura comum | Após a quiescência, sem nó adulterado |

As invariantes do P2 continuam valendo e continuam sendo verificadas pela
auditoria do P2.

### 12.2 Contrato (Foundry)

| ID | Cenário | Verificação |
|---|---|---|
| TC-1 | Dois `bloquear` cuja soma passa do saldo | O segundo reverte; I-P3-1 |
| TC-2 | `bloquear` com assinatura de outra chave | Reverte |
| TC-3 | Mesmo `pedidoID` duas vezes | O segundo reverte |
| TC-4 | `estornar` antes do `bloquear` | `VETADO`; o `bloquear` atrasado reverte |
| TC-5 | `vincular` com soma diferente do valor | Reverte |
| TC-6 | `vincular` e `estornar` repetidos | Idempotentes; `estornar` sobre `VINCULADO` reverte |
| TC-7 | `concluir` antes da chegada e depois | Reverte; depois paga **todos** os motoristas na mesma transação |
| TC-8 | `cancelar` com 2 h, 30 min e 25 h de antecedência | Aceito com tardio; recusado; aceito sem tardio |
| TC-9 | `cancelarCarona` + `cancelarPorCarona` | 100% ao passageiro, tardio do motorista uma única vez |
| TC-10 | Avaliar sem viagem, antes de concluir, duas vezes, nota 0 ou 6 | Todos revertem |
| TC-11 | Registrar a mesma identidade com outro endereço | Reverte |
| TC-12 | Migrar sem a assinatura do usuário; com a assinatura | Reverte; depois a reputação continua no mesmo endereço |
| TC-13 | Emitir para usuário de outra empresa; conta que não é operadora | Revertem |
| TC-14 | Reaproveitar uma assinatura `TRANSFERIR` | Reverte pelo `nonce` |

### 12.3 Integração Go

Rodam no mesmo processo, com as três empresas da rede em memória do P2 e a
**cadeia simulada do go-ethereum** (`ethclient/simulated`) no lugar do Besu.

| ID | Cenário | Verificação |
|---|---|---|
| TL-1 | Hash de cada mensagem calculado em Go e pela função `digest...` do contrato | Iguais, para todos os tipos |
| TL-2 | Reserva com 3 empresas | `VINCULADO` com as 3 pernas; depois da chegada, 3 pagamentos; I-P3-2 |
| TL-3 | Reserva abortada por `SEM_ASSENTO` | Dinheiro devolvido; I-P3-2 |
| TL-4 | Gasto duplo pela interface: o mesmo passageiro, com saldo para uma reserva só, assina dois `BLOQUEAR` para itinerários diferentes e os dois são retransmitidos ao mesmo tempo (contornando a D35 com duas chamadas diretas ao ledger) | Um bloqueia, o outro reverte por saldo; I-P3-1 |
| TL-4b | Dois passageiros, cada um com saldo, disputando o último assento | Um confirma; o outro recebe o dinheiro de volta pelo `estornar` |
| TL-5 | Passageiro sem saldo | `SALDO_INSUFICIENTE`, nenhum `PREPARAR` enviado |
| TL-6 | Queda do coordenador depois do `bloquear` e antes de decidir | No replay, `LEDGER_ESTORNAR`; dinheiro devolvido |
| TL-7 | Queda depois de `DECISAO_CONFIRMAR` | Na volta, `vincular` entregue |
| TL-8 | `bloquear` que chega depois do `estornar` | `VETADO`, dinheiro intacto |
| TL-9 | Cancelamento pelo passageiro dentro e fora do prazo | Dinheiro e assentos de volta; ou `PRAZO_CANCELAMENTO_EXPIRADO` com nada alterado |
| TL-10 | Cancelamento de carona com reserva de outra empresa | Itinerário inteiro cancelado, 100% devolvido, tardio do motorista |
| TL-11 | Registro com chave nova para CPF já registrado; migração com a chave antiga | `IDENTIDADE_JA_REGISTRADA`; depois migra com a reputação intacta |
| TL-12 | Suíte do P2 no modo sem ledger | Passa sem alteração (D54) |

### 12.4 Rede (scripts com Docker)

| ID | Script | Verificação |
|---|---|---|
| TN-1 | `scripts/rede-derrubar.sh 1` | Blocos continuam com 3; operações de valor seguem |
| TN-2 | `scripts/rede-derrubar.sh 2` | Blocos param; `LEDGER_INDISPONIVEL`; religando um, voltam |
| TN-3 | `scripts/rede-religar.sh` | O nó religado alcança a altura dos demais |
| TN-4 | `scripts/adulterar.sh <no>` | A rede rejeita o histórico adulterado; o auditor aponta o nó |
| TN-5 | `scripts/demo-pagamento.sh` | Fluxo da seção 6.7 pelo Docker, com I-P3-1 a I-P3-3 pelo auditor |

---

## 13. Rede, contêineres e laboratório

### 13.1 Configuração da rede

- `rede/qbftConfigFile.json`: `chainId` 502, `blockperiodseconds` 2,
  `requesttimeoutseconds` 4, `zeroBaseFee`, contas pré-financiadas não são
  necessárias (gás gratuito).
- `rede/gerar.sh`: roda `besu operator generate-blockchain-config` em
  contêiner e produz a genesis e as 4 chaves de nó. **A genesis e as chaves
  ficam versionadas** para a demonstração (seção 15).
- Chaves das contas operadoras das empresas, do implantador e do auditor em
  `rede/contas/`, também versionadas para a demonstração.

### 13.2 Implantação do contrato

O implantador é uma conta fixa. Na cadeia nova, a primeira transação dela tem
`nonce` 0, e o endereço do contrato é determinístico
(`crypto.CreateAddress(implantador, 0)`). `cmd/vjimplantar` confere se já há
código nesse endereço e só implanta se não houver; imprime o endereço, que os
servidores recebem em `--contrato`.

### 13.3 Flags novas do servidor

| Flag | Exemplo | Uso |
|---|---|---|
| `--ledger` | `http://besu-vaijunto:8545,http://besu-consorcio:8545` | Nós do ledger, em ordem de preferência. Vazio = modo P2 (D54) |
| `--contrato` | `0x…` | Endereço do `Consorcio` |
| `--chave-empresa` | `/contas/vaijunto.key` | Chave da conta operadora |
| `--prazo-ledger` | `10s` | Espera máxima por um recibo |
| `--intervalo-conclusao` | `10s` | Tarefa da seção 6.6 |

### 13.4 Desenvolvimento numa máquina

O `docker-compose.yml` ganha 4 serviços Besu (`besu-vaijunto`,
`besu-rotacapixaba`, `besu-rotafluminense`, `besu-consorcio`), um serviço
`implantar` que roda uma vez e os servidores com `--ledger`. Cada nó tem o seu
diretório de dados em `estado/besu-<nome>/`.

### 13.5 Laboratório

Quatro máquinas. Nas três de empresa: `docker run` do Besu e `docker run` do
servidor (como no P2), com as portas 30303 (TCP e UDP), 8545, 9000 e 8080
liberadas. Na quarta, só o Besu e o auditor. O procedimento completo, a
checagem de relógio (seção 9.4) e os roteiros de queda e adulteração ficam no
`ROTEIRO_DEMONSTRACAO_4PC.md` (versão de ensaio em 1 PC só:
`ROTEIRO_DEMONSTRACAO_1PC.md`).

---

## 14. Fases e estado

Cada fase é um prompt próprio (`PROMPTS_P3.md`), numa sessão nova do Claude Code.

| Fase | Entregável | Critério de pronto | Quando | Estado |
|---|---|---|---|---|
| P3-0 | Rede Besu | 4 nós num compose; TN-1, TN-2, TN-3 à mão; adulteração decidida e roteirizada (D56, seção 9.3); tolerância de relógio anotada | 08/12 manhã | ✅ |
| P3-1 | Contrato | Seção 5 em Solidity; TC-1 a TC-14 passam com `forge test` | 08/12 tarde | ✅ |
| P3-2 | Ledger em Go | `carteira`, `ledger`, bindings, `vjimplantar`; TL-1 passa | 08/12 noite | ✅ |
| P3-3 | Pagamento e cancelamentos | Seções 6 e 7 no servidor; TL-2 a TL-10 e TL-12 passam | 09/12 manhã | ✅ |
| P3-4 | Clientes e protocolo v3 | Seção 11; carteira e reputação nos CLIs; TL-11 passa | 09/12 tarde | ✅ |
| P3-5 | Auditor e testes de rede | Seção 10; TN-1 a TN-5 em scripts | 09/12 fim de tarde | ✅ |
| P3-6 | Laboratório e documentação | Compose completo, `docker run` por máquina, README pelo barema, roteiro de demonstração | 09/12 noite | ✅ |
| — | Ensaio | Demonstração completa em 25 min | 10/12 manhã | ⬜ |

**Cortes, nesta ordem, se o tempo apertar:** `motorista_nota` na busca;
`DENUNCIAR` pelo CLI (fica só no contrato e nos testes); `transferir` pelo CLI;
`concluir` pelo auditor; migração pelo CLI (fica no contrato, nos testes e
explicada). **Nunca cortar:** gasto duplo, pagamento atômico, cancelamento pelo
contrato, avaliação assinada, auditor, queda e adulteração.

**Pendência da P3-4, resolvida na P3-6:** o fluxo dos dois CLIs foi verificado
à mão contra o `docker-compose.yml` único (4 nós Besu reais, contrato
implantado, 3 servidores com `--ledger`) — carteira, créditos, busca,
reserva de 3 pernas, conclusão automática e os 3 pagamentos, com saída
mostrada (seção 19). Pela ordem de cortes acima, `motorista_nota` na busca e
`DENUNCIAR` pelo CLI continuam fora — ficam só no contrato e nos testes de
contrato.

---

## 15. Limites e trabalho futuro

- **Chaves versionadas.** As chaves dos nós, dos operadores e do implantador
  ficam no repositório para a demonstração. Em produção, cada empresa geraria
  as suas e só publicaria o endereço.
- **Hash de CPF.** O espaço de CPFs é pequeno; com o sal conhecido, o hash pode
  ser revertido por força bruta. Um esquema com sal por usuário ou prova de
  conhecimento zero ficaria para trabalho futuro.
- **Perda de chave.** Quem perde o keystore perde o acesso aos créditos e não
  pode migrar. Recuperação social ou multiassinatura ficam fora do escopo.
- **Censura pela empresa.** A empresa pode se recusar a retransmitir mensagens
  do seu usuário (D48). Ela não consegue agir em nome dele, só atrasar. O
  cliente falar direto com um nó do ledger resolveria, mas fere a restrição de
  operar pela interface da própria empresa.
- **Ausência contestada.** O motorista registra a ausência sozinho; não há
  contestação pelo passageiro.
- **Tolerância a falhas.** 4 validadores toleram 1 falha; para 2, seriam 7.
- **Bloqueio residual.** O do 2PC continua (seção 9.6 do P2), agora com o
  dinheiro do pedido também preso enquanto o coordenador estiver fora.
- **Entrada e saída de empresas** e de validadores (o QBFT suporta votação de
  validadores; o contrato teria de suportar operadores dinâmicos).

---

## 16. Resultado da fase P3-0

Rede Besu (imagem `hyperledger/besu:26.11.3`) com QBFT e 4 validadores
(`vaijunto`, `rotacapixaba`, `rotafluminense`, `consorcio`), em
`docker-compose.ledger.yml`. Genesis e chaves gerados por `rede/gerar.sh`
(`besu operator generate-blockchain-config` em contêiner) e versionados em
`rede/genesis.json` e `rede/nos/<nome>/`. Dados de execução de cada nó em
`estado/besu-<nome>/`, fora do git, como os logs das empresas (D37).

### Pergunta 1 — queda e volta

Com `scripts/rede-altura.sh`, `scripts/rede-derrubar.sh` e
`scripts/rede-religar.sh`:

| Passo | Observado |
|---|---|
| 4 nós no ar | Mesma altura e mesmo hash nos 4 (`eth_getBlockByNumber`, `latest`) |
| Derruba 1 (`consorcio`) | Os 3 restantes continuam subindo a altura |
| Derruba o 2º (`rotafluminense`) | A altura para nos 2 restantes; confirmado parada por ~20s |
| Religa 1 (`consorcio`) | Volta a 3 validadores no ar, mas a produção de blocos **não recomeça de imediato** |
| Religa o 2º (`rotafluminense`) | Volta a 4; convergem na mesma altura e hash |

**Observação além do esperado pela seção 9.2:** depois de religar e voltar a 3
validadores (quórum suficiente, 3 de 4), a rede ficou mais de 1 minuto sem
produzir bloco antes de voltar a subir. A causa é o **backoff exponencial do
timeout de rodada do QBFT** (`requesttimeoutseconds`): durante a queda de 2
nós, cada tentativa de rodada falhou e dobrou o timeout da próxima; ao
religar, a rodada em curso ainda carrega esse timeout acumulado, e só depois
dele expirar uma nova rodada (com timeout menor) consegue reunir o quórum. A
rede se recupera sozinha, mas não instantaneamente — vale mencionar na
demonstração para não parecer que a rede travou.

### Pergunta 2 — adulteração (D56)

A candidata 1 da seção 9.3 funcionou dentro de poucos minutos, sem precisar da
candidata 2: `scripts/adulterar.sh <nome>` para o nó, exporta a cadeia,
altera um byte no meio do arquivo exportado, recria o diretório de dados e
tenta reimportar.

A rejeição aconteceu **na própria importação local**, antes de o nó sequer
tentar voltar à rede:

```
Invalid block header: Incorrect validators. Expected [...] but got [...]
Invalid block header: Parent hash 0x2c53... does not match supplied parent header 0xad7b...
java.lang.RuntimeException: Error importing block 34
```

A alteração mudou o cabeçalho de um bloco no meio da cadeia; o Besu recusou
tanto a lista de validadores quanto o encadeamento de hash (D56), e a
importação parou no primeiro bloco inválido. O nó ficou só com o prefixo
intacto da cadeia (anterior ao ponto adulterado). Ao religar
(`docker compose start`), ele sincronizou o resto da história verdadeira a
partir dos outros 3 e voltou a votar, sem nenhuma intervenção manual — nem
para a rejeição, nem para a recuperação.

### Pergunta 3 — tolerância de relógio

Confirmada no código-fonte do Besu (`besu-eth/besu`, repositório atual da
imagem oficial), em
`consensus/qbft/src/main/java/.../QbftBlockHeaderValidationRulesetFactory.java`:
a regra `new TimestampBoundedByFutureParameter(1)` rejeita qualquer bloco cujo
timestamp esteja mais de **1 segundo** adiantado em relação ao relógio do
validador que o avalia (`ethereum/core/.../TimestampBoundedByFutureParameter.java`).
É uma tolerância apertada: o NTP nas 4 máquinas do laboratório não é
opcional (seção 9.4).

### Pendência para a fase P3-6

`docker-compose.ledger.yml` ainda é separado do `docker-compose.yml` do P2,
como previsto (seção 13.4); a unificação e o roteiro de laboratório
(seção 13.5) ficam para a fase P3-6.

---

## 17. Resultado da fase P3-2

`internal/carteira` (keystore e as mensagens assinadas da seção 5.5),
`internal/ledger` (cliente com failover, envio protegido só na obtenção do
nonce, tradução das reversões por tabela e leituras) e `cmd/vjimplantar`
estão prontos. TL-1 passa, junto com um teste de fumaça do fluxo completo
(bloquear → vincular → avançar o tempo → concluir) e um teste de ponta a
ponta da tabela de reversões, todos sobre `ethclient/simulated`.
`cmd/vjimplantar` implantou de verdade na rede da fase P3-0
(`docker-compose.ledger.yml`) de forma idempotente, e uma leitura e uma
escrita pelo pacote `ledger` contra essa rede real funcionaram.

Três ajustes de build, nenhum deles uma decisão revista (D45 só pede "uma
versão compatível com o Go do Dockerfile", sem fixar qual):

- **Go 1.23 → 1.25 e go-ethereum v1.17.11.** A última versão do
  go-ethereum compatível com Go 1.23 é a linha v1.15.x; combinado ao plano
  aprovado no início da fase, `go.mod` e os dois Dockerfiles subiram para
  Go 1.25.
- **Otimizador do Foundry ligado.** Sem otimizador, o bytecode do
  `Consorcio` (D46: um só contrato, quatro módulos) passa de 34594 bytes,
  acima do limite do EIP-170 (24576); com `optimizer = true` e
  `optimizer_runs = 200`, cai para ~20,5–21 KB. Sem isso, o contrato não
  implanta nem na cadeia simulada nem no Besu real. Os 14 testes `forge
  test` (TC-1 a TC-14) continuam passando.
- **`evm_version = "berlin"` no Foundry.** `rede/genesis.json` só ativa
  forks até a Berlin (`"berlinBlock": 0`, sem `"londonBlock"` em diante). O
  solc 0.8.39, sem essa flag, gera `PUSH0` (Shanghai), que o Besu desta rede
  recusa (`Invalid opcode: 0x5f`) ao executar a implantação — só apareceu ao
  implantar de verdade, não na cadeia simulada do go-ethereum, que aceita
  qualquer opcode.

`rede/contas/` ganhou as chaves do implantador, das 3 operadoras e do
auditor (seção 13.1), geradas e versionadas nesta fase.

### Pendência fora do escopo desta fase

`go test -race ./...` mostrou duas falhas pré-existentes, sem relação com
este trabalho (nenhum arquivo de `internal/federacao`, `internal/transacao`
ou `testes` foi tocado nesta fase): `TestCaronas_CanceladaNaoSai` e
`TestTF8_EmpresaCaiAposRegistrarAviso` dependem de datas fixas nos fixtures
de teste (`2026-10-01` a `2026-11-06`) que já ficaram no passado em relação à
data de hoje. É uma bomba-relógio nos dados de teste do P2, não uma quebra
de D54; fica para quem decidir corrigir as datas dos fixtures.

---

## 18. Resultado da fase P3-5

`cmd/vjauditor` (os seis comandos da seção 10, com `--comparar`) e
`cmd/vjdemopagamento` (o TN-5, usado por `scripts/demo-pagamento.sh`) estão
prontos, com os novos tipos e leituras de que precisam em `internal/ledger`
(`cadeia.go`, `eventos.go`, `invariantes.go`): nenhum deles importa nada além
de `internal/ledger` e `internal/ledger/contrato` (D55).

`scripts/teste-rede.sh` roda TN-1 a TN-5 em sequência contra a rede real do
`docker-compose.ledger.yml` e imprime PASSOU em todos: altura continua com 3
validadores (TN-1); para com 2 e uma operação de valor expira com
`LEDGER_INDISPONIVEL` (TN-2); o validador religado alcança a altura dos
demais (TN-3); a importação do histórico adulterado é rejeitada pelo próprio
Besu, e o auditor mostra a tabela de alturas/hashes dos 4 nós logo depois
(TN-4); o fluxo de pagamento completo passa e I-P3-1 e I-P3-3 continuam
valendo depois dele (TN-5). `vjauditor itinerario` foi conferido com os 3
servidores de empresa fora do ar — só os 4 nós Besu, que é tudo que o
auditor conhece.

### Duas armadilhas encontradas nesta fase

- **O hash de um bloco QBFT do Besu não é recomputável em Go.**
  `types.Header.Hash()` do go-ethereum faz o hash RLP padrão do cabeçalho,
  mas a `extraData` de um bloco QBFT leva os selos dos validadores num
  formato que o go-ethereum genérico não entende; o hash recomputado
  localmente **não bate** com o hash real do bloco (confirmado comparando os
  dois contra a mesma altura). O comando `cadeia` por isso nunca chama
  `Header.Hash()`: lê o campo `"hash"` cru do `eth_getBlockByNumber`, pelo
  `*rpc.Client` por baixo do `ethclient.Client` — o mesmo valor que
  `scripts/rede-altura.sh` já lia por `curl`. `HeaderByNumber` continua
  usado, mas só para campos que vêm prontos do nó (o tempo do bloco, nunca o
  hash).
- **`ViagemCancelada` não carrega endereço nem valor.** Para o extrato de
  saldo (`saldo <endereco>`) incluir a devolução de uma viagem cancelada, o
  auditor cruza o evento (só tem `txIDHash`) com `pedidoDaViagem` e `pedidos`
  — os dois ainda leituras do ledger, nunca uma suposição fora dele (D55).
- **A auto-recuperação da seção 9.3 (D56) acontece rápido.** Depois de
  religado, o nó adulterado ressincroniza a história verdadeira por conta
  própria em poucos segundos a minutos (depende de quanto ele ficou atrás).
  `TN-4-auditor` por isso não exige que o `cadeia` ainda mostre o nó
  divergente no momento exato da consulta — o critério que importa, e que o
  script exige, é a rejeição da importação adulterada
  (`Error importing block N` no log do Besu); a tabela do `cadeia` logo
  depois é só a evidência visual para o telão, podendo já mostrar o nó
  ressincronizado.

### Pendência fora do escopo desta fase

As mesmas duas falhas pré-existentes da seção 17 (`TestCaronas_CanceladaNaoSai`,
`TestTF8_EmpresaCaiAposRegistrarAviso`) continuam, pelo mesmo motivo (datas
fixas nos fixtures do P2 que já ficaram no passado). Nenhum arquivo delas foi
tocado nesta fase.

---

## 19. Resultado da fase P3-6

`docker-compose.yml` passou a ser o único compose de desenvolvimento: 4 nós
Besu, o serviço `implantar` (idempotente, endereço do contrato fixo por
`nonce` 0 do implantador) e as três empresas já com `--ledger` e
`--contrato`. `docker-compose.ledger.yml` foi removido — a unificação
prevista na seção 13.4 não deixou nada para ele cobrir. `scripts/lab-subir.sh`
e `rede/lab.env` cobrem a seção 13.5: cada máquina do laboratório sobe o seu
nó Besu, implanta o contrato (se ainda não implantado) e sobe o servidor (ou,
na máquina do consórcio, só o Besu) com um `docker run` só, resolvendo os
nomes `besu-<empresa>` do `static-nodes.json` para os IPs reais por
`--add-host`.

O critério de pronto foi cumprido de ponta a ponta, à mão, contra o
`docker-compose.yml` do zero (`estado/` limpo): carteira criada e registrada
para os três motoristas da semente, créditos emitidos, busca
Salvador → Petrópolis, reserva assinada (`BLOQUEAR` no ledger antes da
votação do 2PC), conclusão automática pelo `--intervalo-conclusao` e os 3
pagamentos no mesmo bloco, confirmados pelo `vjauditor`.

`scripts/lab-subir.sh vaijunto` foi rodado de verdade nesta máquina, com as
4 variáveis de `rede/lab.env` apontando para o IP real dela (não
`127.0.0.1`: um contêiner não alcança a loopback do host por esse endereço,
só pelo IP de rede). O nó Besu sobe, a espera da porta 8545 funciona, e o
`vjimplantar` conecta e envia a transação de implantação — mas o recibo
nunca chega, porque com um só dos "4" validadores de fato no ar, o QBFT
nunca fecha o quórum de 3. Isso **confirma o comando**, não um defeito: uma
simulação de 4 máquinas inteira em uma só exigiria 4 processos Besu
publicando a mesma porta 8545 em interfaces distintas, o que o script não
faz (nem deveria — ele é para 4 máquinas reais, uma porta por interface
física). A implantação e o fluxo completo **com quórum real** já estavam
comprovados pelo `docker-compose.yml` (mesmas flags, para os 4 nós), que é
o que o critério de pronto exigiu. Um bug real apareceu nesse teste e foi
corrigido: a imagem `vaijunto-cliente` usada estava desatualizada (sem
`/bin/vjimplantar`, de uma `docker build` anterior à fase P3-2) —
reforça, no `README.md` e no `ROTEIRO_DEMONSTRACAO.md`, a necessidade de
reconstruir as imagens antes de qualquer sessão de laboratório.

### A bomba-relógio da semente, desarmada

As duas falhas pré-existentes citadas nas seções 17 e 18
(`TestCaronas_CanceladaNaoSai`, `TestTF8_EmpresaCaiAposRegistrarAviso`) eram
a mesma causa, antecipada desde o P2: datas fixas de teste que ficaram no
passado. Nesta fase, a semente das três empresas (`dados/*/caronas.json`) e
os fixtures que a validam ou a espelham
(`internal/dominio/sementes_test.go`, `internal/federacao/caronas_test.go`,
`testes/busca_test.go`, `testes/coordenador_test.go`) foram deslocados de
**2026** para **2027**, mantendo rota, preço e estrutura — só as datas
mudaram. As duas suítes voltaram a passar, e o cenário de demonstração
(seção 12.2) segue valendo com a mesma viagem e o mesmo preço de sempre
(R$ 430,00).

Isso **não resolve** a bomba-relógio, só a adia: a semente volta a ficar no
passado em 2027. O `ROTEIRO_DEMONSTRACAO.md` (seção 0.4) documenta, à parte,
como ajustar os horários de uma reserva específica para a data real da
apresentação, sem depender de editar `dados/*/caronas.json` de novo a cada
vez — é o mecanismo que deveria ser usado dali para a frente, e não outro
deslocamento do ano da semente.

### Uma armadilha de ambiente encontrada nesta fase

- **Diretório de volume criado como `root` antes do primeiro boot.** Com
  `estado/` limpo, o Docker cria o alvo de um bind mount que ainda não
  existe como `root`, antes mesmo do contêiner rodar — e o servidor, que
  roda como `${UID}:${GID}`, não consegue escrever nele. A seção "Subindo o
  consórcio" do `README.md` por isso pede `mkdir -p estado/<empresa>` e
  `estado/besu-<empresa>` antes do primeiro `docker compose up` com
  `estado/` limpo; não é uma falha do compose, é como o Docker sempre tratou
  bind mounts para diretórios inexistentes.
- **Carteiras de cliente em diretório sem ponto quebravam `go build ./...`
  do host.** Um contêiner cliente sem `--user` cria `./carteiras/` como
  `root`; isso não afeta o Docker (resolvido com `.dockerignore`), mas o
  `go build ./...`/`go vet ./...` do host tentava entrar no diretório e
  falhava com permissão negada. A correção foi mover o volume para
  `./.carteiras`: as ferramentas Go pulam qualquer diretório com `.` no
  nome, então o problema não volta mesmo que o diretório nasça `root` de
  novo.

### Pendência fora do escopo desta fase

- **Consulta de eventos num nó Besu de vida longa.** Um nó que já acumulou
  muitos blocos pode recusar uma consulta de eventos do `vjauditor` com
  "Requested range exceeds maximum RPC range limit" — limite padrão do
  próprio Besu, não do código deste projeto. Não apareceu durante a
  demonstração (rede nova, poucos blocos) nem nos testes desta fase; ficou
  registrado no `README.md` como limite conhecido, caso o laboratório fique
  no ar por muitas horas antes da apresentação.
