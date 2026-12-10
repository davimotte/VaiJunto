# Roteiro de demonstração — 1 PC (ensaio) — VAIJUNTO, Problema 3

Documento **operacional**, para ensaiar sozinho num único PC o que a
apresentação real (4 máquinas) vai encenar. Versão paralela:
`ROTEIRO_DEMONSTRACAO_4PC.md`, que é a que vale no dia. Os itens do barema, a
numeração de tempo e o texto de cada passo são os mesmos nos dois arquivos —
aqui só muda a preparação (um `docker compose` só, sem IPs reais) e os scripts
de queda/religamento/adulteração, que neste ambiente agem sobre os serviços
do `docker-compose.yml`.

Convenção: `$` é comando do host (fora de contêiner); `>` é a opção digitada
num menu interativo (`passageiro`/`motorista`). Saídas são resumidas — o que
importa é o trecho citado, não a linha inteira.

### Terminais — abra estes 4, todos na raiz do repo (`~/dev/VaiJunto`)

Cada bloco de comando abaixo diz em qual destes terminais ele entra. Nenhum
é dentro de contêiner: `docker compose run --rm ...` já abre e fecha o
contêiner por você.

| Terminal | Para quê |
|---|---|
| **T1 — comandos** | Scripts (`rede-*.sh`, `adulterar.sh`, `demo-resetar.sh`), `docker compose up/restart/stop/start`, `jq`, `git checkout`, `go test`, `forge test`, `vjauditor` (consultas isoladas). É o terminal "principal" — a maioria dos comandos do roteiro vai aqui. |
| **T2 — logs** | `docker compose logs -f vaijunto rotacapixaba rotafluminense`, aberto uma vez na seção 0.5 e deixado rodando até o fim. |
| **T3 — passageiro** | `docker compose run --rm passageiro`. Cada login é uma conexão nova (D15): feche (`opção sair`, ou Ctrl-C) e rode o comando de novo para logar como outro passageiro. |
| **T4 — motorista** | `docker compose run --rm motorista`, pela mesma regra do T3. |

### Login e senha dos usuários da semente usados neste roteiro

A senha de sessão (como no P2) é fixa na semente, abaixo. A **senha da
carteira** é outra coisa — você escolhe ao criar (seção 0.3); para não ter
que decorar nada extra, use a mesma convenção da sessão: `1234` para quem
loga como motorista, `abcd` para quem loga como passageiro.

| Usuário | Empresa | Perfil | Login/senha de sessão | Usado em |
|---|---|---|---|---|
| `joao` | vaijunto | motorista | `joao` / `1234` | 0.3, 0.4, item 5, item 7 |
| `beatriz` | rotacapixaba | motorista | `beatriz` / `1234` | 0.3, 0.4, item 5 |
| `marcos` | rotafluminense | motorista | `marcos` / `1234` | 0.3, 0.4, item 5 |
| `joao` (rotacapixaba) | rotacapixaba | motorista | `joao` / `1234` | item 7 (sem carteira própria — importa a de `joao` da vaijunto) |
| `maria` | vaijunto | passageiro | `maria` / `abcd` | 0.3 (créditos), 0.4, item 5 |
| `pedro` | vaijunto | passageiro | `pedro` / `abcd` | item 6 (reserva e cancela) |

---

## Parte 0 — preparação (antes de contar os 20 minutos)

A única etapa que toma tempo sozinha, sem depender de você acertar um
horário, é a reserva do item 5 (pagamento): ela tem 3 pernas, e a folga
mínima entre elas (`MARGEM_BALDEACAO`, 30 min) soma mais de uma hora até a
conclusão. Em vez de calcular esse tempo a partir de quando a Parte 1 vai
começar, a seção 0.4 calcula os horários a partir de **agora** (o momento em
que você rodar o bloco) — rode-a a qualquer momento da preparação, e **só
avance para a Parte 1 depois de confirmar pelo auditor que a reserva já
concluiu** (seção 0.4). Se demorar mais do que o previsto, você só espera
mais um pouco e confere de novo; nada na demonstração depende de você
executar algo num instante exato.

### 0.0 Restaurar o ponto de partida

