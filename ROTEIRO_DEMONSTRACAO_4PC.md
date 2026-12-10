# Roteiro de demonstração — 4 PCs (laboratório) — VAIJUNTO, Problema 3

Documento **operacional**: encena, na ordem certa, os 11 itens do barema
(`PROJETO_P3.md`, seção 2.2), de modo que cada um apareça na tela dentro dos
**20 minutos** da apresentação real, no laboratório de 4 máquinas. A
explicação teórica fica no `PROJETO_P3.md`; aqui só os comandos e o que deve
aparecer depois de cada um. Para ensaiar sozinho antes, em 1 PC só, use
`ROTEIRO_DEMONSTRACAO_1PC.md` — os itens do barema e o texto de cada passo
são os mesmos; só mudam os scripts de rede e a preparação.

Convenção: `$` é comando do host (fora de contêiner); `>` é a opção digitada
num menu interativo (`passageiro`/`motorista`). Saídas são resumidas — o que
importa é o trecho citado, não a linha inteira.

### Em qual máquina, em qual janela

Em cada uma das 4 máquinas, abra **2 janelas**: uma fica ocupada pelo
`lab-subir.sh` (o servidor roda em primeiro plano — D, a do consórcio, só
sobe o nó Besu); a outra fica livre para os comandos abaixo.

| Máquina | Empresa | Janela ocupada (servidor) | Janela livre, usada para |
|---|---|---|---|
| **A** | vaijunto | `lab-subir.sh vaijunto` | cliente `passageiro`/`motorista` desta empresa |
| **B** | rotacapixaba | `lab-subir.sh rotacapixaba` | idem |
| **C** | rotafluminense | `lab-subir.sh rotafluminense` | idem |
| **D** | consórcio | `lab-subir.sh consorcio` | `vjauditor`, `lab-altura.sh`, `go test`, `forge test` |

Regra para os scripts de queda/religamento/adulteração
(`lab-derrubar.sh`/`lab-religar.sh`/`lab-adulterar.sh <nome>`): eles agem
sobre contêineres **locais** (`docker stop/run`), então só funcionam
digitados **na própria máquina daquela empresa** — `lab-derrubar.sh
rotacapixaba` na máquina B, `lab-derrubar.sh consorcio` na máquina D, etc.
Já `lab-altura.sh`, `vjauditor`, `go test` e `forge test` não dependem de
onde rodam (leem os IPs de `rede/lab.env`, ou nem tocam na rede) — por
convenção, rode-os na janela livre da **máquina D**, que não faz parte de
nenhuma empresa.

### Login e senha dos usuários da semente usados neste roteiro

A senha de sessão (como no P2) é fixa na semente, abaixo. A **senha da
carteira** é outra coisa — você escolhe ao criar (seção 0.3); para não ter
que decorar nada extra, use a mesma convenção da sessão: `1234` para quem
loga como motorista, `abcd` para quem loga como passageiro.

| Usuário | Empresa (máquina) | Perfil | Login/senha de sessão | Usado em |
|---|---|---|---|---|
| `joao` | vaijunto (A) | motorista | `joao` / `1234` | 0.3, 0.4, item 5, item 7 |
| `beatriz` | rotacapixaba (B) | motorista | `beatriz` / `1234` | 0.3, 0.4, item 5 |
| `marcos` | rotafluminense (C) | motorista | `marcos` / `1234` | 0.3, 0.4, item 5 |
| `joao` (rotacapixaba) | rotacapixaba (B) | motorista | `joao` / `1234` | item 7 (sem carteira própria — importa a de `joao` da vaijunto) |
| `maria` | vaijunto (A) | passageiro | `maria` / `abcd` | 0.3 (créditos), 0.4, item 5 |
| `pedro` | vaijunto (A) | passageiro | `pedro` / `abcd` | item 6 (reserva e cancela) |

---

## Parte 0 — preparação (antes de contar os 20 minutos)

