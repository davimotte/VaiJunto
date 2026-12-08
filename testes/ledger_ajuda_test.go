package testes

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

	"vaijunto/internal/ledger"
	"vaijunto/internal/ledger/contrato"
)

// ambienteLedger é a rede do consórcio na cadeia simulada do go-ethereum, com
// o contrato Consorcio já implantado (seção 12.3 do PROJETO_P3.md): o
// substituto do Besu nestes testes, exatamente como em
// internal/ledger/ambiente_test.go — duplicado aqui porque aquele arquivo é
// de teste e não pode ser importado de outro pacote, e porque este pacote já
// tem o seu próprio vocabulário de três empresas (vaijunto, rotacapixaba,
// rotafluminense).
type ambienteLedger struct {
	backend *simulated.Backend

	chainID     *big.Int
	contrato    common.Address
	implantador *ecdsa.PrivateKey

	operadores map[string]*ecdsa.PrivateKey

	antecedenciaCancelamento time.Duration
	janelaTardia             time.Duration
}

// precoGasSimulado é nil pelo mesmo motivo de internal/ledger/ambiente_test.go:
// a cadeia simulada usa EIP-1559 com taxa básica positiva, e bind.TransactOpts
// a descobre sozinho quando o preço não é fixado.
var precoGasSimulado *big.Int

// novoAmbienteLedger sobe a cadeia simulada, financia o implantador e as três
// contas operadoras, e implanta o Consorcio com antecedenciaCancelamento e
// janelaTardia (D52).
func novoAmbienteLedger(t *testing.T, antecedenciaCancelamento, janelaTardia time.Duration) *ambienteLedger {
	t.Helper()

	implantador, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey implantador: %v", err)
	}

	nomes := []string{"vaijunto", "rotacapixaba", "rotafluminense"}
	operadores := make(map[string]*ecdsa.PrivateKey, len(nomes))
	enderecosOperadores := make([]common.Address, len(nomes))
	for i, nome := range nomes {
		chave, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("GenerateKey operador %s: %v", nome, err)
		}
		operadores[nome] = chave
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
		opts, cliente, nomes, enderecosOperadores,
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

	amb := &ambienteLedger{
		backend:                  backend,
		chainID:                  chainID,
		contrato:                 endereco,
		implantador:              implantador,
		operadores:               operadores,
		antecedenciaCancelamento: antecedenciaCancelamento,
		janelaTardia:             janelaTardia,
	}
	t.Cleanup(func() { _ = backend.Close() })
	return amb
}

// clienteMineradorTestes minera um bloco logo depois de cada envio — sem
// isso, uma transação ficaria pendente para sempre na cadeia simulada, que
// não produz blocos por conta própria como o Besu real desta rede (seção
// 12.3 do PROJETO_P3.md). Satisfaz ledger.No estruturalmente, sem depender
// de nenhum tipo não exportado de internal/ledger (regra 12 do CLAUDE.md).
type clienteMineradorTestes struct {
	simulated.Client
	backend *simulated.Backend
}

func (c clienteMineradorTestes) SendTransaction(ctx context.Context, tx *types.Transaction) error {
	if err := c.Client.SendTransaction(ctx, tx); err != nil {
		return err
	}
	c.backend.Commit()
	return nil
}

// LedgerDe devolve um *ledger.Ledger operado pela conta da empresa nome,
// sobre a cadeia simulada deste ambiente.
func (a *ambienteLedger) LedgerDe(t *testing.T, nome string, prazo time.Duration) *ledger.Ledger {
	t.Helper()
	operador, ok := a.operadores[nome]
	if !ok {
		t.Fatalf("ambienteLedger: empresa %q não tem conta operadora", nome)
	}
	no := clienteMineradorTestes{a.backend.Client(), a.backend}
	return ledger.NovoDeNo(no, a.contrato, operador, a.chainID, prazo, precoGasSimulado)
}

// Commit minera um bloco com as transações pendentes.
func (a *ambienteLedger) Commit() { a.backend.Commit() }