Antes de cada ensaio, para não acumular estado do anterior (chain data do
Besu, WAL, carteiras, e a mutação da semente da seção 0.4):

**T1 (comandos):**

```bash
scripts/demo-resetar.sh local
```

### 0.1 O ambiente (um PC, quatro serviços Besu)

| Serviço | Empresa | Nó Besu (host) | Servidor (host) |
|---|---|---|---|
| `vaijunto` | vaijunto | `localhost:18545` | `9001`/`8081` |
| `rotacapixaba` | rotacapixaba | `localhost:18546` | `9002`/`8082` |
| `rotafluminense` | rotafluminense | `localhost:18547` | `9003`/`8083` |
| `besu-consorcio` | consórcio | `localhost:18548` | — (só o `vjauditor`) |

Como é um só PC, não há checagem de NTP entre máquinas (todos os serviços
compartilham o mesmo relógio) — essa checagem só é necessária na variante de
4 PCs.

### 0.2 Subir o ambiente

**T1 (comandos):**

```bash
# uma vez, ou quando o código mudar:
mkdir -p estado/vaijunto estado/rotacapixaba estado/rotafluminense \
         estado/besu-vaijunto estado/besu-rotacapixaba \
         estado/besu-rotafluminense estado/besu-consorcio

docker compose up --build -d
```

O serviço `implantar` sobe o contrato uma única vez (endereço determinístico,
já fixo nas flags `--contrato`). Confira a altura dos 4 nós:

```bash
scripts/rede-altura.sh
```

### 0.3 Carteiras e créditos

**T4 (motorista)** — repita este bloco três vezes, uma por motorista
(fechando a sessão entre uma e outra):

```
docker compose run --rm motorista
# > joao/1234 (vaijunto) / beatriz/1234 (rotacapixaba) / marcos/1234 (rotafluminense):
#   entrar, criar carteira (senha da carteira: 1234), registrar
```

`joao` (rotacapixaba) e `joao` (vaijunto) são contas locais independentes
que, de propósito, compartilham usuário, senha e o mesmo CPF fictício — a
mesma pessoa cadastrada nas duas empresas. É por isso que `joao` (rotacapixaba)
**não** entra aqui: o contrato recusa uma segunda carteira nova para uma
identidade já registrada (`IDENTIDADE_JA_REGISTRADA`). `joao` (rotacapixaba)
só aparece no item 7, importando o keystore de `joao` (vaijunto). Use
`beatriz` (também de rotacapixaba, CPF próprio) no trecho do meio da carona
do item 5.

**T3 (passageiro):**

```
docker compose run --rm passageiro
# > maria/abcd: entrar, criar carteira (senha da carteira: abcd), registrar,
#   "comprar créditos" até R$ 500,00 — mais que o suficiente para a reserva
#   de R$ 430,00 da semente
```

### 0.4 A reserva do item 5, concluída na preparação (sem horário exato)

Os horários das 3 pernas são calculados a partir de **agora** — o instante
em que você rodar este bloco, não um horário futuro que você precise
acertar. A última chegada cai uns 75 minutos depois de agora (3 pernas de 5
min, separadas pela `MARGEM_BALDEACAO` de 30 min); pode rodar este bloco em
qualquer momento da preparação, inclusive de novo, se precisar refazer:

**T1 (comandos):**

```bash
AGORA="$(date +%Y-%m-%dT%H:%M:%S%:z)"
fuso() { TZ=America/Bahia date -d "$1" +"%Y-%m-%dT%H:%M:%S%:z"; }

P1=$(fuso "$AGORA + 0 minutes");   C1=$(fuso "$AGORA + 5 minutes")
P2=$(fuso "$AGORA + 35 minutes");  C2=$(fuso "$AGORA + 40 minutes")
P3=$(fuso "$AGORA + 70 minutes");  C3=$(fuso "$AGORA + 75 minutes")

jq --arg p "$P1" --arg c "$C1" '. + [{"id":"vaijunto:car-demo","motorista":"joao",
  "rota":["Salvador","Vitória da Conquista"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[9500]}]' \
  dados/vaijunto/caronas.json > /tmp/vj.json && mv /tmp/vj.json dados/vaijunto/caronas.json

jq --arg p "$P2" --arg c "$C2" '. + [{"id":"rotacapixaba:car-demo","motorista":"beatriz",
  "rota":["Vitória da Conquista","Cachoeiro de Itapemirim"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[21500]}]' \
  dados/rotacapixaba/caronas.json > /tmp/rc.json && mv /tmp/rc.json dados/rotacapixaba/caronas.json

jq --arg p "$P3" --arg c "$C3" '. + [{"id":"rotafluminense:car-demo","motorista":"marcos",
  "rota":["Cachoeiro de Itapemirim","Petrópolis"],"horarios":[$p,$c],
  "assentos":3,"precos_centavos":[12000]}]' \
  dados/rotafluminense/caronas.json > /tmp/rf.json && mv /tmp/rf.json dados/rotafluminense/caronas.json
```

