package dominio

import (
	"sort"
	"time"
)

// Este arquivo é a camada 6 do PROJETO.md (seção 5.1) e o **único** lugar do
// programa que adquire e.mu (D04, D05).
//
// Cada método segue a mesma forma: trava, chama a regra correspondente de
// caronas.go, destrava com defer. Como as regras são não exportadas, esta é a
// única porta de entrada no estado, e a propriedade "toda leitura e toda
// escrita do domínio acontecem sob o mutex" vale por construção, sem depender
// de disciplina de quem escreve o código depois.
//
// Um segundo efeito importante: como nenhum método devolve ponteiro para
// dentro do estado, nada do que sai daqui pode ser lido fora da seção crítica
// enquanto outra goroutine escreve. Todos devolvem cópias.

// NovoEstado cria um Estado vazio. Serve aos testes; a execução real usa
// CarregarEstado, que popula usuários e caronas a partir de dados/ (D02).
func NovoEstado(empresa string) *Estado {
	return &Estado{
		empresa:             empresa,
		usuarios:            make(map[string]*Usuario),
		caronas:             make(map[string]*Carona),
		reservas:            make(map[string]*Reserva),
		participacoes:       make(map[string]*Participacao),
		emAndamento:         make(map[string]bool),
		transacoesEmVotacao: make(map[string]bool),
		outbox:              make(map[string]*Aviso),
		pedidosRegistrados:  make(map[string]bool),
		log:                 NovaLogMemoria(),
		lamport:             relogioParado,
	}
}

// relogioParado é o relógio dos testes e de qualquer Estado antes do boot
// injetar o de verdade: todo registro sai com lamport 0.
//
// Existe para que gravar nunca precise de um if contra nil. Um campo de função
// que pode ser nil obrigaria a checagem em todo ponto de gravação, e bastaria
// um esquecimento para o servidor morrer com panic dentro da seção crítica,
// com o lock tomado.
func relogioParado() uint64 { return 0 }

// UsarRelogio injeta a leitura do relógio de Lamport (D24) que preenche o
// campo lamport dos registros (seção 4.8).
//
// Recebe uma função em vez do relógio porque o relógio mora em
// internal/transacao e o domínio não importa pacote interno nenhum (regra 8).
// O servidor chama uma vez no boot, antes de qualquer gravação; o lock é só
// para a troca ser visível a qualquer goroutine (-race), como em UsarLog.
func (e *Estado) UsarRelogio(lamport func() uint64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lamport = lamport
}

// UsarLog troca o destino dos registros. O servidor chama uma vez no boot,
// depois do Reaplicar e antes de aceitar conexões; o lock é só para que a
// troca seja visível a qualquer goroutine (-race), não porque haja disputa.
func (e *Estado) UsarLog(l Log) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.log = l
}

// Reaplicar refaz o estado a partir dos registros do log, na ordem em que
// foram gravados (D37, seção 9.2). Não grava nada: o log já os contém.
//
// Devolve o maior carimbo de Lamport encontrado, com que o boot restaura o
// relógio (seção 4.8, último parágrafo). Vem no retorno, e não num acessor,
// porque quem conhece o conteúdo do log é o domínio e quem tem o relógio é a
// camada de transação: obrigar o chamador a receber o valor é o que impede um
// boot futuro de esquecer de restaurá-lo e deixar o relógio andando para trás.
func (e *Estado) Reaplicar(registros [][]byte) (uint64, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return reaplicar(e, registros)
}

// Autenticar confere as credenciais de LOGIN e devolve o usuário
// correspondente (PROTOCOL.md, seção 5.2).
//
// Devolve uma cópia do Usuario justamente para que a goroutine da conexão
// possa guardá-la como identidade da sessão (D08) e consultá-la a cada
// requisição sem tocar no estado compartilhado de novo.
func (e *Estado) Autenticar(usuario, senha string) (Usuario, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return autenticar(e, usuario, senha)
}

// PublicarCarona registra uma nova carona do motorista, com as paradas e os
// horários que ele informou (PROTOCOL.md, seção 5.4; D09). Validação e escrita
// acontecem juntas, na mesma seção crítica.
func (e *Estado) PublicarCarona(motoristaID string, rota []string, horarios []time.Time, assentos int, precos []int, agora time.Time) (Carona, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return publicarCarona(e, motoristaID, rota, horarios, assentos, precos, agora)
}

