package ledger

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"vaijunto/internal/ledger/contrato"
)

// TxIDHash é o mesmo hash que o contrato usa para indexar txID
// (keccak256(bytes(txID))): a única implementação deste lado (regra 11 do
// CLAUDE.md vale para os digests assinados; aqui é só o índice do mapa, mas
// fica num só lugar pela mesma razão).
func TxIDHash(txID string) [32]byte {
	return crypto.Keccak256Hash([]byte(txID))
}

// LancamentoSaldo é um movimento do extrato reconstruído só a partir dos
// eventos (seção 10, comando "saldo"): nenhuma leitura de saldo "crua" entra
// aqui, de propósito, para que a soma dos lançamentos possa ser conferida
// contra Saldo.
type LancamentoSaldo struct {
	Bloco         uint64
	Tipo          string
	DeltaCentavos int
	Referencia    string
}

// ExtratoDeSaldo reconstrói os lançamentos de endereco a partir dos seis
// eventos que movem dinheiro (Emitido, Transferido, Bloqueado, Estornado,
// Pago, ViagemCancelada), em ordem de bloco. ViagemCancelada não carrega
// endereço nem valor: para cada ocorrência, o pedido (ainda com passageiro e
// valor intactos após o cancelamento) é consultado para saber se a devolução
// foi para endereco.
func (l *Ledger) ExtratoDeSaldo(ctx context.Context, endereco common.Address) ([]LancamentoSaldo, error) {
	var lancamentos []LancamentoSaldo
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		opts := &bind.FilterOpts{Start: 0, Context: ctx}

		itEmitido, err := c.FilterEmitido(opts, []common.Address{endereco})
		if err != nil {
			return err
		}
		for itEmitido.Next() {
			ev := itEmitido.Event
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "EMITIDO",
				DeltaCentavos: int(ev.Valor.Int64()), Referencia: ev.Empresa,
			})
		}
		if err := itEmitido.Error(); err != nil {
			return err
		}
		itEmitido.Close()

		itEnviado, err := c.FilterTransferido(opts, []common.Address{endereco}, nil)
		if err != nil {
			return err
		}
		for itEnviado.Next() {
			ev := itEnviado.Event
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "TRANSFERIDO_ENVIADO",
				DeltaCentavos: -int(ev.Valor.Int64()), Referencia: ev.Para.Hex(),
			})
		}
		if err := itEnviado.Error(); err != nil {
			return err
		}
		itEnviado.Close()

		itRecebido, err := c.FilterTransferido(opts, nil, []common.Address{endereco})
		if err != nil {
			return err
		}
		for itRecebido.Next() {
			ev := itRecebido.Event
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "TRANSFERIDO_RECEBIDO",
				DeltaCentavos: int(ev.Valor.Int64()), Referencia: ev.De.Hex(),
			})
		}
		if err := itRecebido.Error(); err != nil {
			return err
		}
		itRecebido.Close()

		itBloqueado, err := c.FilterBloqueado(opts, nil, []common.Address{endereco})
		if err != nil {
			return err
		}
		for itBloqueado.Next() {
			ev := itBloqueado.Event
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "BLOQUEADO",
				DeltaCentavos: -int(ev.Valor.Int64()), Referencia: fmt.Sprintf("%x", ev.PedidoID),
			})
		}
		if err := itBloqueado.Error(); err != nil {
			return err
		}
		itBloqueado.Close()

		itEstornado, err := c.FilterEstornado(opts, nil, []common.Address{endereco})
		if err != nil {
			return err
		}
		for itEstornado.Next() {
			ev := itEstornado.Event
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "ESTORNADO",
				DeltaCentavos: int(ev.Valor.Int64()), Referencia: fmt.Sprintf("%x", ev.PedidoID),
			})
		}
		if err := itEstornado.Error(); err != nil {
			return err
		}
		itEstornado.Close()

		itPago, err := c.FilterPago(opts, nil, []common.Address{endereco})
		if err != nil {
			return err
		}
		for itPago.Next() {
			ev := itPago.Event
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "PAGO",
				DeltaCentavos: int(ev.Valor.Int64()), Referencia: ev.TxID,
			})
		}
		if err := itPago.Error(); err != nil {
			return err
		}
		itPago.Close()

		itCancelada, err := c.FilterViagemCancelada(opts, nil)
		if err != nil {
			return err
		}
		for itCancelada.Next() {
			ev := itCancelada.Event
			pedidoID, err := c.PedidoDaViagem(&bind.CallOpts{Context: ctx}, ev.TxIDHash)
			if err != nil {
				return err
			}
			pedido, err := c.Pedidos(&bind.CallOpts{Context: ctx}, pedidoID)
			if err != nil {
				return err
			}
			if pedido.Passageiro != endereco {
				continue
			}
			lancamentos = append(lancamentos, LancamentoSaldo{
				Bloco: ev.Raw.BlockNumber, Tipo: "VIAGEM_CANCELADA",
				DeltaCentavos: int(pedido.Valor.Int64()), Referencia: ev.TxID,
			})
		}
		if err := itCancelada.Error(); err != nil {
			return err
		}
		itCancelada.Close()

		return nil
	})
	return lancamentos, err
}