A única etapa que toma tempo sozinha, sem depender de você acertar um
horário, é a reserva do item 5 (pagamento): ela tem 3 pernas, e a folga
mínima entre elas (`MARGEM_BALDEACAO`, 30 min) soma mais de uma hora até a
conclusão. Em vez de calcular esse tempo a partir de quando a apresentação
vai começar, a seção 0.4 calcula os horários a partir de **agora** (o
momento em que você rodar o bloco, em qualquer máquina de empresa) — rode-a
a qualquer momento da preparação, e **só avance para a Parte 1 depois de
confirmar pelo auditor que a reserva já concluiu** (seção 0.4). Se demorar
mais do que o previsto, você só espera mais um pouco e confere de novo; nada
na demonstração depende de você executar algo num instante exato. O resto da
preparação (subir a rede, implantar o contrato, registrar carteiras, emitir
créditos) é o trabalho de qualquer boot normal, feito com antecedência.

### 0.0 Restaurar o ponto de partida (em cada uma das 4 máquinas)

Antes de cada ensaio ou da apresentação, em **cada** máquina, para não
acumular estado da sessão anterior (chain data do Besu, WAL, carteiras, e a
mutação da semente da seção 0.4 — não há diretório compartilhado entre as 4
máquinas, então o reset é local a cada uma):

```bash
scripts/demo-resetar.sh lab vaijunto          # na máquina A
scripts/demo-resetar.sh lab rotacapixaba      # na máquina B
scripts/demo-resetar.sh lab rotafluminense    # na máquina C
scripts/demo-resetar.sh lab consorcio         # na máquina D
```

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

**Nas 4 máquinas**, janela ocupada (vai ficar em primeiro plano):

```bash
# em cada máquina, uma vez: monta as imagens (seção 0.3 do ROTEIRO do P2, igual aqui)
docker build -f Dockerfile.servidor -t vaijunto-servidor .
docker build -f Dockerfile.cliente  -t vaijunto-cliente  .

$EDITOR rede/lab.env   # os 4 IPs reais, o mesmo conteúdo nas 4 máquinas
```

Depois, na mesma janela ocupada de cada máquina — **primeiro a máquina D**,
para o `besu-consorcio` estar de pé quando os outros 3 o procurarem, depois
A, B, C:

```bash
scripts/lab-subir.sh consorcio      # máquina D, fica em primeiro plano
scripts/lab-subir.sh vaijunto       # máquina A, fica em primeiro plano
scripts/lab-subir.sh rotacapixaba   # máquina B, fica em primeiro plano
scripts/lab-subir.sh rotafluminense # máquina C, fica em primeiro plano
```

Cada `lab-subir.sh` sobe o nó Besu local, espera a porta 8545 responder,
implanta o contrato (idempotente — só a primeira chamada faz algo) e sobe o
servidor em primeiro plano, já com `--ledger`. Confira a altura dos 4 nós,
na **janela livre da máquina D**:

```bash
scripts/lab-altura.sh
```

### 0.3 Carteiras e créditos

Na **janela livre de cada máquina de empresa** (A, B e C), registre a
carteira do motorista daquela empresa que vamos usar (D50: sem carteira, a
perna dele vota NÃO):

```
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/motorista --empresa=<nome>
# máquina A: --empresa=vaijunto,       joao/1234    — criar carteira (senha 1234), registrar
# máquina B: --empresa=rotacapixaba,   beatriz/1234 — criar carteira (senha 1234), registrar
# máquina C: --empresa=rotafluminense, marcos/1234  — criar carteira (senha 1234), registrar
```

`joao` (rotacapixaba) e `joao` (vaijunto) são contas locais independentes
que, de propósito, compartilham usuário, senha e o mesmo CPF fictício — a
mesma pessoa cadastrada nas duas empresas. É por isso que `joao` (rotacapixaba)
**não** entra aqui: o contrato recusa uma segunda carteira nova para uma
identidade já registrada (`IDENTIDADE_JA_REGISTRADA`). `joao` (rotacapixaba)
só aparece no item 7, importando o keystore de `joao` (vaijunto). Use
`beatriz` (também de rotacapixaba, CPF próprio) no trecho do meio da carona
do item 5.

Na **janela livre da máquina A**, emita créditos para `maria`:

```
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/passageiro --empresa=vaijunto
# maria/abcd — criar carteira (senha abcd), registrar, "comprar créditos"
# até R$ 500,00 — mais que o suficiente para a reserva de R$ 430,00
```

### 0.4 A reserva do item 5, concluída na preparação (sem horário exato)