Isso só funciona se os servidores ainda não leram a semente: edite os 3
arquivos **antes** de `docker compose up`, ou reinicie o serviço daquela
empresa depois de editar (D37: a semente é recarregada em todo boot;
`docker compose restart <serviço>`). Feito isso, restaure os arquivos no
disco — o servidor já carregou a semente mutada, e não a relê até o próximo
boot (D37), então isso não afeta nada do que está no ar, mas evita que
`go test` (item 10) falhe mais tarde comparando a semente com o fixture:

**T1 (comandos):**

```bash
docker compose restart vaijunto rotacapixaba rotafluminense
git checkout -- dados/vaijunto/caronas.json dados/rotacapixaba/caronas.json dados/rotafluminense/caronas.json
```

Com os servidores já no ar e a carteira de `maria` com saldo, reserve
**Salvador → Petrópolis** pelo CLI do passageiro — o mesmo preço da semente
(R$ 430,00) — e deixe a sessão aberta. Não cancele, não conclua: o
`--intervalo-conclusao` (10 s, padrão) conclui a viagem sozinho quando `C3`
passar.

**T3 (passageiro)** — login `maria`/`abcd`, buscar e reservar
Salvador → Petrópolis, deixar a sessão aberta.

**Antes de abrir a Parte 1**, confirme que já concluiu — repita até
aparecer, no **T1 (comandos)**:

```bash
vjauditor itinerario <txID>   # repita a cada ~1 min; some $txID pela resposta da reserva
```

**O que precisa aparecer:** `CONCLUIDO`, com os **3 eventos `Pago`**. Se
ainda não apareceu, não é um problema: espere mais um pouco (o relógio real
decide, não um horário que você precisou calcular certo) e confira de novo.
Só comece a contar os 20 minutos da Parte 1 depois disso — no item 5 você
vai só **mostrar** o resultado já pronto, sem precisar esperar nada ao vivo.

> Lembre-se: ao final, `scripts/demo-resetar.sh local` desfaz esta edição
> (`git checkout -- dados/...`) para o próximo ensaio.

### 0.5 O que deixar aberto na tela

- **T2 (logs):** `docker compose logs -f vaijunto rotacapixaba
  rotafluminense` — é por ele que o 2PC e a chamada ao ledger aparecem.
- **T1 (comandos):** `scripts/rede-altura.sh` pronto para repetir.
- Para o item 6, você vai precisar reabrir **T3** como `pedro`/`abcd` e
  **T4** como o motorista que publicar a carona — planeje fechar a sessão
  de `maria` em T3 antes (D15: uma conexão por sessão).

---

## Parte 1 — demonstração (20 minutos)

### Minuto 0–1 · Item 1 — Arquitetura e plataforma

Mostre o diagrama do `README.md` e explique que, na apresentação real, cada
empresa estará numa máquina com o seu servidor e o seu nó Besu; aqui, no
ensaio, os 4 serviços estão no mesmo PC só para validar o roteiro. Nenhum
banco de dados — o estado de dinheiro é só o ledger.

**T1:**

```bash
scripts/rede-altura.sh
```

**O que aparece:** 4 nós, mesma altura, mesmo hash do último bloco.

### Minuto 1–4 · Item 2 — Consenso e disponibilidade

**T1:**

```bash
scripts/rede-derrubar.sh rotacapixaba    # derruba 1 dos 4 validadores
scripts/rede-altura.sh                   # a altura continua subindo com 3
```