// AvancarTempo adianta o relógio da cadeia simulada por d e sela um bloco —
// o `vm.warp` do Foundry, agora em Go (D52).
func (a *ambienteLedger) AvancarTempo(t *testing.T, d time.Duration) {
	t.Helper()
	if err := a.backend.AdjustTime(d); err != nil {
		t.Fatalf("AdjustTime: %v", err)
	}
	a.Commit()
}

// usuarioLedger é uma carteira criada para um teste: a chave (que nunca sai
// do cliente de verdade, regra 9 do CLAUDE.md, mas aqui o teste a guarda
// porque é ele quem está no papel do cliente) e o endereço já registrado e,
// quando pedido, com saldo.
type usuarioLedger struct {
	chave    *ecdsa.PrivateKey
	endereco common.Address
}

// registrarUsuarioLedger cria uma carteira nova, registra-a no contrato pela
// conta operadora de nomeEmpresa (D47), credita saldoCentavos (D49, quando
// >0) e grava CARTEIRA_REGISTRADA no WAL da empresa (seção 6.4). Devolve a
// carteira para que o teste assine BLOQUEAR/CANCELAR em nome dela.
func registrarUsuarioLedger(t *testing.T, amb *ambienteLedger, e *empresa, usuarioID string, saldoCentavos int) usuarioLedger {
	t.Helper()
	chave, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey %s: %v", usuarioID, err)
	}
	endereco := crypto.PubkeyToAddress(chave.PublicKey)

	// D53: hash(CPF ‖ SAL_IDENTIDADE). Nos testes, qualquer valor único por
	// usuário serve — o que o contrato confere é a unicidade, não a origem.
	// Deriva do endereço, gerado agora mesmo, para que dois registros do
	// mesmo usuarioID em subtestes diferentes (mesmo ambienteLedger, mesmo
	// contrato) nunca colidam.
	hashIdentidade := crypto.Keccak256Hash(endereco.Bytes(), []byte(e.nome+":"+usuarioID))

	ctx := context.Background()
	if _, err := e.ledger.Registrar(ctx, endereco, hashIdentidade); err != nil {
		t.Fatalf("Registrar %s em %s: %v", usuarioID, e.nome, err)
	}
	if saldoCentavos > 0 {
		if _, err := e.ledger.Emitir(ctx, endereco, saldoCentavos); err != nil {
			t.Fatalf("Emitir para %s em %s: %v", usuarioID, e.nome, err)
		}
	}
	if err := e.estado.RegistrarCarteira(usuarioID, endereco.Hex()); err != nil {
		t.Fatalf("RegistrarCarteira %s em %s: %v", usuarioID, e.nome, err)
	}
	return usuarioLedger{chave: chave, endereco: endereco}
}

// pedidoLedgerNovo gera um pedido_id aleatório (D50): 32 bytes do gerador do
// próprio go-ethereum, exatamente o que um cliente de verdade faria.
func pedidoLedgerNovo(t *testing.T) [32]byte {
	t.Helper()
	chave, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("GenerateKey (pedido_id): %v", err)
	}
	return crypto.Keccak256Hash(crypto.FromECDSA(chave))
}

// esperarSituacaoLedger espera até que a viagem txID alcance a situação
// querida no contrato — espera observada, como esperarSituacao: a entrega ao
// ledger acontece numa goroutine do outbox, e um sleep calibrado seria ou
// lento ou instável sob -count=20.
func esperarSituacaoLedger(t *testing.T, amb *ambienteLedger, l *ledger.Ledger, txID string, querida ledger.Situacao) {
	t.Helper()
	limite := time.Now().Add(prazoDeQuiescencia)
	for time.Now().Before(limite) {
		situacao, err := l.SituacaoDaViagem(context.Background(), txID)
		if err == nil && situacao == querida {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	situacao, _ := l.SituacaoDaViagem(context.Background(), txID)
	t.Fatalf("viagem %s: situação = %s, want %s em %s", txID, situacao, querida, prazoDeQuiescencia)
}