// CaronasDoMotorista lista as caronas publicadas pelo motorista
// (PROTOCOL.md, seção 5.5).
func (e *Estado) CaronasDoMotorista(motoristaID string, incluirCanceladas bool) []Carona {
	e.mu.Lock()
	defer e.mu.Unlock()
	return caronasDoMotorista(e, motoristaID, incluirCanceladas)
}

// DetalharCarona devolve a carona e os passageiros confirmados por trecho
// (PROTOCOL.md, seção 5.6), desde que motoristaID seja o dono.
func (e *Estado) DetalharCarona(caronaID, motoristaID string) (Carona, [][]PassageiroConfirmado, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return detalharCarona(e, caronaID, motoristaID)
}

// CaronasNaJanela devolve as caronas desta empresa com alguma parada em
// [desde, ate), na forma que a busca consome (D40).
//
// É o passo 3 da busca federada (PROJETO_P2.md, seção 6) e, ao mesmo tempo, o
// corpo de GET /federacao/caronas: as duas pontas precisam exatamente do mesmo
// recorte, e escrevê-lo duas vezes seria convidar a divergência entre o que a
// empresa responde ao par e o que ela usa de si mesma — a equivalência federada
// quebraria só na metade que ninguém testa.
//
// Este é o **único** ponto da busca que trava, e ele não calcula nada: copia e
// devolve. Livres é lido aqui dentro porque ler contador que outra goroutine
// decrementa é corrida mesmo quando o valor lido é só indicativo (-race
// acusaria). A partir do retorno, tudo o que a busca faz é sobre cópias, e por
// isso as chamadas aos pares acontecem com o lock já solto (regra 2).
//
// A lista sai ordenada por ID. Nenhuma regra depende disso — a busca tem as
// suas duas ordenações —, mas é o que torna a resposta de /federacao/caronas
// byte a byte igual entre duas chamadas, e portanto comparável num teste e
// legível numa demonstração.
func (e *Estado) CaronasNaJanela(desde, ate time.Time) []CaronaBusca {
	e.mu.Lock()
	defer e.mu.Unlock()
	return caronasNaJanela(e, desde, ate)
}

// CancelarCarona cancela a carona e propaga o cancelamento às reservas que a
// usam (PROTOCOL.md, seção 5.7). Devolve quantas reservas caíram na cascata.
//
// A carona e todas as reservas atingidas mudam sob o mesmo Lock. É isso que
// torna a cascata atômica do ponto de vista de qualquer outra conexão: uma
// reserva concorrente ou entra inteira antes do cancelamento, e é cancelada
// junto, ou encontra a carona já cancelada e é recusada. Não existe instante
// observável no meio.
func (e *Estado) CancelarCarona(caronaID, motoristaID string, agora time.Time) (int, []Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return cancelarCarona(e, caronaID, motoristaID, agora, false)
}

// CancelarCaronaLedger é o CancelarCarona do modo ledger (D54): a mesma
// cascata, mas cada reserva que esta empresa decide localmente também
// recebe o aviso LEDGER_CANCELAR_POR_CARONA (seção 7.2 do PROJETO_P3.md), que
// o outbox entrega ao contrato.
//
// Método separado, e não um parâmetro em CancelarCarona: a assinatura do P2
// não muda (D54), e nenhum teste ou chamador existente precisa saber que o
// modo ledger existe.
func (e *Estado) CancelarCaronaLedger(caronaID, motoristaID string, agora time.Time) (int, []Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return cancelarCarona(e, caronaID, motoristaID, agora, true)
}

// Empresa devolve o identificador desta empresa (D27).
//
// Não precisa do lock: o campo é atribuído na criação e nunca mais escrito.
// Existe porque o coordenador precisa dele para montar a referência opaca do
// passageiro ("<empresa>:<usuario>", D32) e o carimbo da transação (D24).
func (e *Estado) Empresa() string {
	return e.empresa
}

// NomePorEndereco devolve o nome do usuário desta empresa cujo endereço no
// ledger é endereco, para a borda anexar ao exibir reputação (D53). O
// segundo retorno é false quando nenhum usuário desta empresa tem esse
// endereço — não necessariamente porque ele não existe, só porque é de outra
// empresa (D32).
func (e *Estado) NomePorEndereco(endereco string) (string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return nomePorEndereco(e, endereco)
}

