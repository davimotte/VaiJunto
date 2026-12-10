package transacao

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/dominio"
	"vaijunto/internal/ledger"
)

// Coordenador é o lado que decide do two-phase commit (D21): recebe o RESERVAR
// de um passageiro desta empresa e conduz a transação até confirmar ou abortar,
// implementando a seção 7.1 do PROJETO_P2.md.
//
// O coordenador **não é fixo**. Cada empresa coordena as reservas dos seus
// próprios passageiros, então o papel se distribui naturalmente pelo consórcio
// e não existe componente central (regra 1 do enunciado). A queda de uma
// empresa afeta só as transações dos passageiros dela, que de qualquer forma
// não conseguiriam usar o sistema.
//
// É camada 5 (seção 5.2): a única que conhece prazos e retransmissões, e a
// única que espera. Ela nunca espera segurando o lock da camada 7 — chama o
// estado, solta, faz a E/S de rede, e volta ao estado com o resultado (regra 2).
//
// Por que 2PC e não Saga: a Saga reserva trecho a trecho e compensa com
// cancelamentos, nunca bloqueia, mas expõe estados em que o primeiro trecho
// está confirmado e o segundo não — e o enunciado exige "ou todos os trechos,
// ou nenhum". No 2PC nenhum trecho é confirmado antes de todos terem garantido
// o assento. O custo é o bloqueio residual da seção 9.6, assumido e delimitado.
type Coordenador struct {
	empresa      string
	estado       *dominio.Estado
	relogio      *Relogio
	rede         Rede
	participante Votante
	consorcio    map[string]bool
	registro     RegistroDecisao
	falha        *Injetor
	prazoVotacao time.Duration
	prazoAguarde time.Duration
	prazoFase2   time.Duration
	tentativas   int

	// ledger é nil no modo P2 (D54): todo ponto de chamada do contrato é
	// guardado por ReservarLedger/CancelarReservaLedger/conclusao, que só
	// existem para quem roda com --ledger. Não existe adaptador nulo (regra
	// 12 do CLAUDE.md, seção 5.3 do PROJETO_P3.md).
	ledger             Ledger
	prazoLedger        time.Duration
	intervaloConclusao time.Duration

	// parar encerra as tarefas de segundo plano (fase 2, ABORTAR e a
	// conclusão periódica da seção 6.6). Ver Parar.
	base     context.Context
	encerrar context.CancelFunc
}

// RegistroDecisao recebe a linha de registro de cada decisão (D19; seção 5.2):
//
//	2026/11/05 08:15:02.437 [vaijunto] DECISAO tx=vaijunto:res-3f0b11c4 carimbo=(41,vaijunto) → CONFIRMAR
//
// O carimbo vai na linha para que a demonstração D-3 fique legível também no
// terminal do coordenador: é por ele que se vê qual das duas transações em
// disputa era a mais velha, e portanto por que ela ganhou. Os donos já o
// imprimem na linha do PREPARAR.
//
// A interface é declarada aqui, no consumidor, e não importada de
// internal/federacao: é a federação que importa esta camada (seção 5.3), e
// receber o tipo concreto de lá inverteria a dependência. É o mesmo padrão de
// Rede e de servidor.BuscaFederada.
//
// Um valor nil não escreve nada, e é assim que o registro fica desligado.
type RegistroDecisao interface {
	Decisao(txID string, carimbo dominio.Carimbo, decisao string)
}

// ConfigCoordenador são as peças que o boot liga ao coordenador. É struct, e
// não uma lista de parâmetros, porque são onze e a maioria tem valor padrão.
type ConfigCoordenador struct {
	Empresa      string
	Estado       *dominio.Estado
	Relogio      *Relogio
	Rede         Rede    // pares; nos testes, a rede em memória
	Participante Votante // chamada local, sem rede (D21)
	// Consorcio são as empresas que existem, isto é, os pares mais a própria
	// (D20). Serve ao passo 1: uma carona com prefixo de empresa desconhecida é
	// recusada antes de qualquer coisa.
	//
	// É coisa diferente dos Participantes de um PedidoPreparacao, que são as
	// empresas **desta** transação, calculadas no passo 4 a partir dos prefixos
	// das caronas pedidas.
	Consorcio    []string
	Registro     RegistroDecisao
	PrazoVotacao time.Duration // D41: 5 s, incluindo as esperas do wait-die
	PrazoAguarde time.Duration // D41: 200 ms entre repetições após AGUARDE
	PrazoFase2   time.Duration // D41: 2 s entre repetições de CONFIRMAR e ABORTAR
	Tentativas   int           // D36: 3

	// Falha é o injetor de pontos de falha desta instância (D31, seção 9.5).
	// Nil, que é o padrão de toda execução normal, desliga todos os pontos.
	Falha *Injetor

	// Ledger é nil no modo P2 (D54). Com --ledger, é o *ledger.Ledger desta
	// empresa (ou um substituto nos testes).
	Ledger Ledger
	// PrazoLedger é o prazo do bloquear/vincular/estornar/cancelar/concluir
	// (D41 estendida): 5 s, igual ao PrazoVotacao.
	PrazoLedger time.Duration
	// IntervaloConclusao é o período da tarefa da seção 6.6: 10 s.
	IntervaloConclusao time.Duration
}

// Prazos e contagem padrão da D41 e da D36, usados quando a Config os deixa em
// zero. Ficam aqui, e não só como valor de flag, para que um Coordenador montado
// num teste sem configurar nada já se comporte como o de produção.
const (
	prazoVotacaoPadrao = 5 * time.Second
	prazoAguardePadrao = 200 * time.Millisecond
	prazoFase2Padrao   = 2 * time.Second
	tentativasPadrao   = 3

	// prazoLedgerPadrao e intervaloConclusaoPadrao são a D41 estendida e a
	// seção 6.6 do PROJETO_P3.md.
	prazoLedgerPadrao        = 5 * time.Second
	intervaloConclusaoPadrao = 10 * time.Second
)