Os horários das 3 pernas são calculados a partir de **agora** — o instante
em que você rodar este bloco, não um horário futuro que você precise
acertar. A última chegada cai uns 75 minutos depois de agora (3 pernas de 5
min, separadas pela `MARGEM_BALDEACAO` de 30 min); pode rodar este bloco em
qualquer momento da preparação, inclusive de novo, se precisar refazer. Rode
cada bloco `jq` abaixo **na máquina da empresa correspondente** (o `jq` edita
o arquivo local daquela máquina) — cada uma calcula a própria "agora"
independentemente, e como os relógios estão sincronizados por NTP e você só
passa de uma máquina para a outra andando, a folga entre pernas só aumenta
em relação aos 30 minutos mínimos, nunca diminui:

**Máquina A** (vaijunto — perna de Salvador a Vitória da Conquista):

```bash
AGORA="$(date +%Y-%m-%dT%H:%M:%S%:z)"
fuso() { TZ=America/Bahia date -d "$1" +"%Y-%m-%dT%H:%M:%S%:z"; }
P1=$(fuso "$AGORA + 0 minutes"); C1=$(fuso "$AGORA + 5 minutes")

jq --arg p "$P1" --arg c "$C1" '. + [{"id":"vaijunto:car-demo","motorista":"joao",
  "rota":["Salvador","Vitória da Conquista"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[9500]}]' \
  dados/vaijunto/caronas.json > /tmp/vj.json && mv /tmp/vj.json dados/vaijunto/caronas.json
```

**Máquina B** (rotacapixaba — perna de Vitória da Conquista a Cachoeiro de
Itapemirim; pelo menos 30 min depois de ter feito a de A):

```bash
AGORA="$(date +%Y-%m-%dT%H:%M:%S%:z)"
fuso() { TZ=America/Bahia date -d "$1" +"%Y-%m-%dT%H:%M:%S%:z"; }
P2=$(fuso "$AGORA + 35 minutes"); C2=$(fuso "$AGORA + 40 minutes")

jq --arg p "$P2" --arg c "$C2" '. + [{"id":"rotacapixaba:car-demo","motorista":"beatriz",
  "rota":["Vitória da Conquista","Cachoeiro de Itapemirim"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[21500]}]' \
  dados/rotacapixaba/caronas.json > /tmp/rc.json && mv /tmp/rc.json dados/rotacapixaba/caronas.json
```

**Máquina C** (rotafluminense — perna de Cachoeiro de Itapemirim a
Petrópolis; pelo menos 30 min depois de ter feito a de B):

```bash
AGORA="$(date +%Y-%m-%dT%H:%M:%S%:z)"
fuso() { TZ=America/Bahia date -d "$1" +"%Y-%m-%dT%H:%M:%S%:z"; }
P3=$(fuso "$AGORA + 70 minutes"); C3=$(fuso "$AGORA + 75 minutes")

jq --arg p "$P3" --arg c "$C3" '. + [{"id":"rotafluminense:car-demo","motorista":"marcos",
  "rota":["Cachoeiro de Itapemirim","Petrópolis"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[12000]}]' \
  dados/rotafluminense/caronas.json > /tmp/rf.json && mv /tmp/rf.json dados/rotafluminense/caronas.json
```

Isso só funciona se os servidores ainda não leram a semente: edite os 3
arquivos **antes** de `lab-subir.sh`, ou reinicie o servidor daquela empresa
depois de editar (D37: a semente é recarregada em todo boot — Ctrl-C no
terminal de `lab-subir.sh` daquela máquina e rode o comando de novo; o
`vjimplantar` é idempotente, então repeti-lo não tem efeito). Feito isso,
em cada máquina, restaure o arquivo daquela empresa no disco — o servidor
já carregou a semente mutada e não a relê até o próximo boot (D37), então
isso não afeta nada do que está no ar, mas evita que `go test` (item 10, no
roteiro de 1 PC) falhe mais tarde comparando a semente com o fixture. **Em
cada máquina** (A, B, C), na janela livre, depois do `jq` daquela máquina:

```bash
git checkout -- dados/<empresa-desta-máquina>/caronas.json
```

Na **janela livre da máquina A**, com o servidor já no ar e a carteira de
`maria` com saldo, reserve **Salvador → Petrópolis** pelo CLI do
passageiro:

```
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/passageiro --empresa=vaijunto
# maria/abcd — buscar e reservar Salvador -> Petrópolis, o mesmo preço da
# semente (R$ 430,00)
```

Não cancele, não conclua: o `--intervalo-conclusao` (10 s, padrão) conclui
a viagem sozinho quando `C3` passar.

