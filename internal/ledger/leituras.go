package ledger

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"

	"vaijunto/internal/ledger/contrato"
)

// ler chama f em cada nó de l.urls, em ordem, até uma resposta sem erro de
// nó. Uma reversão do contrato (erroSemantico) interrompe o failover: o
// motivo não muda de nó para nó.
func (l *Ledger) ler(ctx context.Context, f func(*contrato.Consorcio) error) error {
	var ultimoErr error = ErrLedgerIndisponivel
	for _, u := range l.urls {
		err := func() error {
			cli, fechar, err := l.discar(ctx, u)
			if err != nil {
				return err
			}
			defer fechar()
			con, err := contrato.NewConsorcio(l.endereco, cli)
			if err != nil {
				return err
			}
			return f(con)
		}()
		if err == nil {
			return nil
		}
		err = decodificarReversao(err)
		if erroSemantico(err) {
			return err
		}
		ultimoErr = err
	}
	return fmt.Errorf("%w: %v", ErrLedgerIndisponivel, ultimoErr)
}

// ChainID devolve o chainID descoberto em Novo/NovoDeNo, sem ida à rede: é o
// que o LOGIN devolve ao cliente (seção 11.1 do PROJETO_P3.md) para ele
// montar os mesmos digests do servidor (seção 5.5).
func (l *Ledger) ChainID() *big.Int { return l.chainID }

// Contrato devolve o endereço do Consorcio, pelo mesmo motivo de ChainID.
func (l *Ledger) Contrato() common.Address { return l.endereco }

// UsuarioInfo é o que a borda TCP precisa de usuarios(address) para decidir
// entre registrar e migrar (seção 8.1 do PROJETO_P3.md).
type UsuarioInfo struct {
	HashIdentidade [32]byte
	Empresa        string
	Registrado     bool
}

// Usuario lê o registro de identidade de endereco.
func (l *Ledger) Usuario(ctx context.Context, endereco common.Address) (UsuarioInfo, error) {
	var info UsuarioInfo
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.Usuarios(&bind.CallOpts{Context: ctx}, endereco)
		if err != nil {
			return err
		}
		info = UsuarioInfo{HashIdentidade: v.HashIdentidade, Empresa: v.Empresa, Registrado: v.Registrado}
		return nil
	})
	return info, err
}

// Nonce lê o nonce atual da conta, usado para assinar MIGRAR (D48).
func (l *Ledger) Nonce(ctx context.Context, endereco common.Address) (uint64, error) {
	var nonce uint64
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.Nonces(&bind.CallOpts{Context: ctx}, endereco)
		if err != nil {
			return err
		}
		nonce = v.Uint64()
		return nil
	})
	return nonce, err
}

// Saldo lê o saldo, em centavos, de endereco.
func (l *Ledger) Saldo(ctx context.Context, endereco common.Address) (int, error) {
	var saldo int
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.Saldo(&bind.CallOpts{Context: ctx}, endereco)
		if err != nil {
			return err
		}
		saldo = int(v.Int64())
		return nil
	})
	return saldo, err
}

// SituacaoDaViagem lê a situação do pedido vinculado a txID.
func (l *Ledger) SituacaoDaViagem(ctx context.Context, txID string) (Situacao, error) {
	var situacao Situacao
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.SituacaoDaViagem(&bind.CallOpts{Context: ctx}, txID)
		if err != nil {
			return err
		}
		situacao = Situacao(v)
		return nil
	})
	return situacao, err
}

// Pedido lê o pedido indexado por pedidoID.
func (l *Ledger) Pedido(ctx context.Context, pedidoID [32]byte) (Pedido, error) {
	var pedido Pedido
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.Pedidos(&bind.CallOpts{Context: ctx}, pedidoID)
		if err != nil {
			return err
		}
		pedido = Pedido{
			Passageiro:    v.Passageiro,
			Coordenador:   v.Coordenador,
			ValorCentavos: int(v.Valor.Int64()),
			Situacao:      Situacao(v.Situacao),
			TxID:          v.TxID,
			Partida:       time.Unix(int64(v.Partida), 0).UTC(),
			Chegada:       time.Unix(int64(v.Chegada), 0).UTC(),
		}
		return nil
	})
	return pedido, err
}

// PernasDe lê as pernas vinculadas a pedidoID (seção 10, comando "itinerario").
func (l *Ledger) PernasDe(ctx context.Context, pedidoID [32]byte) ([]Perna, error) {
	var pernas []Perna
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.PernasDe(&bind.CallOpts{Context: ctx}, pedidoID)
		if err != nil {
			return err
		}
		pernas = make([]Perna, len(v))
		for i, p := range v {
			pernas[i] = Perna{
				CaronaID:      p.CaronaID,
				Empresa:       p.Empresa,
				Motorista:     p.Motorista,
				ValorCentavos: int(p.Valor.Int64()),
				Partida:       time.Unix(int64(p.Partida), 0).UTC(),
				Chegada:       time.Unix(int64(p.Chegada), 0).UTC(),
			}
		}
		return nil
	})
	return pernas, err
}

// PedidoIDDaViagem lê o pedidoID vinculado a txID (zero se nunca houve
// vincular com esse txID).
func (l *Ledger) PedidoIDDaViagem(ctx context.Context, txID string) ([32]byte, error) {
	var pedidoID [32]byte
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.PedidoDaViagem(&bind.CallOpts{Context: ctx}, TxIDHash(txID))
		if err != nil {
			return err
		}
		pedidoID = v
		return nil
	})
	return pedidoID, err
}

// TempoDoBloco lê o tempo (timestamp) do bloco de altura bloco, pela mesma
// política de failover das demais leituras. Só os campos do cabeçalho são
// lidos (nunca Header.Hash(): regra 12 do CLAUDE.md e o comentário de
// cadeia.go — o hash recomputado localmente não bate com o hash real de um
// bloco QBFT do Besu).
func (l *Ledger) TempoDoBloco(ctx context.Context, bloco uint64) (time.Time, error) {
	var tempo time.Time
	var ultimoErr error = ErrLedgerIndisponivel
	for _, u := range l.urls {
		err := func() error {
			cli, fechar, err := l.discar(ctx, u)
			if err != nil {
				return err
			}
			defer fechar()
			cabecalho, err := cli.HeaderByNumber(ctx, new(big.Int).SetUint64(bloco))
			if err != nil {
				return err
			}
			tempo = time.Unix(int64(cabecalho.Time), 0).UTC()
			return nil
		}()
		if err == nil {
			return tempo, nil
		}
		ultimoErr = err
	}
	return tempo, fmt.Errorf("%w: %v", ErrLedgerIndisponivel, ultimoErr)
}

// Reputacao lê os contadores de reputação de usuario (D53).
func (l *Ledger) Reputacao(ctx context.Context, usuario common.Address) (Reputacao, error) {
	var reputacao Reputacao
	err := l.ler(ctx, func(c *contrato.Consorcio) error {
		v, err := c.ReputacaoDe(&bind.CallOpts{Context: ctx}, usuario)
		if err != nil {
			return err
		}
		reputacao = Reputacao{
			SomaNotas:            int(v.SomaNotas.Int64()),
			Avaliacoes:           int(v.Avaliacoes.Int64()),
			Ausencias:            int(v.Ausencias.Int64()),
			CancelamentosTardios: int(v.CancelamentosTardios.Int64()),
			Denuncias:            int(v.Denuncias.Int64()),
		}
		return nil
	})
	return reputacao, err
}