// NovoCoordenador liga o coordenador do 2PC às peças do boot (D21).
//
// Prazo ou contagem em zero recebe o padrão da D41 e da D36 declarado acima,
// de modo que um Coordenador montado num teste sem configurar nada se comporte
// como o de produção.
func NovoCoordenador(cfg ConfigCoordenador) *Coordenador {
	c := &Coordenador{
		empresa:            cfg.Empresa,
		estado:             cfg.Estado,
		relogio:            cfg.Relogio,
		rede:               cfg.Rede,
		participante:       cfg.Participante,
		consorcio:          make(map[string]bool, len(cfg.Consorcio)+1),
		registro:           cfg.Registro,
		falha:              cfg.Falha,
		prazoVotacao:       cfg.PrazoVotacao,
		prazoAguarde:       cfg.PrazoAguarde,
		prazoFase2:         cfg.PrazoFase2,
		tentativas:         cfg.Tentativas,
		ledger:             cfg.Ledger,
		prazoLedger:        cfg.PrazoLedger,
		intervaloConclusao: cfg.IntervaloConclusao,
	}
	for _, empresa := range cfg.Consorcio {
		c.consorcio[empresa] = true
	}
	// A própria empresa é sempre do consórcio, mesmo que a lista de pares venha
	// vazia — é o caso do servidor sozinho, dos testes e da fase 1.
	c.consorcio[cfg.Empresa] = true

	if c.prazoVotacao <= 0 {
		c.prazoVotacao = prazoVotacaoPadrao
	}
	if c.prazoAguarde <= 0 {
		c.prazoAguarde = prazoAguardePadrao
	}
	if c.prazoFase2 <= 0 {
		c.prazoFase2 = prazoFase2Padrao
	}
	if c.tentativas <= 0 {
		c.tentativas = tentativasPadrao
	}
	if c.prazoLedger <= 0 {
		c.prazoLedger = prazoLedgerPadrao
	}
	if c.intervaloConclusao <= 0 {
		c.intervaloConclusao = intervaloConclusaoPadrao
	}
	c.base, c.encerrar = context.WithCancel(context.Background())
	if c.ledger != nil {
		go c.tarefaConclusao()
	}
	return c
}

// Parar encerra as tarefas de segundo plano: a fase 2 e os ABORTAR que repetem
// "sem limite" (D41).
//
// Existe por causa dos testes. Em produção o servidor não tem rotina de
// desligamento — todo boot é uma recuperação (seção 9.1) —, mas num
// `go test -race -count=20` uma goroutine que repete a cada 2 s continuaria
// batendo em servidores httptest já fechados depois do fim do teste, vazando
// goroutine e acusando corrida onde não há. Os testes chamam isto no
// t.Cleanup, antes de fechar os servidores.
func (c *Coordenador) Parar() { c.encerrar() }

// Reservar conduz a reserva atômica de um itinerário, implementando os nove
// passos da seção 7.1.
//
// Devolve a reserva criada e o itinerário resolvido, ou o erro de domínio que a
// borda traduz em código do PROTOCOL.md (seção 5.5).
func (c *Coordenador) Reservar(ctx context.Context, passageiro dominio.Passageiro, passageiroID string, itens []dominio.ItemReserva) (dominio.Reserva, dominio.Itinerario, error) {
	// Passo 1 — formato. Nada mudou no estado ainda, e nada muda se falhar.
	if err := dominio.ValidarItens(itens); err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}
	porEmpresa, err := c.agrupar(itens)
	if err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}

	// Passo 2 — exclusividade (D35). A marca sai em QUALQUER saída daqui para
	// baixo: erro, prazo esgotado, abort ou pânico. É o que o defer garante.
	if err := c.estado.MarcarReservaEmAndamento(passageiroID); err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}
	defer c.estado.LiberarReservaEmAndamento(passageiroID)

	// Passo 3 — carimbo (D24). Uma vez só, FORA do laço de tentativas: as três
	// tentativas da D36 compartilham o mesmo carimbo, e é isso que torna a
	// transação relativamente mais velha a cada disputa, impedindo inanição
	// (seção 8.5).
	carimbo := dominio.Carimbo{Lamport: c.relogio.AoCriarTransacao(), Empresa: c.empresa}

	var ultimo recusa
	for tentativa := 1; tentativa <= c.tentativas; tentativa++ {
		// Passo 4 — nova tentativa: txID próprio, mesmo carimbo (D36).
		txID, err := dominio.GerarIDTransacao(c.empresa)
		if err != nil {
			return dominio.Reserva{}, dominio.Itinerario{}, err
		}

		reserva, itinerario, motivo, err := c.tentar(ctx, txID, carimbo, passageiro, passageiroID, itens, porEmpresa)
		if err != nil {
			return dominio.Reserva{}, dominio.Itinerario{}, err
		}
		if motivo == nil {
			return reserva, itinerario, nil
		}
		ultimo = *motivo

		// Passo 6 — se o motivo foi PRECEDENCIA e ainda há tentativas, volta ao
		// passo 4 com o mesmo carimbo.
		//
		// Só PRECEDENCIA tenta de novo. Um AGUARDE que sobreviveu ao prazo
		// não: o prazo de votação já foi gasto esperando, e repetir a reserva
		// inteira seria esperar outro prazo pelo mesmo portador. Qualquer outro
		// motivo é definitivo e não se resolve tentando de novo.
		if ultimo.motivo != MotivoPrecedencia {
			break
		}
	}

	return dominio.Reserva{}, dominio.Itinerario{}, ultimo.erro()
}

