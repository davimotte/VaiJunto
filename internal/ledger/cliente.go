package ledger

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"

	"vaijunto/internal/ledger/contrato"
)

// no é o que Ledger precisa de uma conexão com um nó: as operações de
// contrato (bind.ContractBackend), ler o recibo de uma transação e o chainID.
// *ethclient.Client e o cliente da cadeia simulada do go-ethereum
// (ethclient/simulated) satisfazem os dois, o que permite testar Ledger
// contra a cadeia simulada sem nenhum código de teste dentro deste arquivo
// (seção 12.3 do PROJETO_P3.md).
type no interface {
	bind.ContractBackend
	TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error)
	ChainID(ctx context.Context) (*big.Int, error)
	// HeaderByNumber dá o bloco (altura, hash, hash do pai, tempo) para a
	// auditoria (seção 10 do PROJETO_P3.md): número nil é o último bloco.
	HeaderByNumber(ctx context.Context, numero *big.Int) (*types.Header, error)
}

// discador abre uma conexão com o nó em url. A função devolvida fecha a
// conexão; quem chama discador deve sempre chamá-la.
type discador func(ctx context.Context, url string) (no, func(), error)

func discarEthclient(ctx context.Context, url string) (no, func(), error) {
	cli, err := ethclient.DialContext(ctx, url)
	if err != nil {
		return nil, nil, err
	}
	return cli, cli.Close, nil
}

// Ledger é o cliente do ledger de uma empresa: fala com o nó do próprio
// consórcio e, se ele não responder, com os nós seguintes de urls, em ordem
// (seção 4.1 do PROJETO_P3.md). Cada chamada abre e fecha sua própria conexão
// JSON-RPC por nó tentado, para não carregar estado de um nó que caiu e
// voltou.
//
// mu (regra 2 do CLAUDE.md) protege só a obtenção do nonce da conta
// operadora e o envio da transação assinada — nunca a espera do recibo, que
// pode levar segundos e não pode travar outras operações.
type Ledger struct {
	mu sync.Mutex

	urls             []string
	endereco         common.Address // endereco do contrato Consorcio
	operador         *ecdsa.PrivateKey
	operadorEndereco common.Address
	chainID          *big.Int
	prazo            time.Duration
	discar           discador
	precoGas         *big.Int // nil: deixa bind.TransactOpts descobrir (cadeia simulada, EIP-1559)
}

// Novo conecta a um dos nós de urls (nessa ordem) só para descobrir o
// chainID; os nós propriamente ditos são contatados a cada chamada, para
// tolerar quedas e voltas (D44, seção 9.2).
func Novo(ctx context.Context, urls []string, endereco common.Address, chaveOperadora *ecdsa.PrivateKey, prazo time.Duration) (*Ledger, error) {
	// D43: gas gratuito na rede do consorcio (--min-gas-price=0).
	return novoComDiscador(ctx, urls, endereco, chaveOperadora, prazo, discarEthclient, big.NewInt(0))
}

func novoComDiscador(ctx context.Context, urls []string, endereco common.Address, chaveOperadora *ecdsa.PrivateKey, prazo time.Duration, discar discador, precoGas *big.Int) (*Ledger, error) {
	if len(urls) == 0 {
		return nil, fmt.Errorf("ledger: nenhum no configurado")
	}

	l := &Ledger{
		urls:             urls,
		endereco:         endereco,
		operador:         chaveOperadora,
		operadorEndereco: crypto.PubkeyToAddress(chaveOperadora.PublicKey),
		prazo:            prazo,
		discar:           discar,
		precoGas:         precoGas,
	}

	var ultimoErr error
	for _, u := range urls {
		chainID, err := func() (*big.Int, error) {
			cli, fechar, err := discar(ctx, u)
			if err != nil {
				return nil, err
			}
			defer fechar()
			return cli.ChainID(ctx)
		}()
		if err != nil {
			ultimoErr = err
			continue
		}
		l.chainID = chainID
		return l, nil
	}
	return nil, fmt.Errorf("%w: %v", ErrLedgerIndisponivel, ultimoErr)
}

// No é a conexão mínima que Ledger precisa com um nó (regra 12 do CLAUDE.md:
// só este pacote conhece esta interface). Exportada só para que
// NovoDeNo monte um Ledger sobre a cadeia simulada do go-ethereum nos testes
// de integração (seção 12.3 do PROJETO_P3.md), sem repetir a lógica de
// failover deste arquivo.
type No = no

// NovoDeNo monta um Ledger a partir de um nó já conectado — nenhuma
// discagem, nenhum nó seguinte —, para os testes de internal/transacao e
// testes/ contra a cadeia simulada (ethclient/simulated), que não tem URL
// nenhuma para discar. Em produção, quem monta o Ledger é Novo.
//
// precoGas nil deixa bind.TransactOpts descobrir o preço, como a cadeia
// simulada exige (ela usa EIP-1559 com taxa básica positiva, diferente da
// rede deste consórcio, que roda com --min-gas-price=0, D43).
func NovoDeNo(n No, endereco common.Address, chaveOperadora *ecdsa.PrivateKey, chainID *big.Int, prazo time.Duration, precoGas *big.Int) *Ledger {
	return &Ledger{
		urls:             []string{"sim"},
		endereco:         endereco,
		operador:         chaveOperadora,
		operadorEndereco: crypto.PubkeyToAddress(chaveOperadora.PublicKey),
		chainID:          chainID,
		prazo:            prazo,
		discar: func(_ context.Context, _ string) (no, func(), error) {
			return n, func() {}, nil
		},
		precoGas: precoGas,
	}
}