// MarcarReservaEmAndamento é o passo 2 do coordenador: no máximo uma reserva em
// andamento por passageiro (D35). Devolve ErrReservaEmAndamento se já houver.
//
// A seção crítica é curtíssima de propósito: ela **não** cobre a votação, que
// faz E/S de rede e não pode acontecer com o lock preso (regra 2). É a marca,
// e não o lock, que serializa as reservas do mesmo passageiro.
func (e *Estado) MarcarReservaEmAndamento(passageiroID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return marcarReservaEmAndamento(e, passageiroID)
}

// LiberarReservaEmAndamento retira a marca da D35. O coordenador a chama num
// defer, para que ela saia em qualquer saída do algoritmo.
func (e *Estado) LiberarReservaEmAndamento(passageiroID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	liberarReservaEmAndamento(e, passageiroID)
}

// ConfirmarReserva é o ponto de commit do coordenador (seção 7.1, passo 8):
// confere a sobreposição, grava DECISAO_CONFIRMAR com fsync e cria a reserva
// com a cópia das pernas (D42).
//
// Substitui o Reservar do P1, que fazia a reserva inteira — validação e escrita
// — numa seção crítica só (D07, revogada). No P2 isso não é possível: os
// assentos estão em outras empresas, e garantir atomicidade passou a ser
// trabalho do 2PC, não do mutex. O que **continua** valendo aqui é a regra 5:
// entre este Lock e este Unlock, valida-se tudo antes de escrever qualquer
// coisa, e nada parcial pode sobrar.
//
// O OK ao passageiro só sai depois que este método retorna, porque é o fsync
// que ele faz que torna a decisão durável (regra 3).
func (e *Estado) ConfirmarReserva(txID, passageiroID string, participantes []string, itens []ItemReserva, pernas []Perna, agora time.Time) (Reserva, Itinerario, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r, it, _, err := confirmarReserva(e, txID, passageiroID, "", participantes, itens, pernas, agora)
	return r, it, err
}

// ConfirmarReservaLedger é o ConfirmarReserva do modo ledger (D54): o mesmo
// ponto de commit, vinculado ao pedido pedidoID bloqueado no contrato
// (D50). Devolve também o aviso LEDGER_VINCULAR recém-criado, na mesma
// seção crítica da decisão (seção 6.1 do PROJETO_P3.md), para quem chamou
// entregá-lo fora do lock (regra 2).
//
// Método separado, e não um parâmetro em ConfirmarReserva, pelo mesmo
// motivo de CancelarCaronaLedger: a assinatura do P2 não muda (D54).
func (e *Estado) ConfirmarReservaLedger(txID, passageiroID, pedidoID string, participantes []string, itens []ItemReserva, pernas []Perna, agora time.Time) (Reserva, Itinerario, *Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return confirmarReserva(e, txID, passageiroID, pedidoID, participantes, itens, pernas, agora)
}

// ConcluirReserva grava CONCLUIDA: a fase 2 terminou e todos os participantes
// confirmaram o recebimento (seção 7.1, passo 9).
func (e *Estado) ConcluirReserva(txID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return concluirReserva(e, txID)
}

// Reserva devolve uma cópia de uma reserva, se ela existe. Serve à auditoria e
// à retomada da fase 2; nenhuma decisão do protocolo a usa.
func (e *Estado) Reserva(txID string) (Reserva, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r, existe := e.reservas[txID]
	if !existe {
		return Reserva{}, false
	}
	return r.copia(), true
}

// ReservasDoPassageiro lista as reservas do passageiro com os itinerários já
// resolvidos (PROTOCOL.md, seção 5.10).
func (e *Estado) ReservasDoPassageiro(passageiroID string, incluirCanceladas bool) []ReservaDetalhada {
	e.mu.Lock()
	defer e.mu.Unlock()
	return reservasDoPassageiro(e, passageiroID, incluirCanceladas)
}

// CancelarReserva desfaz a reserva do passageiro (PROTOCOL.md, seção 5.11;
// D39). Devolve os avisos recém-criados, para quem chamou entregá-los fora
// do lock.
func (e *Estado) CancelarReserva(reservaID, passageiroID string, agora time.Time) ([]Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return cancelarReserva(e, reservaID, passageiroID, agora, false)
}