// ReservarLedger é o Reservar do modo ledger (D54; seção 6.1 do
// PROJETO_P3.md): os nove passos do P2 com os acréscimos **[P3]** da seção
// 6.1 — grava PEDIDO_REGISTRADO, bloqueia o valor no contrato fora do lock,
// e só então entra na votação do 2PC.
//
// Recebe pedidoID e assinaturaBloquear já prontos: quem assina é o cliente,
// nunca o servidor (regra 9 do CLAUDE.md), e o pedido_id é gerado por ele
// também — esta função só retransmite. passageiroEndereco é o endereço já
// associado ao usuário (CARTEIRA_REGISTRADA, D47); o TCP v3 (fase P3-4) o
// lê de dominio.Usuario.Endereco antes de chamar isto. valorCentavos é o
// preço que o passageiro aceitou pagar, conferido contra a soma das pernas
// no passo 6.
//
// Método separado de Reservar, e não um parâmetro: a assinatura do P2 não
// muda (D54), e um Coordenador sem --ledger nunca precisa saber que este
// caminho existe.
func (c *Coordenador) ReservarLedger(ctx context.Context, passageiro dominio.Passageiro, passageiroID string, itens []dominio.ItemReserva, passageiroEndereco common.Address, pedidoID [32]byte, valorCentavos int, assinaturaBloquear []byte) (dominio.Reserva, dominio.Itinerario, error) {
	// Passo 1 — formato. Como no P2, mais a carteira do passageiro.
	if err := dominio.ValidarItens(itens); err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}
	porEmpresa, err := c.agrupar(itens)
	if err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}
	if passageiroEndereco == (common.Address{}) {
		return dominio.Reserva{}, dominio.Itinerario{}, dominio.ErrCarteiraNaoRegistrada
	}
	pedidoTexto := textoDoPedidoID(pedidoID)

	// Passo 2 — exclusividade (D35), como no P2.
	if err := c.estado.MarcarReservaEmAndamento(passageiroID); err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}
	defer c.estado.LiberarReservaEmAndamento(passageiroID)

	// Passo 3 — [P3] registrar o pedido: PEDIDO_REGISTRADO com fsync, antes
	// de qualquer E/S de rede (regra 3 do CLAUDE.md).
	if err := c.estado.RegistrarPedidoLedger(pedidoTexto, valorCentavos, c.empresa, assinaturaBloquear); err != nil {
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}

	// Passo 4 — [P3] bloquear, fora do lock (regra 2). Qualquer resultado
	// que não seja sucesso estorna e responde o erro: nenhum assento foi
	// tocado ainda.
	ctxBloquear, cancelar := context.WithTimeout(ctx, c.prazoLedger)
	_, err = c.ledger.Bloquear(ctxBloquear, pedidoID, passageiroEndereco, valorCentavos, c.empresa, assinaturaBloquear)
	cancelar()
	if err != nil {
		c.estornarPedido(pedidoTexto)
		return dominio.Reserva{}, dominio.Itinerario{}, err
	}

	// D31: ponto coord-apos-bloquear. O bloquear já teve recibo e nada mais
	// foi decidido — nem a votação começou.
	c.falha.Em(PontoCoordAposBloquear)

	// Passos 5 a 9 — carimbo, tentativas, votação, validação e commit, como
	// no P2 (passos 3 a 9 da seção 7.1), com a verificação do valor e os
	// avisos do ledger.
	carimbo := dominio.Carimbo{Lamport: c.relogio.AoCriarTransacao(), Empresa: c.empresa}

	var ultimo recusa
	for tentativa := 1; tentativa <= c.tentativas; tentativa++ {
		txID, err := dominio.GerarIDTransacao(c.empresa)
		if err != nil {
			return dominio.Reserva{}, dominio.Itinerario{}, err
		}

		reserva, itinerario, motivo, err := c.tentarLedger(ctx, txID, carimbo, passageiro, passageiroID, itens, porEmpresa, pedidoTexto, valorCentavos)
		if err != nil {
			return dominio.Reserva{}, dominio.Itinerario{}, err
		}
		if motivo == nil {
			return reserva, itinerario, nil
		}
		ultimo = *motivo
		if ultimo.motivo != MotivoPrecedencia {
			break
		}
	}

	// As tentativas se esgotaram sem confirmar: o pedido ainda está
	// BLOQUEADO, e ninguém mais vai decidir por ele — estorna aqui mesmo.
	c.estornarPedido(pedidoTexto)
	return dominio.Reserva{}, dominio.Itinerario{}, ultimo.erro()
}

// tentarLedger é o tentar do modo ledger: a mesma votação e validação do P2,
// mais a conferência do passo 6 **[P3]** (soma das pernas == valor
// bloqueado) e os avisos LEDGER_VINCULAR/LEDGER_ESTORNAR do passo 7/8.
func (c *Coordenador) tentarLedger(ctx context.Context, txID string, carimbo dominio.Carimbo, passageiro dominio.Passageiro, passageiroID string, itens []dominio.ItemReserva, porEmpresa map[string][]dominio.ItemReserva, pedidoID string, valorCentavos int) (dominio.Reserva, dominio.Itinerario, *recusa, error) {
	participantes := make([]string, 0, len(porEmpresa))
	for empresa := range porEmpresa {
		participantes = append(participantes, empresa)
	}
	sort.Strings(participantes)

	c.estado.MarcarTransacaoEmVotacao(txID)
	defer c.estado.LiberarTransacaoEmVotacao(txID)

	votos, falta := c.votar(ctx, txID, carimbo, passageiro, participantes, porEmpresa, true)
	c.falha.Em(PontoCoordAposPreparar)

	if falta != nil {
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		return dominio.Reserva{}, dominio.Itinerario{}, falta, nil
	}

	pernas := make([]dominio.Perna, 0, len(itens))
	for _, empresa := range participantes {
		pernas = append(pernas, votos[empresa]...)
	}
	pernas = ordenarPernas(pernas, itens)

	if err := dominio.ValidarEncadeamento(pernas); err != nil {
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		return dominio.Reserva{}, dominio.Itinerario{}, &recusa{definitivo: err}, nil
	}

	// Passo 6 [P3]: a soma dos preços das pernas devolvidas tem de ser igual
	// ao valor bloqueado — senão alguém pagaria diferente do que reservou.
	soma := 0
	for _, p := range pernas {
		soma += p.PrecoCentavos
	}
	if soma != valorCentavos {
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		return dominio.Reserva{}, dominio.Itinerario{}, &recusa{definitivo: dominio.ErrItinerarioInvalido}, nil
	}

	// Passo 8 — ponto de commit, vinculado ao pedido do ledger (D50).
	reserva, itinerario, avisoVincular, err := c.estado.ConfirmarReservaLedger(txID, passageiroID, pedidoID, participantes, itens, pernas, time.Now().In(dominio.FusoDasCidades()))
	if err != nil {
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		if errors.Is(err, dominio.ErrFalhaNoLog) {
			return dominio.Reserva{}, dominio.Itinerario{}, nil, err
		}
		return dominio.Reserva{}, dominio.Itinerario{}, &recusa{definitivo: err}, nil
	}
	c.anotar(txID, carimbo, "CONFIRMAR")

	c.falha.Em(PontoCoordAposDecidir)

	// D31: ponto coord-antes-de-vincular. DECISAO_CONFIRMAR e o aviso
	// LEDGER_VINCULAR já estão no log com fsync; a entrega ainda não
	// começou.
	c.falha.Em(PontoCoordAntesDeVincular)

	// Fase 2 em segundo plano, como no P2, mais a entrega do vincular ao
	// ledger (seção 6.1, passo 9).
	go c.confirmarTodos(txID, participantes)
	if avisoVincular != nil {
		go c.entregarAvisoLedger(*avisoVincular)
	}

	return reserva, itinerario, nil, nil
}

