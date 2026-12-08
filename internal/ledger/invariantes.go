package ledger

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/ledger/contrato"
)

// RelatorioInvariantes é o que o comando "invariantes" do vjauditor mostra:
// o resultado de I-P3-1 e I-P3-3 (seção 12.1 do PROJETO_P3.md), com o
// suficiente para explicar uma violação na arguição.
type RelatorioInvariantes struct {
	IP31OK      bool
	IP31Detalhe string

	IP33OK      bool
	IP33Detalhe string
}

// ConferirInvariantes confere I-P3-1 (nada é criado ou destruído fora de
// Emitir) e I-P3-3 (toda viagem concluída paga todas as pernas na mesma
// transação), reconstruindo os dois universos — endereços e pedidos — só a
// partir dos eventos, sem conhecer nenhum deles de antemão (D55).
func (l *Ledger) ConferirInvariantes(ctx context.Context) (RelatorioInvariantes, error) {
	var rel RelatorioInvariantes
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		opts := &bind.FilterOpts{Start: 0, Context: ctx}
		callOpts := &bind.CallOpts{Context: ctx}

		if err := conferirIP31(c, opts, callOpts, &rel); err != nil {
			return err
		}
		if err := conferirIP33(c, opts, callOpts, &rel); err != nil {
			return err
		}
		return nil
	})
	return rel, err
}

func conferirIP31(c *contrato.Consorcio, opts *bind.FilterOpts, callOpts *bind.CallOpts, rel *RelatorioInvariantes) error {
	emitidoTotal, err := c.EmitidoTotal(callOpts)
	if err != nil {
		return err
	}

	enderecos := map[common.Address]bool{}
	itRegistrado, err := c.FilterUsuarioRegistrado(opts, nil, nil)
	if err != nil {
		return err
	}
	for itRegistrado.Next() {
		enderecos[itRegistrado.Event.Usuario] = true
	}
	if err := itRegistrado.Error(); err != nil {
		return err
	}
	itRegistrado.Close()

	somaSaldos := int64(0)
	for endereco := range enderecos {
		saldo, err := c.Saldo(callOpts, endereco)
		if err != nil {
			return err
		}
		somaSaldos += saldo.Int64()
	}

	pedidoIDs := map[[32]byte]bool{}
	itBloqueado, err := c.FilterBloqueado(opts, nil, nil)
	if err != nil {
		return err
	}
	for itBloqueado.Next() {
		pedidoIDs[itBloqueado.Event.PedidoID] = true
	}
	if err := itBloqueado.Error(); err != nil {
		return err
	}
	itBloqueado.Close()

	somaPedidos := int64(0)
	for pedidoID := range pedidoIDs {
		pedido, err := c.Pedidos(callOpts, pedidoID)
		if err != nil {
			return err
		}
		if Situacao(pedido.Situacao) == SituacaoBloqueado || Situacao(pedido.Situacao) == SituacaoVinculado {
			somaPedidos += pedido.Valor.Int64()
		}
	}

	soma := somaSaldos + somaPedidos
	rel.IP31OK = soma == emitidoTotal.Int64()
	rel.IP31Detalhe = fmt.Sprintf(
		"saldos(%d enderecos)=%d + pedidos BLOQUEADO/VINCULADO(%d)=%d => %d; emitidoTotal=%d",
		len(enderecos), somaSaldos, len(pedidoIDs), somaPedidos, soma, emitidoTotal.Int64())
	return nil
}

func conferirIP33(c *contrato.Consorcio, opts *bind.FilterOpts, callOpts *bind.CallOpts, rel *RelatorioInvariantes) error {
	itConcluido, err := c.FilterConcluido(opts, nil)
	if err != nil {
		return err
	}
	defer itConcluido.Close()

	total, violacoes := 0, 0
	var detalhes []string
	for itConcluido.Next() {
		ev := itConcluido.Event
		total++

		pedidoID, err := c.PedidoDaViagem(callOpts, ev.TxIDHash)
		if err != nil {
			return err
		}
		pernas, err := c.PernasDe(callOpts, pedidoID)
		if err != nil {
			return err
		}

		itPago, err := c.FilterPago(&bind.FilterOpts{Start: 0, Context: opts.Context}, [][32]byte{ev.TxIDHash}, nil)
		if err != nil {
			return err
		}
		var pagos int
		for itPago.Next() {
			pagos++
			if itPago.Event.Raw.TxHash != ev.Raw.TxHash {
				detalhes = append(detalhes, fmt.Sprintf("txID=%s: Pago num bloco/tx diferente de Concluido", ev.TxID))
				violacoes++
			}
		}
		if err := itPago.Error(); err != nil {
			return err
		}
		itPago.Close()

		if pagos != len(pernas) {
			detalhes = append(detalhes, fmt.Sprintf("txID=%s: %d pernas mas %d Pago", ev.TxID, len(pernas), pagos))
			violacoes++
		}
	}
	if err := itConcluido.Error(); err != nil {
		return err
	}

	rel.IP33OK = violacoes == 0
	if rel.IP33OK {
		rel.IP33Detalhe = fmt.Sprintf("%d viagens concluidas, todas com um Pago por perna na mesma transacao", total)
	} else {
		rel.IP33Detalhe = fmt.Sprintf("%d de %d viagens concluidas violam I-P3-3: %v", violacoes, total, detalhes)
	}
	return nil
}
