# Roteiro de demonstração — operações novas do ledger (P3), só terminal

Documento **operacional**, separado dos outros dois. `ROTEIRO_DEMONSTRACAO_1PC.md`
e `ROTEIRO_DEMONSTRACAO_4PC.md` encenam os 11 itens do barema (consenso,
imutabilidade, pagamento, cancelamento, reputação, identidade, auditoria,
testes). Este aqui percorre, **operação por operação, do jeito que o
passageiro e o motorista veem na tela**, tudo o que o protocolo v3 (seção
11.2 do `PROJETO_P3.md`) acrescentou: `REGISTRAR_CARTEIRA` (criar, importar
e migrar), `CONSULTAR_SALDO`, `COMPRAR_CREDITOS`, `AVALIAR`,
`REGISTRAR_AUSENCIA` e `CONSULTAR_REPUTACAO` — inclusive as duas que não
aparecem nos outros dois roteiros (`CONSULTAR_SALDO` isolado e
`REGISTRAR_AUSENCIA`). Não substitui os outros dois; serve para ensaiar
essas operações com calma, ou para apresentá-las se a banca pedir para ver
o "lado da reputação e do dinheiro" separado do resto.

Infraestrutura: laboratório de **4 máquinas**, rede Besu real (QBFT, 4
validadores) — a mesma topologia do `_4PC.md`, não a cadeia simulada dos
testes Go. Para a Parte 0.1 (subir as quatro máquinas e a rede), siga as
seções **0.0, 0.1 e 0.2 do `ROTEIRO_DEMONSTRACAO_4PC.md`** sem alteração —
aqui só o que é específico deste roteiro.

Convenção: `$` é comando do host; `>` é a opção digitada num menu
interativo (`passageiro`/`motorista`). `DENUNCIAR` não tem item de menu em
nenhum dos dois CLIs interativos — corte de escopo documentado na seção 14
do `PROJETO_P3.md` — e este roteiro não reabre essa decisão; o contador
"Denúncias" é semeado na preparação por `scripts/demo-denuncia.sh`
(`cmd/vjdemodenuncia`), nunca ao vivo.

### Em qual máquina, em qual janela

Mesma tabela do `_4PC.md`: em cada uma das 4 máquinas, uma janela ocupada
pelo `lab-subir.sh` (o servidor fica em primeiro plano) e uma janela livre
para os comandos abaixo.

| Máquina | Empresa | Janela ocupada (servidor) | Janela livre, usada para |
|---|---|---|---|
| **A** | vaijunto | `lab-subir.sh vaijunto` | cliente `passageiro`/`motorista` desta empresa |
| **B** | rotacapixaba | `lab-subir.sh rotacapixaba` | idem |
| **C** | rotafluminense | `lab-subir.sh rotafluminense` | idem |
| **D** | consórcio | `lab-subir.sh consorcio` | `vjauditor` |

### Login e senha dos usuários usados neste roteiro

Senha de sessão fixa na semente; senha da carteira por convenção igual à de
sessão (`1234` motorista, `abcd`/`teste` passageiro — seção 0.3 do `_4PC.md`).

| Usuário | Empresa (máquina) | Perfil | Login/senha de sessão | Usado em |
|---|---|---|---|---|
| `joao` | vaijunto (A) | motorista | `joao` / `1234` | 0.3, 0.4, itens 5, 6, 7, 10 |
| `beatriz` | rotacapixaba (B) | motorista | `beatriz` / `1234` | 0.3, 0.4, item 8 |
| `marcos` | rotafluminense (C) | motorista | `marcos` / `1234` | 0.3, 0.4, item 9 |
| `joao` (rotacapixaba) | rotacapixaba (B) | motorista | `joao` / `1234` | item 10 (sem carteira própria — importa a de `joao` da vaijunto, D53) |
| `teste01`…`teste05` | vaijunto/rotacapixaba/rotafluminense | passageiro | `testeNN` / `teste` | 0.4 (histórico), itens 7 e 8 |
| `pedro` | vaijunto (A) | passageiro | `pedro` / `abcd` | itens 2 a 5 (sem carteira própria — criada ao vivo) |

---

## Parte 0 — preparação (antes de contar os 20 minutos)

### 0.1 Infraestrutura

Reset, as quatro máquinas e a rede, subir os quatro serviços: siga as
seções **0.0, 0.1 e 0.2 do `ROTEIRO_DEMONSTRACAO_4PC.md`**, sem alteração.
No final dessa etapa, as quatro máquinas estão no ar com os servidores em
`--ledger` e `scripts/lab-altura.sh` mostrando os 4 nós na mesma altura.

### 0.2 Carteiras dos motoristas (igual à seção 0.3 do `_4PC.md`)

Na **janela livre de cada máquina de empresa** (A, B, C):

```
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/motorista --empresa=<nome>
# máquina A: --empresa=vaijunto,       joao/1234    — criar carteira (senha 1234), registrar
# máquina B: --empresa=rotacapixaba,   beatriz/1234 — criar carteira (senha 1234), registrar
# máquina C: --empresa=rotafluminense, marcos/1234  — criar carteira (senha 1234), registrar
```