// estornarPedido grava o aviso LEDGER_ESTORNAR (D50) e dispara a entrega.
// Chamado em todo caminho de abort do RESERVAR com ledger — passo 4, 6, 7 e
// o esgotamento das tentativas —, nunca em mais de um por pedido (seção
// 6.2): quem já confirmou nunca passa por aqui, porque
// ConfirmarReservaLedger já apagou o pedido de pedidosRegistrados.
func (c *Coordenador) estornarPedido(pedidoID string) {
	aviso, err := c.estado.AvisoLedgerEstornar(pedidoID)
	if err != nil {
		return
	}
	go c.entregarAvisoLedger(aviso)
}

// entregarAvisoLedger entrega um aviso de ledger (LEDGER_VINCULAR,
// LEDGER_ESTORNAR ou LEDGER_CANCELAR_POR_CARONA) com retentativa sem limite
// (D41), no mesmo molde do outbox do Entregador — mas chamado só pelo
// próprio Coordenador, porque só ele conhece o pedido recém-criado no
// instante em que nasce. A retomada do boot (seção 9.3) passa pelo
// Entregador normalmente, via Estado.AvisosPendentes.
func (c *Coordenador) entregarAvisoLedger(a dominio.Aviso) {
	for {
		if c.base.Err() != nil {
			return
		}
		ctx, cancelar := context.WithTimeout(c.base, c.prazoLedger)
		err := entregarAoLedger(ctx, c.ledger, c.estado, a)
		cancelar()
		if err == nil {
			_ = c.estado.AvisoEntregue(a.ID)
			return
		}
		select {
		case <-c.base.Done():
			return
		case <-time.After(c.prazoLedger):
		}
	}
}

// CancelarReservaLedger é o CancelarReserva do modo ledger (D54; seção 7.1
// do PROJETO_P3.md): valida posse e situação como no P2, mas sem o prazo do
// passageiro — o contrato já decidiu (D52) —, retransmite `cancelar` fora do
// lock e só then aplica localmente.
func (c *Coordenador) CancelarReservaLedger(ctx context.Context, reservaID, passageiroID string, assinaturaCancelar []byte) ([]dominio.Aviso, error) {
	r, ok := c.estado.Reserva(reservaID)
	if !ok {
		return nil, fmt.Errorf("%w: %q", dominio.ErrReservaNaoEncontrada, reservaID)
	}
	if r.PassageiroID != passageiroID {
		return nil, fmt.Errorf("%w: reserva %q", dominio.ErrNaoEDono, reservaID)
	}
	if !r.Ativa {
		return nil, fmt.Errorf("%w: %q", dominio.ErrReservaJaCancelada, reservaID)
	}

	ctxLedger, cancelar := context.WithTimeout(ctx, c.prazoLedger)
	_, err := c.ledger.Cancelar(ctxLedger, reservaID, assinaturaCancelar)
	cancelar()
	if err != nil {
		return nil, err
	}

	avisos, errLocal := c.estado.CancelarReservaLedger(reservaID, passageiroID)
	if errLocal != nil {
		if errors.Is(errLocal, dominio.ErrReservaJaCancelada) {
			// O ledger já confirmou o cancelamento; a reserva local já
			// estava cancelada por outro caminho (ex.: cascata de
			// AvisarCaronaCanceladaLedger concorrente) — os dois lados já
			// concordam, não é uma falha de verdade.
			return nil, nil
		}
		return nil, errLocal
	}
	return avisos, nil
}

// tarefaConclusao é a liberação periódica da seção 6.6: percorre as reservas
// ativas cuja chegada já passou, lê a situação no ledger e chama `concluir`
// nas que estão VINCULADO. Devolve só quando o contexto base é cancelado
// (ver Parar); o boot a dispara numa goroutine.
func (c *Coordenador) tarefaConclusao() {
	for {
		select {
		case <-c.base.Done():
			return
		case <-time.After(c.intervaloConclusao):
		}
		for _, r := range c.estado.ReservasParaConcluir(time.Now().In(dominio.FusoDasCidades())) {
			ctxLeitura, cancelarLeitura := context.WithTimeout(c.base, c.prazoLedger)
			situacao, err := c.ledger.SituacaoDaViagem(ctxLeitura, r.ID)
			cancelarLeitura()
			if err == nil && situacao == ledger.SituacaoVinculado {
				ctxEscrita, cancelarEscrita := context.WithTimeout(c.base, c.prazoLedger)
				_, _ = c.ledger.Concluir(ctxEscrita, r.ID)
				cancelarEscrita()
			}
		}
	}
}

