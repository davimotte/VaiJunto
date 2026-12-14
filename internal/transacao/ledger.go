package transacao

import (
	"context"
	"errors"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"vaijunto/internal/dominio"
	"vaijunto/internal/ledger"
)

// Ledger é como o coordenador, o participante e o entregador falam com o
// contrato (D50; seção 5.3 e 6 do PROJETO_P3.md): só os métodos que esta
// fase usa, com a mesma assinatura de *ledger.Ledger — que por isso a
// satisfaz sem nenhum código de adaptação (regra 12 do CLAUDE.md).
//
// Declarada aqui, no consumidor, pelo mesmo motivo de Rede (rede.go): é a
// camada 5 que diz do que precisa, e internal/ledger não precisa saber quem
// a chama.
//
// No modo P2 (D54), o campo Ledger das três configs fica nil, e cada ponto
// de chamada é guardado por um `if c.ledger != nil`: não existe um
// adaptador nulo concreto, porque não há nenhum efeito a simular — só pular
// a chamada.
type Ledger interface {
	Bloquear(ctx context.Context, pedidoID [32]byte, passageiro common.Address, valorCentavos int, coordenador string, assinatura []byte) (*types.Receipt, error)
	Vincular(ctx context.Context, pedidoID [32]byte, txID string, pernas []ledger.Perna) (*types.Receipt, error)
	Estornar(ctx context.Context, pedidoID [32]byte) (*types.Receipt, error)
	Concluir(ctx context.Context, txID string) (*types.Receipt, error)
	Cancelar(ctx context.Context, txID string, assinatura []byte) (*types.Receipt, error)
	CancelarCarona(ctx context.Context, caronaID string, motorista common.Address, assinatura []byte) (*types.Receipt, error)
	CancelarPorCarona(ctx context.Context, txID, caronaID string) (*types.Receipt, error)

	SituacaoDaViagem(ctx context.Context, txID string) (ledger.Situacao, error)
	Pedido(ctx context.Context, pedidoID [32]byte) (ledger.Pedido, error)
}

// Garante em tempo de compilação que *ledger.Ledger satisfaz esta interface
// sem nenhum adaptador (regra 12 do CLAUDE.md).
var _ Ledger = (*ledger.Ledger)(nil)

// pedidoIDDeTexto decodifica o pedido_id do fio (hex "0x" + 64 algarismos,
// D50) para o formato que o contrato espera. dominio.Reserva.PedidoID e
// dominio.Aviso.PedidoID guardam o texto, nunca o array: é o formato que o
// WAL e o JSON entre servidores atravessam sem depender de go-ethereum
// (regra 8 do CLAUDE.md — só esta camada e internal/ledger conhecem
// common.Hash).
func pedidoIDDeTexto(s string) ([32]byte, error) {
	if len(s) != 66 || s[:2] != "0x" {
		return [32]byte{}, fmt.Errorf("transacao: pedido_id malformado: %q", s)
	}
	return [32]byte(common.HexToHash(s)), nil
}

// textoDoPedidoID é o inverso de pedidoIDDeTexto.
func textoDoPedidoID(id [32]byte) string {
	return common.Hash(id).Hex()
}

// entregarAoLedger faz uma tentativa de entrega de um aviso de ledger
// (LEDGER_VINCULAR, LEDGER_ESTORNAR ou LEDGER_CANCELAR_POR_CARONA, seção
// 6.4 do PROJETO_P3.md) ao contrato. Compartilhada entre
// Coordenador.entregarAvisoLedger, que entrega o aviso recém-criado, e
// Entregador.entregar, que retoma os pendentes depois de uma queda (seção
// 9.3) — as duas repetem sem limite (D41) em torno desta mesma tentativa.
//
// Idempotente pelo pedidoID/txID em todos os três casos (regra 6 do
// CLAUDE.md): o contrato recusa um vincular ou estornar repetido sobre um
// pedido que já saiu de BLOQUEADO, e a recusa chega como reversão, não como
// falha de rede — quem chama trata como sucesso (ver abaixo).
func entregarAoLedger(ctx context.Context, l Ledger, estado *dominio.Estado, a dominio.Aviso) error {
	switch dominio.TipoAviso(a.Tipo) {
	case dominio.AvisoLedgerVincular:
		pedidoID, err := pedidoIDDeTexto(a.PedidoID)
		if err != nil {
			return err
		}
		r, existe := estado.Reserva(a.TxID)
		if !existe {
			return fmt.Errorf("transacao: vincular de reserva desconhecida %q", a.TxID)
		}
		pernasLedger := make([]ledger.Perna, len(r.Pernas))
		for i, p := range r.Pernas {
			pernasLedger[i] = ledger.Perna{
				CaronaID:      p.CaronaID,
				Empresa:       p.Empresa,
				Motorista:     common.HexToAddress(p.MotoristaEndereco),
				ValorCentavos: p.PrecoCentavos,
				Partida:       p.Partida,
				Chegada:       p.Chegada,
			}
		}
		_, err = l.Vincular(ctx, pedidoID, a.TxID, pernasLedger)
		return ignorarJaDecidido(err, func() (ledger.Situacao, error) {
			pedido, lerErr := l.Pedido(ctx, pedidoID)
			return pedido.Situacao, lerErr
		}, ledger.SituacaoBloqueado)

	case dominio.AvisoLedgerEstornar:
		pedidoID, err := pedidoIDDeTexto(a.PedidoID)
		if err != nil {
			return err
		}
		_, err = l.Estornar(ctx, pedidoID)
		return ignorarJaDecidido(err, func() (ledger.Situacao, error) {
			pedido, lerErr := l.Pedido(ctx, pedidoID)
			return pedido.Situacao, lerErr
		}, ledger.SituacaoBloqueado)

	case dominio.AvisoLedgerCancelarPorCarona:
		_, err := l.CancelarPorCarona(ctx, a.TxID, a.CaronaID)
		return ignorarJaDecidido(err, func() (ledger.Situacao, error) {
			return l.SituacaoDaViagem(ctx, a.TxID)
		}, ledger.SituacaoVinculado)

	default:
		return fmt.Errorf("transacao: tipo de aviso de ledger desconhecido %q", a.Tipo)
	}
}

// ignorarJaDecidido trata ErrViolacao do ledger como sucesso de entrega
// somente quando o pedido/viagem já saiu, de fato, da pré-condição que esta
// chamada esperava — prova de que outra via já decidiu (ex.: um vincular
// repetido depois de uma queda, quando o primeiro já tinha vingado; regra 6
// do CLAUDE.md). Se a pré-condição ainda vale, o erro veio de uma das
// outras regras da função (empresa errada, pernas malformadas, motorista
// não registrado, soma divergente) — falha de verdade, e a entrega repete
// expondo o erro, em vez de ser engolida.
func ignorarJaDecidido(err error, lerSituacao func() (ledger.Situacao, error), precondicao ledger.Situacao) error {
	if err == nil {
		return nil
	}
	if !errors.Is(err, ledger.ErrViolacao) {
		return err
	}
	situacao, lerErr := lerSituacao()
	if lerErr != nil {
		return err
	}
	if situacao != precondicao {
		return nil
	}
	return err
}