// EventoItinerario é uma mudança de situação na linha do tempo de um
// itinerário (seção 10, comando "itinerario").
type EventoItinerario struct {
	Bloco   uint64
	Tipo    string
	Detalhe string
}

// Itinerario é o que o comando "itinerario" do vjauditor mostra: o pedido,
// as pernas vinculadas e a linha do tempo de eventos, reconstruídos só dos
// eventos e das leituras do contrato.
type Itinerario struct {
	PedidoID [32]byte
	Pedido   Pedido
	Pernas   []Perna
	Eventos  []EventoItinerario
}

// ErrItinerarioNaoEncontrado: nenhum vincular ligou esse txID a um pedido.
var ErrItinerarioNaoEncontrado = fmt.Errorf("ledger: itinerario nao encontrado")

// ItinerarioDaViagem busca, só pelos nós do ledger, o pedido, as pernas e a
// linha do tempo completa da viagem txID (D55).
func (l *Ledger) ItinerarioDaViagem(ctx context.Context, txID string) (Itinerario, error) {
	var it Itinerario
	txIDHash := TxIDHash(txID)

	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		pedidoID, err := c.PedidoDaViagem(&bind.CallOpts{Context: ctx}, txIDHash)
		if err != nil {
			return err
		}
		if pedidoID == ([32]byte{}) {
			return ErrItinerarioNaoEncontrado
		}
		it.PedidoID = pedidoID

		p, err := c.Pedidos(&bind.CallOpts{Context: ctx}, pedidoID)
		if err != nil {
			return err
		}
		it.Pedido = Pedido{
			Passageiro: p.Passageiro, Coordenador: p.Coordenador,
			ValorCentavos: int(p.Valor.Int64()), Situacao: Situacao(p.Situacao), TxID: p.TxID,
			Partida: time.Unix(int64(p.Partida), 0).UTC(), Chegada: time.Unix(int64(p.Chegada), 0).UTC(),
		}

		pernas, err := c.PernasDe(&bind.CallOpts{Context: ctx}, pedidoID)
		if err != nil {
			return err
		}
		it.Pernas = make([]Perna, len(pernas))
		for i, perna := range pernas {
			it.Pernas[i] = Perna{
				CaronaID: perna.CaronaID, Empresa: perna.Empresa, Motorista: perna.Motorista,
				ValorCentavos: int(perna.Valor.Int64()),
				Partida:       time.Unix(int64(perna.Partida), 0).UTC(),
				Chegada:       time.Unix(int64(perna.Chegada), 0).UTC(),
			}
		}

		opts := &bind.FilterOpts{Start: 0, Context: ctx}
		pedidoIDs := [][32]byte{pedidoID}
		txIDHashes := [][32]byte{txIDHash}

		itBloqueado, err := c.FilterBloqueado(opts, pedidoIDs, nil)
		if err != nil {
			return err
		}
		for itBloqueado.Next() {
			ev := itBloqueado.Event
			it.Eventos = append(it.Eventos, EventoItinerario{ev.Raw.BlockNumber, "BLOQUEADO",
				fmt.Sprintf("valor=%d passageiro=%s", ev.Valor, ev.Passageiro.Hex())})
		}
		if err := itBloqueado.Error(); err != nil {
			return err
		}
		itBloqueado.Close()

		itVinculado, err := c.FilterVinculado(opts, pedidoIDs, nil)
		if err != nil {
			return err
		}
		for itVinculado.Next() {
			ev := itVinculado.Event
			it.Eventos = append(it.Eventos, EventoItinerario{ev.Raw.BlockNumber, "VINCULADO", "txID=" + ev.TxID})
		}
		if err := itVinculado.Error(); err != nil {
			return err
		}
		itVinculado.Close()

		itEstornado, err := c.FilterEstornado(opts, pedidoIDs, nil)
		if err != nil {
			return err
		}
		for itEstornado.Next() {
			ev := itEstornado.Event
			it.Eventos = append(it.Eventos, EventoItinerario{ev.Raw.BlockNumber, "ESTORNADO", fmt.Sprintf("valor=%d", ev.Valor)})
		}
		if err := itEstornado.Error(); err != nil {
			return err
		}
		itEstornado.Close()

		itVetado, err := c.FilterVetado(opts, pedidoIDs)
		if err != nil {
			return err
		}
		for itVetado.Next() {
			it.Eventos = append(it.Eventos, EventoItinerario{itVetado.Event.Raw.BlockNumber, "VETADO", ""})
		}
		if err := itVetado.Error(); err != nil {
			return err
		}
		itVetado.Close()

		itPago, err := c.FilterPago(opts, txIDHashes, nil)
		if err != nil {
			return err
		}
		for itPago.Next() {
			ev := itPago.Event
			it.Eventos = append(it.Eventos, EventoItinerario{ev.Raw.BlockNumber, "PAGO",
				fmt.Sprintf("motorista=%s empresa=%s valor=%d", ev.Motorista.Hex(), ev.Empresa, ev.Valor)})
		}
		if err := itPago.Error(); err != nil {
			return err
		}
		itPago.Close()

		itConcluido, err := c.FilterConcluido(opts, txIDHashes)
		if err != nil {
			return err
		}
		for itConcluido.Next() {
			it.Eventos = append(it.Eventos, EventoItinerario{itConcluido.Event.Raw.BlockNumber, "CONCLUIDO", ""})
		}
		if err := itConcluido.Error(); err != nil {
			return err
		}
		itConcluido.Close()

		itCancelada, err := c.FilterViagemCancelada(opts, txIDHashes)
		if err != nil {
			return err
		}
		for itCancelada.Next() {
			it.Eventos = append(it.Eventos, EventoItinerario{itCancelada.Event.Raw.BlockNumber, "VIAGEM_CANCELADA", "motivo=" + itCancelada.Event.Motivo})
		}
		if err := itCancelada.Error(); err != nil {
			return err
		}
		itCancelada.Close()

		itTardio, err := c.FilterCancelamentoTardio(opts, nil, txIDHashes)
		if err != nil {
			return err
		}
		for itTardio.Next() {
			ev := itTardio.Event
			it.Eventos = append(it.Eventos, EventoItinerario{ev.Raw.BlockNumber, "CANCELAMENTO_TARDIO", "quem=" + ev.Quem.Hex() + " motivo=" + ev.Motivo})
		}
		if err := itTardio.Error(); err != nil {
			return err
		}
		itTardio.Close()

		return nil
	})
	return it, err
}