// tentar executa uma tentativa: votação, validação do coordenador e commit.
//
// Devolve (reserva, itinerário, nil, nil) quando confirma, e
// (zero, zero, &recusa, nil) quando a tentativa não obteve unanimidade — caso
// em que o ABORTAR já foi disparado em segundo plano. O último retorno é só
// para falha que não é recusa, como erro de log ou de geração de ID.
func (c *Coordenador) tentar(ctx context.Context, txID string, carimbo dominio.Carimbo, passageiro dominio.Passageiro, passageiroID string, itens []dominio.ItemReserva, porEmpresa map[string][]dominio.ItemReserva) (dominio.Reserva, dominio.Itinerario, *recusa, error) {
	participantes := make([]string, 0, len(porEmpresa))
	for empresa := range porEmpresa {
		participantes = append(participantes, empresa)
	}
	// Ordem explícita: a lista vai no PREPARAR e é guardada pelos participantes
	// para a terminação cooperativa (D38). Iteração de mapa é aleatória em Go, e
	// uma lista em ordem diferente a cada tentativa tornaria o log e os testes
	// instáveis.
	sort.Strings(participantes)

	// A transação passa a existir na memória do coordenador (seção 4.6), e é
	// isto que faz a consulta da seção 4.6 da API responder EM_ANDAMENTO
	// enquanto não há decisão. A marca sai em qualquer saída daqui para baixo,
	// e sempre **depois** do ponto de commit: assim nunca existe um instante em
	// que a transação não esteja nem em votação nem decidida, que é o instante
	// em que um participante em dúvida ouviria ABORTADA sobre algo confirmado.
	//
	// Não sobrevive a um reboot, de propósito: é exatamente o que o abort
	// presumido assume (D23) e o que a seção 9.3 registra como "transação em
	// andamento: não existe, estava só na memória".
	c.estado.MarcarTransacaoEmVotacao(txID)
	defer c.estado.LiberarTransacaoEmVotacao(txID)

	// Passo 5 — votação.
	votos, falta := c.votar(ctx, txID, carimbo, passageiro, participantes, porEmpresa, false)

	// D31: ponto coord-apos-preparar (TF1). Todos os PREPARAR foram enviados e
	// respondidos, e nenhuma decisão foi tomada nem gravada — o coordenador não
	// grava nada antes de decidir (D23). É o estado mais delicado do 2PC: os
	// donos têm assentos em espera e o destino da transação existe apenas nesta
	// memória, que a queda leva embora. Quem resolve é o abort presumido, na
	// volta.
	c.falha.Em(PontoCoordAposPreparar)

	// Passo 6 — fim da votação sem unanimidade.
	if falta != nil {
		// O ABORTAR vai em segundo plano e a decisão NÃO é gravada: quem não
		// receber descobre consultando (D23, abort presumido). Não esperamos por
		// ele, porque o passageiro não precisa esperar para receber a recusa.
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		return dominio.Reserva{}, dominio.Itinerario{}, falta, nil
	}

	// Passo 7 — validação do coordenador (D34), sobre as pernas AUTORITATIVAS
	// devolvidas nos votos, e não sobre o resultado da busca, que pode estar
	// desatualizado. Fora do lock: é função pura sobre cópias.
	pernas := make([]dominio.Perna, 0, len(itens))
	for _, empresa := range participantes {
		pernas = append(pernas, votos[empresa]...)
	}
	// Na ordem em que o passageiro pediu, e não na ordem em que os votos
	// chegaram: eles vêm agrupados por empresa, e a ordem das empresas não é a
	// ordem da viagem.
	pernas = ordenarPernas(pernas, itens)

	if err := dominio.ValidarEncadeamento(pernas); err != nil {
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		// Sem nova tentativa: o itinerário não melhora tentando de novo.
		return dominio.Reserva{}, dominio.Itinerario{}, &recusa{definitivo: err}, nil
	}

	// Passo 8 — ponto de commit. A sobreposição (passo 4 do P1) é conferida
	// dentro da mesma seção crítica que grava, pela regra 5.
	reserva, itinerario, err := c.estado.ConfirmarReserva(txID, passageiroID, participantes, itens, pernas, time.Now().In(dominio.FusoDasCidades()))
	if err != nil {
		c.abortarTodos(txID, participantes)
		c.anotar(txID, carimbo, "ABORTAR")
		if errors.Is(err, dominio.ErrFalhaNoLog) {
			// Falha de disco não é recusa de negócio: sobe como erro.
			return dominio.Reserva{}, dominio.Itinerario{}, nil, err
		}
		return dominio.Reserva{}, dominio.Itinerario{}, &recusa{definitivo: err}, nil
	}
	c.anotar(txID, carimbo, "CONFIRMAR")

	// D31: ponto coord-apos-decidir (TF2). O DECISAO_CONFIRMAR já está no log
	// com fsync e nenhum CONFIRMAR saiu. A reserva existe, mas o passageiro
	// perde o OK, que ainda nem foi escrito: é o efeito clássico de o cliente
	// não saber o resultado de uma operação que deu certo. A decisão gravada
	// chega de todo jeito, pela retomada da fase 2 (seção 9.3).
	c.falha.Em(PontoCoordAposDecidir)

	// Passo 9 — fase 2 em segundo plano. O passageiro recebe OK antes de ela
	// terminar, e isso é seguro: a decisão já está gravada com fsync e será
	// levada a todos os participantes, inclusive depois de uma queda (seção
	// 9.3). Enquanto o CONFIRMAR não chega, o assento está em PREPARADO, que já
	// conta como ocupado.
	go c.confirmarTodos(txID, participantes)

	return reserva, itinerario, nil, nil
}

