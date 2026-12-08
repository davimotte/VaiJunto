package ledger

import (
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Situacao espelha o enum Situacao de Viagens.sol — a mesma ordem, para que
// a conversão de uint8 seja direta.
type Situacao uint8

const (
	SituacaoInexistente Situacao = iota
	SituacaoBloqueado
	SituacaoVinculado
	SituacaoConcluido
	SituacaoCancelado
	SituacaoEstornado
	SituacaoVetado
)

func (s Situacao) String() string {
	nomes := [...]string{
		"INEXISTENTE", "BLOQUEADO", "VINCULADO", "CONCLUIDO",
		"CANCELADO", "ESTORNADO", "VETADO",
	}
	if int(s) < len(nomes) {
		return nomes[s]
	}
	return "DESCONHECIDA"
}

// Pedido espelha o struct Pedido de Viagens.sol (seção 5.2 do PROJETO_P3.md).
type Pedido struct {
	Passageiro    common.Address
	Coordenador   string
	ValorCentavos int
	Situacao      Situacao
	TxID          string
	Partida       time.Time
	Chegada       time.Time
}

// Perna espelha o struct Perna de Viagens.sol.
type Perna struct {
	CaronaID      string
	Empresa       string
	Motorista     common.Address
	ValorCentavos int
	Partida       time.Time
	Chegada       time.Time
}

// Reputacao espelha o struct Reputacao de Reputacao.sol.
type Reputacao struct {
	SomaNotas            int
	Avaliacoes           int
	Ausencias            int
	CancelamentosTardios int
	Denuncias            int
}
