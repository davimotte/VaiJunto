package ledger

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"

	"vaijunto/internal/ledger/contrato"
)

// ambiente é a rede do consórcio na cadeia simulada do go-ethereum, com o
// contrato Consorcio já implantado: o substituto do Besu nos testes Go
// (seção 12.3 do PROJETO_P3.md). Fica no ar por toda a duração do teste que
// o cria, e é fechado com Fechar.
type ambiente struct {
	backend *simulated.Backend

	ChainID     *big.Int
	Contrato    common.Address
	Implantador *ecdsa.PrivateKey

	Empresas   []string
	Operadores []*ecdsa.PrivateKey

	AntecedenciaCancelamento time.Duration
	JanelaTardia             time.Duration
}

const (
	empresaVaijunto       = "vaijunto"
	empresaRotacapixaba   = "rotacapixaba"
	empresaRotafluminense = "rotafluminense"
)

// precoGasSimulado é nil: a cadeia simulada do go-ethereum, diferente do
// Besu desta rede (D43, --min-gas-price=0), usa EIP-1559 com taxa básica
// positiva, e não aceita gas price zero. Com nil, bind.TransactOpts descobre
// o preço sozinho; o código de produção (Ledger.Novo) continua fixando zero.
var precoGasSimulado *big.Int

// novoAmbiente sobe a cadeia simulada, financia o implantador e as contas
// operadoras, e implanta o Consorcio com antecedenciaCancelamento e
// janelaTardia (D52).
func novoAmbiente(t *testing.T, antecedenciaCancelamento, janelaTardia time.Duration) *ambiente {
	t.Helper()

	implantador, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey implantador: %v", err)
	}

	empresas := []string{empresaVaijunto, empresaRotacapixaba, empresaRotafluminense}
	operadores := make([]*ecdsa.PrivateKey, len(empresas))
	enderecosOperadores := make([]common.Address, len(empresas))
	for i := range empresas {
		chave, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey operador %d: %v", i, err)
		}
		operadores[i] = chave
		enderecosOperadores[i] = crypto.PubkeyToAddress(chave.PublicKey)
	}

	saldoInicial := new(big.Int).Mul(big.NewInt(1e18), big.NewInt(1000))
	alloc := types.GenesisAlloc{
		crypto.PubkeyToAddress(implantador.PublicKey): {Balance: saldoInicial},
	}
	for _, e := range enderecosOperadores {
		alloc[e] = types.Account{Balance: saldoInicial}
	}

	backend := simulated.NewBackend(alloc)
	cliente := backend.Client()

	chainID, err := cliente.ChainID(context.Background())
	if err != nil {
		t.Fatalf("ChainID: %v", err)
	}

	opts, err := bind.NewKeyedTransactorWithChainID(implantador, chainID)
	if err != nil {
		t.Fatalf("NewKeyedTransactorWithChainID: %v", err)
	}
	if precoGasSimulado != nil {
		opts.GasPrice = precoGasSimulado
	}

	endereco, tx, _, err := contrato.DeployConsorcio(
		opts, cliente, empresas, enderecosOperadores,
		big.NewInt(int64(antecedenciaCancelamento.Seconds())),
		big.NewInt(int64(janelaTardia.Seconds())),
	)
	if err != nil {
		t.Fatalf("DeployConsorcio: %v", err)
	}
	backend.Commit()
	if _, err := bind.WaitMined(context.Background(), cliente, tx); err != nil {
		t.Fatalf("WaitMined (deploy): %v", err)
	}

	amb := &ambiente{
		backend:                  backend,
		ChainID:                  chainID,
		Contrato:                 endereco,
		Implantador:              implantador,
		Empresas:                 empresas,
		Operadores:               operadores,
		AntecedenciaCancelamento: antecedenciaCancelamento,
		JanelaTardia:             janelaTardia,
	}

	t.Cleanup(func() { _ = backend.Close() })

	return amb
}

// discar devolve um discador que ignora a url e sempre devolve o mesmo
// cliente da cadeia simulada, envolto em clienteMinerador — o ambiente é um
// único "nó", sem produção periódica de blocos como o Besu; cada envio
// precisa minerar o seu próprio bloco.
func (a *ambiente) discar() discador {
	return func(ctx context.Context, url string) (no, func(), error) {
		return clienteMinerador{a.backend.Client(), a.backend}, func() {}, nil
	}
}

// clienteMinerador minera um bloco logo depois de cada envio, na mesma
// goroutine de quem chamou — sem isso, uma transação ficaria pendente para
// sempre na cadeia simulada (seção 12.3 do PROJETO_P3.md: ela não produz
// blocos por conta própria, diferente do Besu real desta rede).
type clienteMinerador struct {
	simulated.Client
	backend *simulated.Backend
}

func (c clienteMinerador) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	if err := c.Client.SendTransaction(ctx, tx); err != nil {
		return err
	}
	c.backend.Commit()
	return nil
}

// Ledger devolve um *Ledger operado pela conta operadora da empresa de
// índice i (0 = vaijunto, 1 = rotacapixaba, 2 = rotafluminense).
func (a *ambiente) Ledger(t *testing.T, i int, prazo time.Duration) *Ledger {
	t.Helper()
	l, err := novoComDiscador(context.Background(), []string{"sim"}, a.Contrato, a.Operadores[i], prazo, a.discar(), precoGasSimulado)
	if err != nil {
		t.Fatalf("novoComDiscador: %v", err)
	}
	return l
}

// Commit minera um bloco com as transações pendentes.
func (a *ambiente) Commit() {
	a.backend.Commit()
}

// AvancarTempo adianta o relógio da cadeia simulada por d e sela um bloco —
// usado para testar prazos (D52), como o `vm.warp` do Foundry.
func (a *ambiente) AvancarTempo(t *testing.T, d time.Duration) {
	t.Helper()
	if err := a.backend.AdjustTime(d); err != nil {
		t.Fatalf("AdjustTime: %v", err)
	}
	a.Commit()
}