// votar é o passo 5: PREPARAR em paralelo a cada participante, com um prazo
// único para o leque inteiro (D41).
//
// Devolve as pernas de cada voto SIM e, se não houve unanimidade, a recusa que
// explica por quê.
//
// Nenhum lock é segurado aqui (regra 2) — e isso não é só disciplina: o
// participante local adquire o MESMO mutex do estado, então fazer a votação com
// o lock preso seria deadlock imediato, não apenas lentidão.
func (c *Coordenador) votar(ctx context.Context, txID string, carimbo dominio.Carimbo, passageiro dominio.Passageiro, participantes []string, porEmpresa map[string][]dominio.ItemReserva, exigirCarteira bool) (map[string][]dominio.Perna, *recusa) {
	ctx, cancelar := context.WithTimeout(ctx, c.prazoVotacao)
	defer cancelar()

	type resultado struct {
		empresa  string
		resposta RespostaPreparar
		err      error
	}
	// Capacidade igual ao número de participantes: nenhuma goroutine fica presa
	// ao escrever, mesmo que o laço abaixo já tenha desistido pelo prazo.
	respostas := make(chan resultado, len(participantes))

	for _, empresa := range participantes {
		pedido := dominio.PedidoPreparacao{
			TxID:           txID,
			Coordenador:    c.empresa,
			Participantes:  participantes,
			Carimbo:        carimbo,
			Passageiro:     passageiro,
			Itens:          porEmpresa[empresa],
			ExigirCarteira: exigirCarteira,
		}
		go func(empresa string) {
			r, err := c.prepararComRepeticao(ctx, empresa, pedido)
			respostas <- resultado{empresa: empresa, resposta: r, err: err}
		}(empresa)
	}

	// Esperamos **todas** as goroutines, sem um caso de ctx.Done() aqui. Elas
	// já respeitam o prazo: prepararComRepeticao retorna em ctx.Done(), e toda
	// implementação de Rede recebe o mesmo ctx (seção 5.4). Desistir aqui em
	// paralelo com elas faria a distinção da seção 5.2 da API —
	// EMPRESA_INDISPONIVEL quando alguém não respondeu, DISPUTA_PERDIDA quando
	// todos responderam e o último pedia para esperar — depender de quem
	// ganhasse a corrida entre o ctx e o canal.
	pernas := make(map[string][]dominio.Perna, len(participantes))
	for range participantes {
		r := <-respostas
		switch {
		case r.err != nil:
			// A goroutine só desiste quando o prazo acaba, então um erro aqui
			// significa empresa indisponível (D30): ela não respondeu dentro
			// do prazo de votação.
			return pernas, &recusa{motivo: MotivoTransacaoAbortada, indisponivel: r.empresa}
		case r.resposta.Voto == VotoSim:
			pernas[r.empresa] = r.resposta.Pernas
		case r.resposta.Voto == VotoAguarde:
			// O prazo acabou e este participante ainda pedia para esperar: ele
			// respondeu, então não é empresa indisponível. É a outra metade da
			// distinção da seção 5.2 da API.
			return pernas, &recusa{
				aguardePendente: true,
				empresa:         r.empresa,
				caronaID:        r.resposta.CaronaID,
				trecho:          r.resposta.Trecho,
			}
		default:
			// NÃO, com o motivo da seção 5.2.
			return pernas, &recusa{
				motivo:   r.resposta.Motivo,
				empresa:  r.empresa,
				caronaID: r.resposta.CaronaID,
				trecho:   r.resposta.Trecho,
			}
		}
	}
	return pernas, nil
}

// prepararComRepeticao envia o PREPARAR a uma empresa e repete enquanto houver
// prazo, conforme o passo 5.
//
// Dois casos pedem repetição, por motivos diferentes:
//
//   - AGUARDE: esta transação é mais velha que todos os portadores do
//     assento, e o dono pede que o coordenador volte depois (wait-die, seção
//     8.2). Esperar não prende o handler nem o lock do dono: ele responde na
//     hora e nós voltamos em 200 ms (D41);
//   - falha de comunicação: o PREPARAR é idempotente pelo txID (D28, regra 6),
//     e a falha pode ter sido só da resposta — o participante pode já estar em
//     PREPARADO. Repetir é seguro e é o que recupera uma resposta perdida.
func (c *Coordenador) prepararComRepeticao(ctx context.Context, empresa string, pedido dominio.PedidoPreparacao) (RespostaPreparar, error) {
	for {
		r, err := c.preparar(ctx, empresa, pedido)
		switch {
		case err == nil && r.Voto != VotoAguarde:
			return r, nil
		case err != nil && ehViolacao(err):
			// 409 encerra a repetição: violação de protocolo não se corrige
			// repetindo (seção 1.3 da API).
			return RespostaPreparar{}, err
		}

		select {
		case <-ctx.Done():
			if err != nil {
				return RespostaPreparar{}, err
			}
			// Último AGUARDE vira a resposta: o prazo acabou esperando.
			return r, nil
		case <-time.After(c.prazoAguarde):
		}
	}
}

// preparar manda o PREPARAR a uma empresa, pela rede ou localmente.
//
// Quando a empresa é a própria, o participante é chamado **direto**, pelo mesmo
// código, sem passar pela rede (D21): uma empresa não faz HTTP contra si mesma.
// A chamada adquire o lock do estado do jeito normal, como qualquer outra.
func (c *Coordenador) preparar(ctx context.Context, empresa string, pedido dominio.PedidoPreparacao) (RespostaPreparar, error) {
	if empresa == c.empresa {
		return c.participante.Preparar(pedido)
	}
	return c.rede.Preparar(ctx, empresa, pedido)
}

// Recuperar é a segunda tarefa da seção 9.3: "reserva confirmada e não
// concluída → retoma a fase 2". O boot a chama depois do replay e depois de
// abrir as portas (seção 9.2, passo 5). Devolve quantas reservas retomou.
//
// É o passo 4 do argumento de atomicidade da seção 7.4 — "decisão gravada
// sempre chega" — estendido à queda do próprio coordenador. Sem isto, um
// coordenador que grava DECISAO_CONFIRMAR e cai antes de mandar o CONFIRMAR
// deixaria os participantes em PREPARADO sem que ninguém mais fosse levar a
// decisão a eles.
//
// Reaproveita confirmarTodos, que é o mesmo laço da fase 2 normal: a retomada
// não é um caminho novo, é o caminho de sempre recomeçado. Repetir um
// CONFIRMAR para quem já confirmou é idempotente (D28, regra 6), e quem já
// concluiu nem entra na lista.
func (c *Coordenador) Recuperar() int {
	pendentes := c.estado.ReservasNaoConcluidas()
	for _, r := range pendentes {
		go c.confirmarTodos(r.ID, r.Participantes)
	}
	return len(pendentes)
}