// CancelarReservaLedger é o CancelarReserva do modo ledger (D54): o prazo do
// passageiro não é verificado aqui — o contrato já decidiu (D52), e quem
// chama só repassa o sucesso do ledger.Cancelar (seção 7.1 do
// PROJETO_P3.md). Método separado pelo mesmo motivo de
// CancelarCaronaLedger: a assinatura do P2 não muda.
func (e *Estado) CancelarReservaLedger(reservaID, passageiroID string) ([]Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return cancelarReserva(e, reservaID, passageiroID, time.Time{}, true)
}

// CancelarParticipacao aplica a decisão de cancelar no lado do dono dos
// assentos (D39; seção 7.2/10 do PROJETO_P2.md), devolvendo os assentos em
// espera ou confirmados.
func (e *Estado) CancelarParticipacao(txID string) (Situacao, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return cancelarParticipacao(e, txID)
}

// AvisarCaronaCancelada aplica o efeito de POST /avisos/carona-cancelada
// (seção 10.2; D39): o coordenador de txID decide o cancelamento da reserva
// e enfileira os avisos aos participantes. Devolve a situação da reserva e
// os avisos recém-criados.
func (e *Estado) AvisarCaronaCancelada(txID, caronaID, quemAvisou string) (string, []Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return avisarCaronaCancelada(e, txID, caronaID, quemAvisou, false)
}

// AvisarCaronaCanceladaLedger é o AvisarCaronaCancelada do modo ledger
// (D54): a reserva que esta empresa decide também recebe o aviso
// LEDGER_CANCELAR_POR_CARONA (seção 7.2 do PROJETO_P3.md). Método separado
// pelo mesmo motivo de CancelarCaronaLedger.
func (e *Estado) AvisarCaronaCanceladaLedger(txID, caronaID, quemAvisou string) (string, []Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return avisarCaronaCancelada(e, txID, caronaID, quemAvisou, true)
}

// RegistrarCarteira grava CARTEIRA_REGISTRADA e associa o endereço ao
// usuário (D47; seção 8.1 do PROJETO_P3.md). O REGISTRAR_CARTEIRA pelo TCP é
// da fase P3-4; nesta fase os testes chamam este método direto, simulando
// o efeito do registro já aceito pelo contrato.
func (e *Estado) RegistrarCarteira(usuarioID, endereco string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return registrarCarteira(e, usuarioID, endereco)
}

// RegistrarPedidoLedger grava PEDIDO_REGISTRADO com fsync, antes de o
// coordenador retransmitir o bloquear ao ledger (D50, exceção à D23; seção
// 6.1 do PROJETO_P3.md): se ele cair antes de decidir, a recuperação da
// seção 6.5 sabe que há um pedido possivelmente bloqueado para estornar.
func (e *Estado) RegistrarPedidoLedger(pedidoID string, valorCentavos int, coordenador string, assinatura []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return registrarPedidoLedger(e, pedidoID, valorCentavos, coordenador, assinatura)
}

// AvisoLedgerEstornar grava o aviso LEDGER_ESTORNAR e resolve a pendência
// de pedidoID em PedidosLedgerPendentes (D50): todo caminho de abort do
// RESERVAR com ledger passa por aqui — falha do bloquear, falta de
// unanimidade, validação do coordenador ou falha no commit (seção 6.1 e 6.2
// do PROJETO_P3.md) —, e é por isso que ele nunca mexe nos assentos: nenhum
// foi tocado antes do commit.
func (e *Estado) AvisoLedgerEstornar(pedidoID string) (Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	a, err := registrarAviso(e, DestinoLedger, AvisoLedgerEstornar, "", "", pedidoID)
	if err != nil {
		return Aviso{}, err
	}
	return a.copia(), nil
}

// PedidosLedgerPendentes devolve, depois do replay, os pedidoID com
// PEDIDO_REGISTRADO e sem decisão — o abort presumido do ledger (D50; seção
// 6.5 do PROJETO_P3.md). O boot estorna cada um com AvisoLedgerEstornar.
func (e *Estado) PedidosLedgerPendentes() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return pedidosLedgerPendentes(e)
}