// enviar tenta montar e mandar a transação em cada nó de l.urls, em ordem.
// Falha de nó (conexão, timeout) passa para o próximo; reversão do contrato
// (erroSemantico) interrompe o failover, porque o motivo não muda de nó
// para nó.
func (l *Ledger) enviar(ctx context.Context, montar func(*contrato.Consorcio, *bind.TransactOpts) (*types.Transaction, error)) (*types.Transaction, error) {
	var ultimoErr error = ErrLedgerIndisponivel
	for _, u := range l.urls {
		tx, err := l.enviarEm(ctx, u, montar)
		if err == nil {
			return tx, nil
		}
		if erroSemantico(err) {
			return nil, err
		}
		ultimoErr = err
	}
	return nil, fmt.Errorf("%w: %v", ErrLedgerIndisponivel, ultimoErr)
}

func (l *Ledger) enviarEm(ctx context.Context, url string, montar func(*contrato.Consorcio, *bind.TransactOpts) (*types.Transaction, error)) (*types.Transaction, error) {
	cli, fechar, err := l.discar(ctx, url)
	if err != nil {
		return nil, err
	}
	defer fechar()

	con, err := contrato.NewConsorcio(l.endereco, cli)
	if err != nil {
		return nil, err
	}

	l.mu.Lock()
	tx, err := func() (*types.Transaction, error) {
		nonce, err := cli.PendingNonceAt(ctx, l.operadorEndereco)
		if err != nil {
			return nil, err
		}
		opts, err := bind.NewKeyedTransactorWithChainID(l.operador, l.chainID)
		if err != nil {
			return nil, err
		}
		opts.Context = ctx
		opts.Nonce = new(big.Int).SetUint64(nonce)
		if l.precoGas != nil {
			opts.GasPrice = l.precoGas
		}
		return montar(con, opts)
	}()
	l.mu.Unlock()

	if err != nil {
		return nil, decodificarReversao(err)
	}
	return tx, nil
}

// transacionar envia a transação montada por montar e espera o recibo, com o
// prazo de l.prazo. Se a transação for minerada mas revertida, busca o
// motivo da reversão (motivoDaReversao) e devolve a sentinela correspondente.
func (l *Ledger) transacionar(ctx context.Context, montar func(*contrato.Consorcio, *bind.TransactOpts) (*types.Transaction, error)) (*types.Receipt, error) {
	ctx, cancel := context.WithTimeout(ctx, l.prazo)
	defer cancel()

	tx, err := l.enviar(ctx, montar)
	if err != nil {
		return nil, err
	}

	recibo, err := l.EsperarRecibo(ctx, tx.Hash())
	if err != nil {
		return nil, err
	}
	if recibo.Status == 0 {
		return recibo, l.motivoDaReversao(ctx, tx, recibo.BlockNumber)
	}
	return recibo, nil
}

// EsperarRecibo espera, com o prazo já no contexto, que a transação hash seja
// minerada, perguntando a cada nó de l.urls em sequência (um nó pode não ter
// visto o bloco ainda, ou estar fora do ar).
func (l *Ledger) EsperarRecibo(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	var ultimoErr error = ErrLedgerIndisponivel
	for {
		for _, u := range l.urls {
			recibo, err := func() (*types.Receipt, error) {
				cli, fechar, err := l.discar(ctx, u)
				if err != nil {
					return nil, err
				}
				defer fechar()
				return cli.TransactionReceipt(ctx, hash)
			}()
			if err == nil {
				return recibo, nil
			}
			ultimoErr = err
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("%w: %v", ErrLedgerIndisponivel, ultimoErr)
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// motivoDaReversao reexecuta, por `eth_call`, a mesma chamada da transação tx
// no bloco em que ela foi minerada: a execução é determinística, e o nó
// devolve o mesmo `require` que reverteu durante a mineração (seção 5.3).
func (l *Ledger) motivoDaReversao(ctx context.Context, tx *types.Transaction, bloco *big.Int) error {
	msg := ethereumCallMsg(l.operadorEndereco, tx)
	var ultimoErr error = ErrViolacao
	for _, u := range l.urls {
		err := func() error {
			cli, fechar, err := l.discar(ctx, u)
			if err != nil {
				return err
			}
			defer fechar()
			_, callErr := cli.CallContract(ctx, msg, bloco)
			return callErr
		}()
		if err == nil {
			// A chamada teria sucesso agora; não reproduziu a reversão.
			ultimoErr = ErrViolacao
			continue
		}
		return decodificarReversao(err)
	}
	return ultimoErr
}