**Antes de abrir a Parte 1**, confirme que já concluiu — na **janela livre
da máquina D**, repita até aparecer:

```bash
vjauditor --nos http://<ip-consorcio>:8545 itinerario <txID>   # repita a cada ~1 min
```

**O que precisa aparecer:** `CONCLUIDO`, com os **3 eventos `Pago`**. Se
ainda não apareceu, não é um problema: espere mais um pouco (o relógio real
decide, não um horário que você precisou calcular certo) e confira de novo.
Só comece a contar os 20 minutos da Parte 1 depois disso — no item 5 você
vai só **mostrar** o resultado já pronto, sem precisar esperar nada ao vivo.

> `scripts/demo-resetar.sh lab <nome>` (seção 0.0) desfaz esta edição
> (`git checkout -- dados/<nome>/caronas.json`) para o próximo ensaio — rode
> antes de editar de novo.

### 0.5 O que deixar aberto na tela

- Nas 4 máquinas, a janela ocupada com o log do servidor (padrão ligado)
  visível — é por ele que o 2PC e a chamada ao ledger aparecem.
- Na janela livre da máquina D: `scripts/lab-altura.sh` pronto para
  repetir, e o `vjauditor` pronto, apontado para os 4 nós.
- Para o item 6, você vai precisar da janela livre da máquina A como
  `pedro`/`abcd` e da janela livre de uma das outras como o motorista que
  publicar a carona.
- **O keystore de `joao`** (`.carteiras/carteiras/vaijunto-joao.json`, na
  máquina A) copiado para a máquina B — não há disco compartilhado entre as
  4 máquinas (seção 13.5 do `PROJETO_P3.md`), e o item 7 precisa dele ali
  para a migração de `joao` (rotacapixaba) (um pendrive ou `scp` entre as
  duas resolve).

---

## Parte 1 — demonstração (20 minutos)

### Minuto 0–1 · Item 1 — Arquitetura e plataforma

Mostre o diagrama do `README.md` e aponte, ao vivo, as 4 máquinas: cada
empresa com o seu servidor e o seu nó Besu; o consórcio só com o nó e o
auditor. Nenhum banco de dados — o estado de dinheiro é só o ledger.

**Janela livre da máquina D:**

```bash
scripts/lab-altura.sh
```

**O que aparece:** 4 nós, mesma altura, mesmo hash do último bloco.

### Minuto 1–4 · Item 2 — Consenso e disponibilidade

**Janela livre da máquina B** (`lab-derrubar.sh` age localmente):

```bash
scripts/lab-derrubar.sh rotacapixaba    # derruba 1 dos 4 validadores
```

**Janela livre da máquina D:**

```bash
scripts/lab-altura.sh                   # a altura continua subindo com 3
```

Na **janela livre da máquina A**, peça ao passageiro (CLI, `maria`/`abcd`)
para comprar mais créditos — uma operação de valor que depende do ledger —
e mostre que ela continua funcionando. Em seguida, na **janela livre da
máquina D** (`lab-derrubar.sh consorcio` age localmente nela):

```bash
scripts/lab-derrubar.sh consorcio       # 2 dos 4 fora: o consenso para
scripts/lab-altura.sh                   # a altura não sobe mais em nenhum nó
```

De volta à **máquina A**, tente comprar créditos de novo: a operação espera
o prazo do ledger e volta com `LEDGER_INDISPONIVEL`. Religue os dois — cada
`lab-religar.sh` na sua própria máquina:

```bash
scripts/lab-religar.sh consorcio        # janela livre da máquina D
scripts/lab-religar.sh rotacapixaba     # janela livre da máquina B
```

**Janela livre da máquina D:**

```bash
scripts/lab-altura.sh                   # os dois alcançam a altura dos outros
```

**O que aparece:** com 1 fora, a rede segue; com 2 fora, nada de valor é
aceito; ao religar, sincronia sem intervenção manual.

### Minuto 4–6 · Item 3 — Imutabilidade e adulteração

**Janela livre da máquina C** (`lab-adulterar.sh` age localmente nela):

```bash
scripts/lab-adulterar.sh rotafluminense
```