// ReconciliarCancelamentoLedger é a terceira linha da recuperação da seção
// 6.5 do PROJETO_P3.md: uma reserva ativa cuja viagem já está CANCELADO no
// ledger (por exemplo, o coordenador caiu entre o recibo do cancelar e a
// gravação de CANCELAMENTO_DECIDIDO). O ledger é a autoridade (D52); esta
// função só aplica localmente uma decisão que ele já tomou. Devolve os
// avisos recém-criados, ou (nil, nil) se a reserva já estava inativa ou era
// desconhecida.
func (e *Estado) ReconciliarCancelamentoLedger(txID string) ([]Aviso, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return reconciliarCancelamentoLedger(e, txID)
}

// AvisosPendentes devolve os avisos do outbox ainda não entregues (D39),
// para o boot retomar a entrega (seção 9.3).
func (e *Estado) AvisosPendentes() []Aviso {
	e.mu.Lock()
	defer e.mu.Unlock()
	return avisosPendentes(e)
}

// AvisoEntregue grava AVISO_ENTREGUE e retira o aviso do outbox: o destino
// confirmou o recebimento.
func (e *Estado) AvisoEntregue(avisoID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return avisoEntregue(e, avisoID)
}

// Preparar é a fase 1 do 2PC pelo lado do dono dos assentos (D21;
// PROJETO_P2.md, seção 7.2). Devolve os dados autoritativos das pernas, que
// acompanham o voto SIM (D34).
//
// Este método é o coração de RD02, e por um motivo só: validação, consulta aos
// contadores e desconto dos assentos acontecem entre este Lock e este Unlock.
// Cinquenta PREPARAR pelo último assento de um trecho, vindos de quantos
// coordenadores forem, enfileiram-se aqui, e só o primeiro encontra
// Livres >= 1. A garantia não depende da rede nem de relógio: depende de cada
// carona ter um único dono (seção 7.5).
//
// agora vem da borda, como em todas as operações do domínio, e arma o prazo de
// dúvida da participação (seção 4.4).
func (e *Estado) Preparar(p PedidoPreparacao, agora time.Time) ([]Perna, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return preparar(e, p, agora)
}

// Confirmar é a fase 2 com decisão de confirmar (seção 7.2; seção 4.4 da API).
// Devolve a situação em que a participação ficou.
func (e *Estado) Confirmar(txID string) (Situacao, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return confirmar(e, txID)
}

// Abortar é a fase 2 com decisão de abortar (seção 7.2; seção 4.5 da API).
// Libera os assentos em espera e, para transação desconhecida, grava o veto da
// D38.
func (e *Estado) Abortar(txID string) (Situacao, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return abortar(e, txID)
}

// MarcarTransacaoEmVotacao anota que o coordenador desta empresa começou a
// votar uma transação (seção 4.6). É o que faz a consulta responder
// EM_ANDAMENTO enquanto a decisão não existe.
//
// Seção crítica curtíssima, como a da D35 e pelo mesmo motivo: ela **não**
// cobre a votação, que faz E/S de rede e não pode acontecer com o lock preso
// (regra 2).
func (e *Estado) MarcarTransacaoEmVotacao(txID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.transacoesEmVotacao[txID] = true
}

// LiberarTransacaoEmVotacao retira a marca. O coordenador a chama num defer,
// para que ela saia em qualquer saída da tentativa — e sempre **depois** do
// ponto de commit, para que a transação nunca fique sem resposta: ou está em
// votação, ou tem a decisão gravada, ou foi abortada por presunção.
func (e *Estado) LiberarTransacaoEmVotacao(txID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.transacoesEmVotacao, txID)
}

// DecisaoDaTransacao responde a consulta pelo lado do coordenador (seção 9.4;
// seção 4.6 da API). Somente leitura: o abort presumido não grava nada (D23).
//
// Lê as reservas e as transações em votação sob um Lock só, de propósito: em
// duas chamadas, uma transação que acabou de confirmar poderia ser vista fora
// das duas listas, e a resposta seria ABORTADA para algo confirmado.
func (e *Estado) DecisaoDaTransacao(txID string) Decisao {
	e.mu.Lock()
	defer e.mu.Unlock()
	return decisaoDaTransacao(e, txID)
}