// RecuperarLedger retoma as duas linhas de recuperação da seção 6.5 do
// PROJETO_P3.md que o Recuperar do P2 não cobre:
//
//   - pedido com PEDIDO_REGISTRADO sem decisão → estorna (abort presumido
//     estendido ao ledger). A entrega do LEDGER_ESTORNAR já começa aqui
//     mesmo, como em ReservarLedger.
//   - reserva ativa cuja viagem já está CANCELADO no ledger → grava
//     CANCELAMENTO_DECIDIDO localmente e segue a D39. Os avisos
//     CANCELAR_PERNAS recém-criados voltam para quem chamou entregar pelo
//     Entregador (regra 2) — eles não são avisos de ledger, e por isso não
//     passam por entregarAvisoLedger.
//
// O boot chama isto depois do replay, só quando sobe com --ledger.
func (c *Coordenador) RecuperarLedger(ctx context.Context) (estornados, reconciliadas int, avisos []dominio.Aviso) {
	for _, pedidoID := range c.estado.PedidosLedgerPendentes() {
		c.estornarPedido(pedidoID)
		estornados++
	}

	for _, r := range c.estado.ReservasLedgerAtivas() {
		ctxLedger, cancelar := context.WithTimeout(ctx, c.prazoLedger)
		situacao, err := c.ledger.SituacaoDaViagem(ctxLedger, r.ID)
		cancelar()
		if err != nil || situacao != ledger.SituacaoCancelado {
			continue
		}
		novos, err := c.estado.ReconciliarCancelamentoLedger(r.ID)
		if err != nil {
			continue
		}
		reconciliadas++
		avisos = append(avisos, novos...)
	}
	return estornados, reconciliadas, avisos
}

// confirmarTodos é a fase 2 (passo 9): CONFIRMAR a todos os participantes,
// repetindo a cada PrazoFase2 até cada um confirmar o recebimento, e então
// gravar CONCLUIDA.
//
// A repetição é "sem limite" (D41) porque a decisão já está gravada e **tem**
// de chegar: é o passo 4 do argumento de atomicidade da seção 7.4. Só duas
// coisas a encerram: o servidor terminar (ver Parar) e um 409, que a seção 1.3
// da API trata como exceção em qualquer recurso.
func (c *Coordenador) confirmarTodos(txID string, participantes []string) {
	falta := make(map[string]bool, len(participantes))
	for _, empresa := range participantes {
		falta[empresa] = true
	}

	for len(falta) > 0 {
		for empresa := range falta {
			if c.base.Err() != nil {
				return
			}
			ctx, cancelar := context.WithTimeout(c.base, c.prazoFase2)
			var err error
			if empresa == c.empresa {
				_, err = c.participante.Confirmar(txID)
			} else {
				_, err = c.rede.Confirmar(ctx, empresa, txID)
			}
			cancelar()
			switch {
			case err == nil:
				delete(falta, empresa)
				// D31: ponto coord-durante-confirmar (TF3). Está depois de
				// **cada** confirmação recebida e por isso dispara na primeira:
				// a queda não devolve o controle. O estado que ele produz é um
				// dono em CONFIRMADO e os demais em PREPARADO — que parece
				// inconsistente e não é, porque a I-P2-5 só vale após a
				// quiescência. A retomada reenvia a todos, e quem já confirmou
				// responde de novo, idempotente (D28, regra 6).
				c.falha.Em(PontoCoordDuranteConfirmar)

			case ehViolacao(err):
				// 409 encerra a repetição (seção 1.3 da API), aqui como em
				// abortarTodos e no passo 5. Pela seção 7.4 ele nunca deveria
				// acontecer — um CONFIRMAR recusado significa que decidimos
				// confirmar sem unanimidade —, e justamente por isso insistir
				// seria o pior caminho: repetir de 2 em 2 s, para sempre, um
				// pedido que o outro lado já provou incoerente, enquanto o
				// registro dele enche de linhas de violação. Quem recebeu já
				// gravou a violação (middleware da federação) e a nossa linha
				// "→ 409" está no registro desta ponta; o que falta é parar.
				//
				// O participante sai de falta como se tivesse confirmado, para
				// que a transação seja concluída e a goroutine termine: a
				// divergência já existe e não é esta repetição que a conserta.
				// Ela aparece para o teste na I-P2-2, que é onde tem de
				// aparecer.
				delete(falta, empresa)
			}
		}
		if len(falta) == 0 {
			break
		}
		select {
		case <-c.base.Done():
			return
		case <-time.After(c.prazoFase2):
		}
	}

	// Todos confirmaram: a transação acabou.
	//
	// Sem carimbo: a fase 2 não disputa nada, e a retomada do boot (Recuperar)
	// nem sequer o conhece — o carimbo é da transação em votação, e a reserva
	// gravada não o guarda. O registro omite o carimbo zerado.
	_ = c.estado.ConcluirReserva(txID)
	c.anotar(txID, dominio.Carimbo{}, "CONCLUIDA")
}

// abortarTodos leva a decisão de abortar aos participantes, em segundo plano.
//
// O abort NÃO é gravado (D23): quem não receber descobre a decisão perguntando,
// e um PREPARAR atrasado que chegue depois recebe NÃO porque o abortar grava um
// veto no participante que não conhecia a transação (D38). Por isso a
// repetição aqui é só "enquanto o servidor estiver no ar", e não "até
// confirmar" como na fase 2.
func (c *Coordenador) abortarTodos(txID string, participantes []string) {
	for _, empresa := range participantes {
		empresa := empresa
		go func() {
			for {
				if c.base.Err() != nil {
					return
				}
				ctx, cancelar := context.WithTimeout(c.base, c.prazoFase2)
				var err error
				if empresa == c.empresa {
					_, err = c.participante.Abortar(txID)
				} else {
					_, err = c.rede.Abortar(ctx, empresa, txID)
				}
				cancelar()
				if err == nil || ehViolacao(err) {
					return
				}
				select {
				case <-c.base.Done():
					return
				case <-time.After(c.prazoFase2):
				}
			}
		}()
	}
}