**Anote o endereço de cada um** (a linha final, "Carteira associada ao
endereço 0x...") — os itens 6 e 9 pedem para digitar o endereço de `joao` e
de `teste04` numa sessão diferente da que os criou.

`pedro` e `joao` (rotacapixaba) **não** entram aqui, de propósito: `pedro`
cria a carteira ao vivo no item 2; `joao` (rotacapixaba) só aparece no item
10, importando o keystore de `joao` (vaijunto) — criar uma nova para ele
agora disparava `IDENTIDADE_JA_REGISTRADA` (mesmo CPF fictício, D53).

### 0.3 Histórico de avaliações, ausência e denúncia

Façam isso **com a maior antecedência possível** antes da plateia chegar —
mesmo minutos antes já funciona, porque cada viagem é curta de propósito
(trechos de poucos minutos, não os ~75 min do itinerário interestadual dos
outros roteiros), mas quanto mais cedo, menos corrida fica. Cinco viagens
locais, uma perna só, cada uma publicada e reservada **pelo próprio CLI**
(sem editar nenhum arquivo):

| # | Máquina | Motorista | Passageiro | Rota | Depois de concluída |
|---|---|---|---|---|---|
| 1 | A | `joao` | `teste01` | Salvador → Feira de Santana | Avaliar, nota 4 |
| 2 | A | `joao` | `teste02` | Feira de Santana → Jequié | Avaliar, nota 5 |
| 3 | A | `joao` | `teste03` | Jequié → Feira de Santana | **Não avaliar** — fica para o item 7 |
| 4 | B | `beatriz` | `teste04` | Vitória → Cachoeiro de Itapemirim | **Não marcar ausência** — fica para o item 8 |
| 5 | C | `marcos` | `teste05` | Cachoeiro de Itapemirim → Rio de Janeiro | `scripts/demo-denuncia.sh` — fica pronta para o item 9 |

Para cada linha, na janela livre da máquina indicada:

```
# motorista (joao/beatriz/marcos): "Publicar carona", 2 paradas, a rota da
# linha, partida em 2 min a partir de agora, chegada em 6 min, 2 assentos,
# preço R$ 5,00
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/motorista --empresa=<nome-da-máquina>

# passageiro (testeNN/teste): cria carteira (senha teste), registra,
# "comprar créditos" R$ 20,00, "buscar itinerários" com a mesma rota e
# data, reserva
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/passageiro --empresa=<nome-da-máquina>
```

Depois de reservar, espere a chegada passar (até 6 min) e confirme pelo
`vjauditor`, na janela livre da máquina D, antes de seguir para a próxima
linha da tabela:

```bash
vjauditor --nos http://<ip-consorcio>:8545 itinerario <txID>   # repita até CONCLUIDO
```

**Viagens 1 e 2** — login do próprio `teste01`/`teste02`, "Avaliar viagem
concluída", escolhe a reserva e o motorista `joao`, nota 4 e 5. **O que
aparece:** `Avaliação registrada.`

**Viagem 5** — denúncia pela ferramenta dedicada (não pelo CLI interativo,
seção 14 do `PROJETO_P3.md`), na janela livre da máquina C:

```
docker run --rm -it -v "$(pwd)/.carteiras:/root/.vaijunto" --network host \
  -e VAIJUNTO_SERVIDOR=localhost:9000 vaijunto-cliente /bin/vjdemodenuncia \
  --empresa=rotafluminense --usuario=teste05 --senha=teste \
  --senha-carteira=teste --reserva=<txID da viagem 5> \
  --alvo=<endereço de marcos> --motivo=1
```

**O que aparece:** `denuncia registrada: reserva=... autor=... alvo=...
motivo=1`.

Ao final desta seção: `joao` tem 2 avaliações (média 4,5) e `marcos` tem 1
denúncia — nenhuma consulta ao vivo começa zerada.

### 0.4 O que deixar aberto na tela

Igual ao `_4PC.md`: logs do `lab-subir.sh` visíveis nas janelas ocupadas,
`scripts/lab-altura.sh` pronto na máquina D, `vjauditor` pronto apontado
para os 4 nós, e um bloco de notas com os endereços anotados na seção 0.2.

---

## Parte 1 — demonstração (20 minutos)

### Minuto 0–2 · Item 1 — Panorama das operações novas

Sem CLI: mostre a tabela da seção 11.2 do `PROJETO_P3.md` (ou fale de
memória) — sete operações novas no protocolo v3, todas exclusivas do modo
`--ledger` (D54), todas assinadas pelo cliente antes de chegar ao servidor
(regra 9 do CLAUDE.md): `REGISTRAR_CARTEIRA`, `CONSULTAR_SALDO`,
`COMPRAR_CREDITOS`, `AVALIAR`, `REGISTRAR_AUSENCIA`, `DENUNCIAR`,
`CONSULTAR_REPUTACAO`.

### Minuto 2–4 · Item 2 — `REGISTRAR_CARTEIRA` (criar)

**Janela livre da máquina A**, login `pedro`/`abcd`: sem carteira própria
ainda, o menu oferece "criar" ou "importar". Escolha **criar**, senha
`abcd`.

**O que aparece:** `Carteira criada em ... — endereço 0x...` e, ao final,
`Carteira associada ao endereço 0x...`.

### Minuto 4–5 · Item 3 — `CONSULTAR_SALDO`

Mesma sessão de `pedro`, "Ver saldo".

**O que aparece:** `Saldo: R$ 0,00`.

### Minuto 5–7 · Item 4 — `COMPRAR_CREDITOS`

Mesma sessão, "Comprar créditos", `R$ 50,00`.

**O que aparece:** `Créditos emitidos. Saldo atual: R$ 50,00`.

### Minuto 7–9 · Item 5 — Reserva com pagamento no ledger (bloqueio)

**Janela livre da máquina A**, login `joao`: "Publicar carona", rota
Salvador → Jequié, partida em 2 min, chegada em 6 min, 2 assentos, R$
10,00. Troca para `pedro` (fecha a sessão, abre de novo — D15): "Buscar
itinerários", reserva.

**O que aparece:** `Reserva ... confirmada. Total: R$ 10,00`; "Ver saldo"
de `pedro` cai para `R$ 40,00` — o valor saiu da carteira dele e ficou
bloqueado no contrato (escrow), não ainda com `joao` (D52: só o `concluir`,
depois da chegada, paga o motorista — não há tempo de esperar isso agora,
e não é o foco deste item).

### Minuto 9–11 · Item 6 — `CONSULTAR_REPUTACAO` (antes de avaliar)

Mesma sessão de `pedro`, "Consultar reputação de um motorista", endereço de
`joao` (anotado na seção 0.2).

**O que aparece:** `Motorista: João Silva`, `Avaliações: 2 (média 4.5)` —
histórico da preparação, não zerado.

### Minuto 11–13 · Item 7 — `AVALIAR`

**Janela livre da máquina A**, login `teste03`: "Avaliar viagem
concluída", escolhe a viagem 3 (seção 0.3), motorista `joao`, nota 5.

**O que aparece:** `Avaliação registrada.` Repita a consulta do item 6 (de
`pedro`, ou do próprio `teste03`): agora `Avaliações: 3 (média 4.67)` — a
média mudou ao vivo, na frente da banca.

### Minuto 13–15 · Item 8 — `REGISTRAR_AUSENCIA`

**Janela livre da máquina B**, login `beatriz` (motorista): "Detalhar
carona", escolhe a viagem 4 (seção 0.3), "Registrar a ausência de algum
passageiro desta carona?" → sim → `teste04`.

**O que aparece:** `Ausência registrada.` Consulte a reputação de
`teste04` (endereço anotado na seção 0.2) antes e depois, pela sessão de
`beatriz` ou de `pedro`: `Ausências: 0` → `Ausências: 1`.

### Minuto 15–16 · Item 9 — Denúncia (o contador, não a operação)

Consulte a reputação de `marcos` (endereço anotado na seção 0.2).

**O que aparece:** `Denúncias: 1`. Explique: `DENUNCIAR` existe por
inteiro no contrato, no protocolo e em `internal/cliente` — só não tem item
de menu no CLI interativo, corte de escopo documentado na seção 14 do
`PROJETO_P3.md`. Esse contador veio de `scripts/demo-denuncia.sh` na
preparação (item 0.3, viagem 5), não de um menu.

### Minuto 16–18 · Item 10 — Migração de carteira entre empresas

**Janela livre da máquina B**, login `joao`/`1234` em rotacapixaba (ainda
sem carteira — não a criamos na seção 0.2, de propósito): "importar
keystore existente", caminho do keystore de `joao` (vaijunto) copiado para
esta máquina (um pendrive ou `scp` resolve — não há disco compartilhado
entre as 4 máquinas, seção 13.5 do `PROJETO_P3.md`), com a senha da
carteira de `joao` (vaijunto) (`1234`) — D53/8.1.

**O que aparece:** `Carteira associada ao endereço 0x...` — o mesmo
endereço de `joao` (vaijunto). Consulte a reputação dele por este novo
login: `Avaliações: 3`, o mesmo histórico de antes — migrou com a
identidade, não ficou para trás na empresa de origem.

### Minuto 18–20 · Item 11 — Fechamento com `vjauditor`

**Janela livre da máquina D**:

```bash
vjauditor --nos http://<ip-consorcio>:8545 --contrato <endereço> usuario <endereço de joao>
```

**O que aparece:** `EMPRESA: rotacapixaba` (depois da migração),
`AVALIACOES: 3`, `AUSENCIAS: 0`, `DENUNCIAS: 0` — os mesmos números que
apareceram na tela do cliente, lidos de fora, direto do ledger. Fecha
mostrando que não há nada "só do lado do cliente": o que a interface
mostrou é o que está gravado, e qualquer um pode conferir sem confiar no
servidor de nenhuma empresa.