// ConsultarParticipacao responde a consulta pelo lado do participante
// (seção 9.4; seção 4.6 da API). O segundo retorno é falso para transação
// desconhecida, caso em que o veto da D38 **já foi gravado com fsync** quando
// esta função retorna — antes, portanto, de a resposta DESCONHECIDA sair.
func (e *Estado) ConsultarParticipacao(txID string) (Situacao, bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return consultarParticipacao(e, txID)
}

// ParticipacoesEmDuvida devolve as participações em PREPARADO cujo prazo de
// dúvida venceu (D41), que é o gatilho da terminação cooperativa (seção 9.4).
func (e *Estado) ParticipacoesEmDuvida(agora time.Time, prazo time.Duration) []Participacao {
	e.mu.Lock()
	defer e.mu.Unlock()
	return participacoesEmDuvida(e, agora, prazo)
}

// ArmarPrazosDeDuvida é a tarefa de recuperação da seção 9.3 para as
// participações em PREPARADO que vieram do replay sem PreparadaEm. Devolve
// quantas foram armadas.
func (e *Estado) ArmarPrazosDeDuvida(agora time.Time) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return armarPrazosDeDuvida(e, agora)
}

// ReservasNaoConcluidas devolve as reservas cuja fase 2 não terminou, para o
// boot retomá-la (seção 9.3).
func (e *Estado) ReservasNaoConcluidas() []Reserva {
	e.mu.Lock()
	defer e.mu.Unlock()
	return reservasNaoConcluidas(e)
}

// ReservasLedgerAtivas devolve as reservas ativas com ledger, para a
// reconciliação do boot (seção 6.5 do PROJETO_P3.md).
func (e *Estado) ReservasLedgerAtivas() []Reserva {
	e.mu.Lock()
	defer e.mu.Unlock()
	return reservasLedgerAtivas(e)
}

// ReservasParaConcluir devolve as reservas com ledger cujo itinerário já
// chegou (seção 6.6 do PROJETO_P3.md), para a tarefa periódica do
// coordenador chamar `concluir`.
func (e *Estado) ReservasParaConcluir(agora time.Time) []Reserva {
	e.mu.Lock()
	defer e.mu.Unlock()
	return reservasParaConcluir(e, agora)
}

// Participacao devolve uma cópia da participação de uma transação, se ela
// existe. Serve à auditoria e ao teste; nenhuma decisão do protocolo a usa, e é
// por isso que ela pode ler e soltar o lock sem risco.
func (e *Estado) Participacao(txID string) (Participacao, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	pt, existe := e.participacoes[txID]
	if !existe {
		return Participacao{}, false
	}
	return pt.copia(), true
}

// Participacoes devolve cópias de todas as participações, ordenadas por txID.
//
// A ordem é explícita porque a iteração de mapa em Go é aleatória, e sem ela a
// mesma consulta devolveria a lista em ordem diferente a cada chamada — o que
// tornaria instável tanto o teste quanto a futura resposta de /auditoria.
func (e *Estado) Participacoes() []Participacao {
	e.mu.Lock()
	defer e.mu.Unlock()
	lista := make([]Participacao, 0, len(e.participacoes))
	for _, pt := range e.participacoes {
		lista = append(lista, pt.copia())
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].TxID < lista[j].TxID })
	return lista
}

// Ocupacao devolve a conta de I-P2-1 por carona e trecho (seção 11.1).
//
// Uma chamada só, sob um único Lock, porque a invariante é uma relação **entre**
// quatro números: lê-los em chamadas separadas deixaria uma transação
// concorrente entrar no meio e o teste acusaria uma violação que nunca
// existiu. É também a semente do GET /auditoria da fase 5 (seção 11.2).
func (e *Estado) Ocupacao() []OcupacaoTrecho {
	e.mu.Lock()
	defer e.mu.Unlock()
	return ocupacao(e)
}

// Auditoria devolve o estado completo da empresa para o verificador de
// invariantes (seção 11.2).
//
// Uma chamada só, sob um único Lock, pelo mesmo motivo de Ocupacao: as
// invariantes do P2 são relações entre caronas, participações e reservas, e
// lê-las em chamadas separadas deixaria uma transação concorrente entrar no
// meio e o verificador acusaria violação que nunca existiu.
func (e *Estado) Auditoria() Auditoria {
	e.mu.Lock()
	defer e.mu.Unlock()
	return auditoria(e)
}