// RegistroUsuario é um evento de identidade ou reputação de um usuário,
// cada um atado à viagem em que ocorreu quando faz sentido (seção 10,
// comando "usuario").
type RegistroUsuario struct {
	Bloco   uint64
	Tipo    string
	TxID    string
	Detalhe string
}

// UsuarioAuditado é o que o comando "usuario" do vjauditor mostra: a
// identidade atual, a reputação agregada e cada registro individual.
type UsuarioAuditado struct {
	Info      UsuarioInfo
	Reputacao Reputacao
	Registros []RegistroUsuario
}

// AuditarUsuario junta a identidade e a reputação agregada (já expostas por
// Usuario e Reputacao) com cada registro individual do endereço, reconstruído
// dos eventos (D55): diferente de Usuario, que a borda TCP usa para decidir
// entre registrar e migrar, este método existe só para a auditoria.
func (l *Ledger) AuditarUsuario(ctx context.Context, endereco common.Address) (UsuarioAuditado, error) {
	var ua UsuarioAuditado

	info, err := l.Usuario(ctx, endereco)
	if err != nil {
		return ua, err
	}
	ua.Info = info

	reputacao, err := l.Reputacao(ctx, endereco)
	if err != nil {
		return ua, err
	}
	ua.Reputacao = reputacao

	err = l.ler(ctx, func(c *contrato.Consorcio) error {
		opts := &bind.FilterOpts{Start: 0, Context: ctx}
		enderecos := []common.Address{endereco}

		itRegistrado, err := c.FilterUsuarioRegistrado(opts, enderecos, nil)
		if err != nil {
			return err
		}
		for itRegistrado.Next() {
			ev := itRegistrado.Event
			ua.Registros = append(ua.Registros, RegistroUsuario{ev.Raw.BlockNumber, "REGISTRADO", "", "empresa=" + ev.Empresa})
		}
		if err := itRegistrado.Error(); err != nil {
			return err
		}
		itRegistrado.Close()

		itMigrado, err := c.FilterUsuarioMigrado(opts, enderecos)
		if err != nil {
			return err
		}
		for itMigrado.Next() {
			ev := itMigrado.Event
			ua.Registros = append(ua.Registros, RegistroUsuario{ev.Raw.BlockNumber, "MIGRADO", "", "novaEmpresa=" + ev.NovaEmpresa})
		}
		if err := itMigrado.Error(); err != nil {
			return err
		}
		itMigrado.Close()

		// Avaliado: endereco pode ser o passageiro que avaliou ou o
		// motorista avaliado — duas buscas, uma por papel.
		for _, papel := range []struct {
			passageiro, motorista []common.Address
			tipo                  string
		}{
			{enderecos, nil, "AVALIOU"},
			{nil, enderecos, "FOI_AVALIADO"},
		} {
			itAvaliado, err := c.FilterAvaliado(opts, nil, papel.passageiro, papel.motorista)
			if err != nil {
				return err
			}
			for itAvaliado.Next() {
				ev := itAvaliado.Event
				ua.Registros = append(ua.Registros, RegistroUsuario{ev.Raw.BlockNumber, papel.tipo, ev.TxID, fmt.Sprintf("nota=%d", ev.Nota)})
			}
			if err := itAvaliado.Error(); err != nil {
				return err
			}
			itAvaliado.Close()
		}

		itAusencia, err := c.FilterAusenciaRegistrada(opts, nil, enderecos)
		if err != nil {
			return err
		}
		for itAusencia.Next() {
			ev := itAusencia.Event
			ua.Registros = append(ua.Registros, RegistroUsuario{ev.Raw.BlockNumber, "AUSENCIA", ev.TxID, ""})
		}
		if err := itAusencia.Error(); err != nil {
			return err
		}
		itAusencia.Close()

		for _, papel := range []struct {
			autor, alvo []common.Address
			tipo        string
		}{
			{enderecos, nil, "DENUNCIOU"},
			{nil, enderecos, "FOI_DENUNCIADO"},
		} {
			itDenunciado, err := c.FilterDenunciado(opts, nil, papel.autor, papel.alvo)
			if err != nil {
				return err
			}
			for itDenunciado.Next() {
				ev := itDenunciado.Event
				ua.Registros = append(ua.Registros, RegistroUsuario{ev.Raw.BlockNumber, papel.tipo, ev.TxID, fmt.Sprintf("motivo=%d", ev.Motivo)})
			}
			if err := itDenunciado.Error(); err != nil {
				return err
			}
			itDenunciado.Close()
		}

		itTardio, err := c.FilterCancelamentoTardio(opts, enderecos, nil)
		if err != nil {
			return err
		}
		for itTardio.Next() {
			ev := itTardio.Event
			ua.Registros = append(ua.Registros, RegistroUsuario{ev.Raw.BlockNumber, "CANCELAMENTO_TARDIO", "", "motivo=" + ev.Motivo})
		}
		if err := itTardio.Error(); err != nil {
			return err
		}
		itTardio.Close()

		return nil
	})
	return ua, err
}