**O que aparece, na própria saída do script:** o Besu **recusa** a
importação da cadeia adulterada (`Invalid block header: A commit seal did
not recover to an address`, depois `Error importing block N`) — a
adulteração nunca chega a ser aceita como histórico válido, nem por um
instante. É essa recusa, impressa no terminal, a evidência do item 3, não
uma divergência depois: o script já religa o nó ao final com o diretório de
dados zerado, e ele **resincroniza honestamente** com os outros 3 em
segundos (confirme com `scripts/lab-altura.sh` — ele some do "sem resposta"
e reaparece já na mesma altura e hash dos demais, sem nunca ter rodado com
dado falso).

**Janela livre da máquina D:**

```bash
scripts/lab-altura.sh
vjauditor --nos http://<ip-rotafluminense>:8545 cadeia
```

**O que aparece:** `rotafluminense` de volta, convergido com os outros 3 —
a rede "curou" a tentativa de adulteração em vez de carregá-la.

### Minuto 6–8 · Item 4 — Moeda e gasto duplo (TC-1/TL-4)

O cliente oficial não deixa reproduzir isto ao vivo por duas janelas: há uma
trava por passageiro ("Você já tem uma reserva em andamento") que impede
duas requisições concorrentes da mesma pessoa — de propósito (D35). O
próprio `TestTL4_GastoDuploPelaInterface` contorna essa trava chamando o
ledger direto, duas vezes, para provar a garantia **no contrato**, que é
onde ela importa. Mostre isso com o teste Foundry equivalente (roda na sua
máquina, não depende do laboratório). Pode rodar em **qualquer uma das 4
máquinas** (ou na sua, se o repositório estiver clonado nela também); por
convenção, **janela livre da máquina D**:

```bash
cd contratos && forge test --match-test test_TC1_GastoDuploReverteOSegundo -vv; cd ..
```

**O que aparece:** o mesmo passageiro assina dois `BLOQUEAR` para pedidos
diferentes, com saldo para um só; o primeiro bloqueia, o segundo reverte por
saldo insuficiente — nunca os dois.

### Minuto 8–11 · Item 5 — Pagamento do itinerário

A reserva de Salvador → Petrópolis (seção 0.4) já foi concluída
automaticamente na preparação — não é preciso esperar nada ao vivo. Mostre,
pelo auditor, o resultado — **janela livre da máquina D**:

```bash
vjauditor --nos http://<ip-consorcio>:8545 itinerario <txID>
```

**O que aparece:** a viagem `CONCLUIDO`, com **3 eventos `Pago`** — um por
motorista (joao, beatriz, marcos) — no mesmo bloco, disparados pelo
`concluir` da tarefa periódica (`--intervalo-conclusao`) enquanto você
preparava os itens anteriores.

### Minuto 11–13 · Item 6 — Regras de cancelamento (TC-8)