// agrupar separa as pernas pedidas por empresa dona, pelo prefixo do
// identificador da carona (D27; passo 4 da seção 7.1).
//
// A empresa dona sai do próprio identificador, sem perguntar a ninguém: é o que
// torna o agrupamento uma operação local, e é por isso que os IDs levam
// prefixo. O resultado da busca informava a empresa de cada perna, mas o
// RESERVAR do cliente não a devolve, e não precisa.
func (c *Coordenador) agrupar(itens []dominio.ItemReserva) (map[string][]dominio.ItemReserva, error) {
	porEmpresa := make(map[string][]dominio.ItemReserva)
	for _, item := range itens {
		empresa, err := dominio.EmpresaDoID(item.CaronaID)
		if err != nil {
			return nil, err
		}
		if !c.consorcio[empresa] {
			return nil, fmt.Errorf("%w: %q não é do consórcio", dominio.ErrEmpresaInvalida, empresa)
		}
		porEmpresa[empresa] = append(porEmpresa[empresa], item)
	}
	return porEmpresa, nil
}

// anotar escreve a linha de decisão no registro de operações (D19). Fora de
// qualquer seção crítica, como manda a decisão.
func (c *Coordenador) anotar(txID string, carimbo dominio.Carimbo, decisao string) {
	if c.registro != nil {
		c.registro.Decisao(txID, carimbo, decisao)
	}
}

// ordenarPernas põe as pernas devolvidas pelos participantes na ordem do
// itinerário.
//
// Faz falta porque os votos chegam agrupados por empresa, e a lista de
// participantes está em ordem alfabética — que não tem nada a ver com a ordem
// da viagem. O encadeamento (passo 7) só faz sentido na ordem das pernas, e
// quem a conhece é o **pedido do passageiro**, cuja lista de itens já foi
// validada no passo 1 e atravessa o algoritmo inteira para isso.
//
// Ordenar pelo horário de partida seria tentador e estaria errado: um
// participante malicioso ou com defeito poderia devolver horários que
// reordenassem o itinerário e fizessem passar um encadeamento que o passageiro
// não pediu.
func ordenarPernas(pernas []dominio.Perna, ordem []dominio.ItemReserva) []dominio.Perna {
	posicao := make(map[string]int, len(ordem))
	for i, item := range ordem {
		posicao[item.CaronaID] = i
	}
	emOrdem := append([]dominio.Perna(nil), pernas...)
	sort.SliceStable(emOrdem, func(i, j int) bool {
		return posicao[emOrdem[i].CaronaID] < posicao[emOrdem[j].CaronaID]
	})
	return emOrdem
}

// recusa é o motivo pelo qual uma tentativa não confirmou, guardado para que o
// laço de tentativas decida entre tentar de novo e responder ao passageiro.
type recusa struct {
	motivo   string
	empresa  string
	caronaID string
	trecho   int
	// indisponivel é a empresa que não respondeu, quando foi esse o motivo.
	indisponivel string
	// aguardePendente é o oposto de indisponivel: o prazo de votação acabou e
	// o participante **respondeu**, pedindo para esperar. É o que a seção 5.2
	// da API usa para distinguir EMPRESA_INDISPONIVEL (alguém não respondeu)
	// de DISPUTA_PERDIDA (todos responderam, e o último pedia para esperar).
	aguardePendente bool
	// definitivo é o erro de domínio quando a recusa não veio de um voto, e sim
	// da validação do coordenador (passo 7) ou do commit.
	definitivo error
}

// erro traduz a recusa no erro de domínio que a borda converte em código do
// PROTOCOL.md (seção 5.5; tabela da seção 5.2 da API).
func (r recusa) erro() error {
	if r.definitivo != nil {
		return r.definitivo
	}
	switch r.motivo {
	case MotivoSemAssento:
		return &dominio.ErroSemAssento{CaronaID: r.caronaID, IndiceTrecho: r.trecho}
	case MotivoCaronaNaoEncontrada:
		return fmt.Errorf("%w: %q", dominio.ErrCaronaNaoEncontrada, r.caronaID)
	case MotivoCaronaCancelada:
		return fmt.Errorf("%w: %q", dominio.ErrCaronaCancelada, r.caronaID)
	case MotivoItinerarioInvalido:
		return fmt.Errorf("%w: recusado por %q", dominio.ErrItinerarioInvalido, r.empresa)
	case MotivoPrecedencia:
		// As três tentativas da D36 se esgotaram: a transação perdeu a disputa
		// toda vez, e tentar de novo não a tornaria mais velha do que já é
		// (seção 8.5).
		return fmt.Errorf("%w: carona %q, trecho %d", dominio.ErrDisputaPerdida, r.caronaID, r.trecho)
	default:
		// O prazo de votação acabou com um AGUARDE pendente: todos
		// responderam, e o último pedia para esperar. É a espera por uma
		// transação em dúvida da seção 8.5, e a seção 5.2 da API manda
		// distingui-la de empresa fora do ar.
		if r.aguardePendente {
			return fmt.Errorf("%w: %q ainda pedia para esperar quando o prazo acabou", dominio.ErrDisputaPerdida, r.empresa)
		}
		// Inclui TRANSACAO_ABORTADA e o prazo esgotado: alguma empresa não
		// respondeu, ou respondeu que a transação já estava abortada ali porque
		// a rede atrasou a ponto de alguém consultar antes (seção 5.2 da API).
		// Nenhum assento fica preso: o ABORTAR já foi disparado.
		if r.indisponivel != "" {
			return fmt.Errorf("%w: %q", dominio.ErrEmpresaIndisponivel, r.indisponivel)
		}
		return dominio.ErrEmpresaIndisponivel
	}
}