No **T3 (passageiro)**, logue como `maria`/`abcd` e peça "comprar créditos"
— uma operação de valor que depende do ledger — e mostre que ela continua
funcionando. Em seguida, no **T1**:

```bash
scripts/rede-derrubar.sh consorcio       # 2 dos 4 fora: o consenso para
scripts/rede-altura.sh                   # a altura não sobe mais em nenhum nó
```

De volta ao **T3**, tente comprar créditos de novo: a operação espera o
prazo do ledger e volta com `LEDGER_INDISPONIVEL`. Religue os dois, no
**T1**:

```bash
scripts/rede-religar.sh consorcio
scripts/rede-religar.sh rotacapixaba
scripts/rede-altura.sh                   # os dois alcançam a altura dos outros
```

**O que aparece:** com 1 fora, a rede segue; com 2 fora, nada de valor é
aceito; ao religar, sincronia sem intervenção manual.

### Minuto 4–6 · Item 3 — Imutabilidade e adulteração

**T1:**

```bash
scripts/adulterar.sh rotafluminense
```

**O que aparece, na própria saída do script:** o Besu **recusa** a
importação da cadeia adulterada (`Invalid block header: A commit seal did
not recover to an address`, depois `Error importing block N`) — a
adulteração nunca chega a ser aceita como histórico válido, nem por um
instante. É essa recusa, impressa no terminal, a evidência do item 3, não
uma divergência depois: o script já religa o nó ao final com o diretório de
dados zerado, e ele **resincroniza honestamente** com os outros 3 em
segundos (confirme com `scripts/rede-altura.sh` — ele some do "sem resposta"
e reaparece já na mesma altura e hash dos demais, sem nunca ter rodado com
dado falso).

**T1:**

```bash
scripts/rede-altura.sh
vjauditor --nos http://localhost:18547 cadeia
```

**O que aparece:** `rotafluminense` de volta, convergido com os outros 3 —
a rede "curou" a tentativa de adulteração em vez de carregá-la.

### Minuto 6–8 · Item 4 — Moeda e gasto duplo (TC-1/TL-4)

O cliente oficial não deixa reproduzir isto ao vivo por duas janelas: há uma
trava por passageiro ("Você já tem uma reserva em andamento") que impede
duas requisições concorrentes da mesma pessoa — de propósito (D35). O
próprio `TestTL4_GastoDuploPelaInterface` contorna essa trava chamando o
ledger direto, duas vezes, para provar a garantia **no contrato**, que é
onde ela importa. Mostre isso com o teste Foundry equivalente:

**T1** (entra em `contratos/` e volta):

```bash
cd contratos && forge test --match-test test_TC1_GastoDuploReverteOSegundo -vv; cd ..
```

**O que aparece:** o mesmo passageiro assina dois `BLOQUEAR` para pedidos
diferentes, com saldo para um só; o primeiro bloqueia, o segundo reverte por
saldo insuficiente — nunca os dois.

### Minuto 8–11 · Item 5 — Pagamento do itinerário

A reserva de Salvador → Petrópolis (seção 0.4) já foi concluída
automaticamente na preparação — não é preciso esperar nada ao vivo. Mostre,
pelo auditor, o resultado:

**T1:**

