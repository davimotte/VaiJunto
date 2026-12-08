package ledger

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"vaijunto/internal/ledger/contrato"
)

// Cada método abaixo retransmite uma função do contrato (seção 5.3 do
// PROJETO_P3.md) pela conta operadora desta empresa, pelo caminho comum
// enviar → esperar recibo → decidir pela reversão (cliente.go). Todos são
// idempotentes do lado do contrato (regra 6 do CLAUDE.md); nenhum repete por
// conta própria — isso é tarefa do outbox, numa fase futura.

// Registrar prova, para a empresa do operador, que usuario tem a posse da
// chave que gerou hashIdentidade (a prova de posse em si é verificada pelo
// servidor antes desta chamada, seção 8.1).
func (l *Ledger) Registrar(ctx context.Context, usuario common.Address, hashIdentidade [32]byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Registrar(opts, usuario, hashIdentidade)
	})
}

// Migrar registra usuario na empresa do operador, com a assinatura MIGRAR
// provando que ele já era dono daquele endereço noutra empresa (D53).
func (l *Ledger) Migrar(ctx context.Context, usuario common.Address, novaEmpresa string, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Migrar(opts, usuario, novaEmpresa, assinatura)
	})
}

// Emitir credita valorCentavos a usuario, só se ele for da empresa do
// operador (D49).
func (l *Ledger) Emitir(ctx context.Context, usuario common.Address, valorCentavos int) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Emitir(opts, usuario, big.NewInt(int64(valorCentavos)))
	})
}

// Bloquear prende valorCentavos do saldo de passageiro para pedidoID,
// coordenado por coordenador, com a assinatura BLOQUEAR do passageiro (D50).
func (l *Ledger) Bloquear(ctx context.Context, pedidoID [32]byte, passageiro common.Address, valorCentavos int, coordenador string, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Bloquear(opts, pedidoID, passageiro, big.NewInt(int64(valorCentavos)), coordenador, assinatura)
	})
}

// Vincular liga pedidoID à viagem txID e às pernas, saindo de BLOQUEADO para
// VINCULADO (D50).
func (l *Ledger) Vincular(ctx context.Context, pedidoID [32]byte, txID string, pernas []Perna) (*types.Receipt, error) {
	pernasContrato := make([]contrato.ViagensPerna, len(pernas))
	for i, p := range pernas {
		pernasContrato[i] = contrato.ViagensPerna{
			CaronaID:  p.CaronaID,
			Empresa:   p.Empresa,
			Motorista: p.Motorista,
			Valor:     big.NewInt(int64(p.ValorCentavos)),
			Partida:   uint64(p.Partida.Unix()),
			Chegada:   uint64(p.Chegada.Unix()),
		}
	}
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Vincular(opts, pedidoID, txID, pernasContrato)
	})
}

// Estornar devolve o valor bloqueado de pedidoID ao passageiro (abort, D50).
func (l *Ledger) Estornar(ctx context.Context, pedidoID [32]byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Estornar(opts, pedidoID)
	})
}

// Concluir paga todas as pernas da viagem txID numa única transação, se o
// tempo do bloco já passou da chegada (D51).
func (l *Ledger) Concluir(ctx context.Context, txID string) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Concluir(opts, txID)
	})
}

// Cancelar cancela a viagem txID a pedido do passageiro, com a assinatura
// CANCELAR; o contrato decide, pelo tempo do bloco, se há 100% de devolução
// e se é tardio (D52).
func (l *Ledger) Cancelar(ctx context.Context, txID string, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Cancelar(opts, txID, assinatura)
	})
}

// CancelarCarona marca caronaID como cancelada pelo motorista, com a
// assinatura CANCELAR_CARONA (D52).
func (l *Ledger) CancelarCarona(ctx context.Context, caronaID string, motorista common.Address, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.CancelarCarona(opts, caronaID, motorista, assinatura)
	})
}

// CancelarPorCarona propaga à viagem txID o cancelamento já marcado da
// carona caronaID (seção 7.2).
func (l *Ledger) CancelarPorCarona(ctx context.Context, txID, caronaID string) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.CancelarPorCarona(opts, txID, caronaID)
	})
}

// Avaliar registra a nota (1 a 5) que o passageiro da viagem txID dá a
// motorista, com a assinatura AVALIAR (D53).
func (l *Ledger) Avaliar(ctx context.Context, txID string, motorista common.Address, nota uint8, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Avaliar(opts, txID, motorista, nota, assinatura)
	})
}

// RegistrarAusencia registra que motorista não encontrou o passageiro na
// viagem txID, com a assinatura AUSENCIA (D53).
func (l *Ledger) RegistrarAusencia(ctx context.Context, txID string, motorista common.Address, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.RegistrarAusencia(opts, txID, motorista, assinatura)
	})
}

// Denunciar registra que autor denuncia alvo na viagem txID, com o código de
// motivo motivo e a assinatura DENUNCIAR do autor (D53).
func (l *Ledger) Denunciar(ctx context.Context, txID string, autor, alvo common.Address, motivo uint8, assinatura []byte) (*types.Receipt, error) {
	return l.transacionar(ctx, func(c *contrato.Consorcio, opts *bind.TransactOpts) (*types.Transaction, error) {
		return c.Denunciar(opts, txID, autor, alvo, motivo, assinatura)
	})
}