Duas reservas curtas, criadas e canceladas ao vivo. **Importante:** a regra
de antecedência (`antecedenciaCancelamento`) só vale para o **passageiro**
cancelando a própria reserva (`Cancelar reserva`, no CLI do passageiro) —
`cancelarCarona` (o motorista cancelando a carona inteira) nunca é recusado,
só pode gerar `CancelamentoTardio` contra o motorista. Os dois casos abaixo
são do lado do passageiro. (A reserva da semente de 2027, com partida sempre
a mais de um ano de distância, já demonstraria sozinha o caso "aceito sem
tardio".)

**Janela livre da máquina A**, login `joao`/`1234`: publique uma carona de
partida em **+2 h** a partir de agora. Na mesma janela, troque para
`pedro`/`abcd` (fecha a sessão de `joao`, abre de novo — D15): reserve-a;
depois, "Cancelar reserva" → confirme (s):

**O que aparece:** aceito, saldo devolvido (menos de 24h de antecedência,
mais de 1h — sem `CancelamentoTardio`, porque ainda está fora da
`janelaTardia`).

De volta a `joao`, publique outra carona, com partida em **+30 min**;
trocando para `pedro`, reserve-a; tente "Cancelar reserva" de novo:

**O que aparece:** `Fora do prazo de cancelamento.` (menos de 1h de
antecedência — `antecedenciaCancelamento`, 1h por padrão). Nenhum saldo
muda. Confira a lista de reservas antes de escolher o índice: se o
passageiro tiver mais de uma reserva ativa, o número errado cancela a
reserva errada.

### Minuto 13–15 · Item 7 — Reputação

**Janela livre da máquina A**, login `maria`/`abcd`: avalie o motorista
`joao` (vaijunto) da viagem já concluída (item 5). Em seguida, migre a
identidade de `joao` para a rotacapixaba, fazendo login lá com a conta local
que também se chama `joao`:

**Janela livre da máquina B**, login `joao`/`1234` (ainda sem carteira —
não a criamos na seção 0.3, de propósito): opção "importar keystore
existente", caminho do keystore de `joao` já copiado para esta máquina
(seção 0.5), com a senha da carteira de `joao` (vaijunto) (`1234`) — D53/8.1. O
endereço final é o mesmo de `joao`.

**Janela livre da máquina D:**

```bash
vjauditor --nos http://<ip-consorcio>:8545 usuario <endereco-de-joao>
```

**O que aparece:** reputação (nota, ausências, cancelamentos tardios) e
histórico de registros contínuos no mesmo endereço, antes e depois da
migração.

### Minuto 15–17 · Item 8 — Identidade e assinatura (TC-2)

Mostre que o servidor nunca tem a chave do usuário: o teste `test_TC2`
assina um `BLOQUEAR` com a chave **errada** e chama o contrato direto. Roda
na sua máquina (não depende do laboratório). **Janela livre da máquina D**:

```bash
cd contratos && forge test --match-test test_TC2_BloquearComAssinaturaErradaReverte -vv; cd ..
```

**O que aparece:** o contrato reverte por assinatura inválida —
`ecrecover` não devolve o `msg.sender` esperado. Reforce verbalmente: o
servidor só retransmite; sem a chave do usuário, não há como forjar isso por
dentro.

### Minuto 17–18 · Item 9 — Auditoria

Nas janelas ocupadas das máquinas A, B e C, pare o processo do servidor
(Ctrl-C). Na **janela livre da máquina D**:

```bash
vjauditor --nos http://<ip-consorcio>:8545 itinerario <txID>
vjauditor --nos http://<ip-consorcio>:8545 invariantes
```

**O que aparece:** o auditor continua respondendo com os 3 servidores de
empresa fora do ar — ele só fala com o nó Besu do consórcio, nunca com uma
empresa. Religue os 3 servidores (`scripts/lab-subir.sh <nome>` de novo em
cada máquina) antes do item seguinte.

### Minuto 18–20 · Itens 10 e 11 — Testes e emulação

**Janela livre da máquina D:**

```bash
cd contratos && forge test -vv | tail -20; cd ..
go test -race ./... 2>&1 | tail -15
```

Como a máquina D nunca editou `dados/*.json` (só A, B e C editaram, cada
uma o seu, na seção 0.4), este `go test` já roda limpo nela. Se preferir
rodar numa das máquinas A/B/C em vez de D, confirme antes que ela já
restaurou o seu `dados/<empresa>/caronas.json` (`git checkout`, seção 0.4)
— senão `internal/dominio` falha comparando a semente com o fixture do
git.

Encerre apontando de volta para as 4 máquinas já no ar desde a Parte 0: é a
prova de que os `docker run` do laboratório (item 11) são os mesmos que
sustentaram a demonstração inteira, não um ambiente trocado na hora.

---

## Scripts de queda e adulteração (referência rápida — laboratório de 4 máquinas)

| Script | Efeito |
|---|---|
| `scripts/lab-derrubar.sh <nome>` | Para o validador desta máquina (`docker stop besu-<nome>`) |
| `scripts/lab-religar.sh <nome>` | Religa; ele sincroniza com os pares |
| `scripts/lab-altura.sh` | Altura e hash do último bloco dos 4 nós, pelos IPs de `rede/lab.env` |
| `scripts/lab-adulterar.sh <nome>` | Exporta a cadeia do nó, altera um byte num bloco antigo, recria o diretório de dados e importa o arquivo adulterado — o Besu recusa a importação antes mesmo do nó voltar à rede |
| `scripts/demo-resetar.sh lab <nome>` | Restaura esta máquina para o ponto de partida, antes do próximo ensaio |

`<nome>` é `vaijunto`, `rotacapixaba`, `rotafluminense` ou `consorcio`.

Os itens 4 e 8 não dependem do laboratório — rodam em `contratos/` na sua
própria máquina: `forge test --match-test test_TC1_GastoDuploReverteOSegundo
-vv` e `forge test --match-test test_TC2_BloquearComAssinaturaErradaReverte
-vv`.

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
segura: **para de progredir**, em vez de aceitar histórico incorreto.