```bash
vjauditor itinerario <txID>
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
são do lado do passageiro.

**T4 (motorista)** — login `joao`/`1234`: publique uma carona de partida em
**+2 h** a partir de agora. **T3 (passageiro)** — login `pedro`/`abcd`:
reserve-a; depois, "Cancelar reserva" → confirme (s):

**O que aparece:** aceito, saldo devolvido (menos de 24h de antecedência,
mais de 1h — sem `CancelamentoTardio`, porque ainda está fora da
`janelaTardia`).

De volta ao **T4**, publique outra carona, com partida em **+30 min**; no
**T3**, reserve-a; tente "Cancelar reserva" de novo:

**O que aparece:** `Fora do prazo de cancelamento.` (menos de 1h de
antecedência — `antecedenciaCancelamento`, 1h por padrão). Nenhum saldo
muda. Confira a lista de reservas antes de escolher o índice: se o
passageiro tiver mais de uma reserva ativa, o número errado cancela a
reserva errada.

### Minuto 13–15 · Item 7 — Reputação

**T3 (passageiro)**, login `maria`/`abcd`: avalie o motorista `joao` (vaijunto)
da viagem já concluída (item 5). Em seguida, migre a identidade de `joao`
para a rotacapixaba, fazendo login lá com a conta local que também se chama
`joao`:

**T4 (motorista)** — login `joao`/`1234` em rotacapixaba (ainda sem
carteira — não a criamos na seção 0.3, de propósito): opção "importar
keystore existente", caminho `.vaijunto/carteiras/vaijunto-joao.json`, com a
senha da carteira de `joao` (vaijunto) (`1234`) — D53/8.1. O endereço final é
o mesmo de `joao` (vaijunto).

**T1:**

```bash
vjauditor usuario <endereco-de-joao>
```

**O que aparece:** reputação (nota, ausências, cancelamentos tardios) e
histórico de registros contínuos no mesmo endereço, antes e depois da
migração.

### Minuto 15–17 · Item 8 — Identidade e assinatura (TC-2)

Mostre que o servidor nunca tem a chave do usuário: o teste `test_TC2`
assina um `BLOQUEAR` com a chave **errada** e chama o contrato direto.

**T1** (entra em `contratos/` e volta):

```bash
cd contratos && forge test --match-test test_TC2_BloquearComAssinaturaErradaReverte -vv; cd ..
```

**O que aparece:** o contrato reverte por assinatura inválida —
`ecrecover` não devolve o `msg.sender` esperado. Reforce verbalmente: o
servidor só retransmite; sem a chave do usuário, não há como forjar isso por
dentro.

### Minuto 17–18 · Item 9 — Auditoria

**T1:**

```bash
docker compose -f docker-compose.yml stop vaijunto rotacapixaba rotafluminense
vjauditor --nos http://localhost:18548 itinerario <txID>
vjauditor --nos http://localhost:18548 invariantes
```

**O que aparece:** o auditor continua respondendo com os 3 servidores de
empresa fora do ar — ele só fala com o nó Besu do consórcio, nunca com uma
empresa. Religue os 3 serviços antes do item seguinte
(`docker compose start vaijunto rotacapixaba rotafluminense`).

### Minuto 18–20 · Itens 10 e 11 — Testes e emulação

**T1:**

```bash
cd contratos && forge test -vv | tail -20; cd ..
go test -race ./... 2>&1 | tail -15
```

Isso só passa se a seção 0.4 já tiver restaurado `dados/*.json` (`git
checkout`) depois de editá-los — senão `internal/dominio` falha comparando
a semente com o fixture do git. Se por algum motivo não restaurou, rode
`git checkout -- dados/` antes deste item (não afeta os servidores já no
ar — D37).

Explique que o item 11 (emulação em laboratório, 4 máquinas com `docker run`)
é demonstrado de fato na variante `ROTEIRO_DEMONSTRACAO_4PC.md`; este ensaio
valida os outros 10 itens com o mesmo código, em `docker compose` no lugar de
`docker run` por máquina.

---

## Scripts de queda e adulteração (referência rápida — ambiente de 1 PC)

| Script | Efeito |
|---|---|
| `scripts/rede-derrubar.sh <nome>` | Para o validador (`docker compose stop besu-<nome>`) |
| `scripts/rede-religar.sh <nome>` | Religa; ele sincroniza com os pares |
| `scripts/rede-altura.sh` | Altura e hash do último bloco dos 4 nós |
| `scripts/adulterar.sh <nome>` | Exporta a cadeia do nó, altera um byte num bloco antigo, recria o diretório de dados e importa o arquivo adulterado — o Besu recusa a importação antes mesmo do nó voltar à rede |
| `scripts/teste-rede.sh` | TN-1 a TN-5 em sequência, com resumo PASSOU/FALHOU |
| `scripts/demo-pagamento.sh` | TN-5 isolado: fluxo de pagamento sem CLI interativo (sem `--cenario`; só as flags de `-help`) |
| `scripts/demo-resetar.sh local` | Restaura o ambiente de 1 PC para o ponto de partida, antes do próximo ensaio |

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
segura: **para de progredir**, em vez de aceitar histórico incorreto.
